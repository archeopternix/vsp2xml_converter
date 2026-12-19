// Package export writes the generic project model as JSON or FCPXML without
// reading VSP binary data. Import and playback require checks in the target NLE.
package export

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/project"
)

type xmlNode struct {
	XMLName  xml.Name
	Attrs    []xml.Attr `xml:",any,attr"`
	Children []xmlNode  `xml:",any"`
	Text     string     `xml:",chardata"`
}

func node(name string, attrs ...string) xmlNode {
	n := xmlNode{XMLName: xml.Name{Local: name}}
	for i := 0; i < len(attrs); i += 2 {
		n.Attrs = append(n.Attrs, xml.Attr{Name: xml.Name{Local: attrs[i]}, Value: attrs[i+1]})
	}
	return n
}

// FCPXML writes version 1.7 using exact rational seconds from project frame timing.
// Unsupported clips warn and are omitted, or fail in strict mode. Existing parser
// warnings (including opaque effects/titles and duration mismatches) do not fail
// strict mode by themselves. Separate camera audio is intentionally omitted;
// each video includes available source audio regardless of AudioEnabled/AudioRole.
// After encoding, clip export status is recorded in doc; warnings also appear in XML.
// Documents with TimeScale use exact tick timing and explicit audio edits instead.
func FCPXML(w io.Writer, doc *project.Document, strict bool) error {
	return fcpxml(w, doc, strict, nil)
}

// ReferencedMedia returns the assets in export order without constructing XML.
func ReferencedMedia(doc project.Document) ([]project.Media, error) {
	// Validation warnings belong to the eventual export.
	doc.Warnings = slices.Clip(doc.Warnings)
	var assets []project.Media
	err := fcpxml(nil, &doc, false, func(clips []project.Clip, accepted map[string]bool, media map[string]project.Media) {
		seen := make(map[string]bool)
		for _, c := range clips {
			if accepted[c.ID] && !seen[c.MediaID] {
				seen[c.MediaID] = true
				assets = append(assets, media[c.MediaID])
			}
		}
	})
	return assets, err
}

type mediaCollector func([]project.Clip, map[string]bool, map[string]project.Media)

func fcpxml(w io.Writer, doc *project.Document, strict bool, collect mediaCollector) error {
	if doc.TimeScale != 0 || doc.Source.Format == "prel" {
		return fcpxmlTicks(w, doc, strict, collect)
	}
	fps := doc.Project.FrameRate
	if doc.SchemaVersion != "1.0" {
		return fmt.Errorf("unsupported JSON schema version %q", doc.SchemaVersion)
	}
	if len(doc.Errors) != 0 {
		return fmt.Errorf("project contains errors: %s", doc.Errors[0].Message)
	}
	if fps.Numerator <= 0 || fps.Numerator > math.MaxInt32 || fps.Denominator <= 0 || doc.Project.DurationFrames <= 0 {
		return fmt.Errorf("XML requires a positive frame rate and project duration")
	}
	maxFrame := project.Frame(math.MaxInt64 / fps.Denominator)
	if doc.Project.DurationFrames > maxFrame {
		return fmt.Errorf("project duration exceeds FCPXML time range")
	}
	time := func(f project.Frame) string {
		return fmt.Sprintf("%d/%ds", int64(f)*fps.Denominator, fps.Numerator)
	}
	tracks := map[int]project.Track{}
	for _, track := range doc.Tracks {
		if track.Index <= 0 || tracks[track.Index].Index != 0 {
			return fmt.Errorf("invalid or duplicate track index %d", track.Index)
		}
		tracks[track.Index] = track
	}
	trackIndices := make([]int, 0, len(tracks))
	for index := range tracks {
		trackIndices = append(trackIndices, index)
	}
	slices.Sort(trackIndices)
	primaryTrack := 0
	connectedLanes := map[int]int{}
	for _, index := range trackIndices {
		if tracks[index].Kind == "video" {
			if primaryTrack == 0 {
				primaryTrack = index
				continue
			}
			connectedLanes[index] = len(connectedLanes) + 1
		}
	}
	media := map[string]project.Media{}
	for _, m := range doc.Media {
		if m.ID == "" {
			return fmt.Errorf("media ID is empty")
		}
		if _, exists := media[m.ID]; exists {
			return fmt.Errorf("duplicate media ID %q", m.ID)
		}
		if m.OriginalDuration < 0 || m.OriginalDuration > maxFrame {
			return fmt.Errorf("invalid duration for media %q", m.ID)
		}
		media[m.ID] = m
	}
	// Sort a copy so JSON preserves the parser's clip order.
	clips := slices.Clone(doc.Clips)
	slices.SortStableFunc(clips, func(a, b project.Clip) int {
		if a.Frames.TimelineIn < b.Frames.TimelineIn {
			return -1
		}
		if a.Frames.TimelineIn > b.Frames.TimelineIn {
			return 1
		}
		return 0
	})
	ids := map[string]bool{}
	ends := map[int]project.Frame{}
	accepted := map[string]bool{}
	notes := map[string]string{}
	for _, c := range clips {
		if c.Kind == "audio" && (c.DerivedFromClipID != "" || media[c.MediaID].HasVideo) {
			notes[c.ID] = "separate camera-audio clips are omitted; video source audio is already included"
			continue
		}
		if c.ID == "" || ids[c.ID] {
			return fmt.Errorf("empty or duplicate clip ID %q", c.ID)
		}
		ids[c.ID] = true
		m, exists := media[c.MediaID]
		reason := ""
		switch {
		case !exists:
			reason = "media reference is missing"
		case c.Kind != "video" && c.Kind != "audio":
			reason = "unsupported clip kind"
		case tracks[c.TrackIndex].Kind != c.Kind:
			reason = "track reference or kind is invalid"
		case c.Frames.SourceIn < 0 || c.Frames.TimelineIn < 0 || c.Frames.Duration <= 0 || c.Frames.SourceIn > maxFrame || c.Frames.Duration > maxFrame-c.Frames.SourceIn:
			reason = "invalid or overflowing clip timing"
		case c.Frames.SourceOut != c.Frames.SourceIn+c.Frames.Duration || c.Frames.TimelineOut < c.Frames.TimelineIn || c.Frames.TimelineOut > doc.Project.DurationFrames || c.Frames.TimelineOut-c.Frames.TimelineIn != c.Frames.Duration:
			reason = "clip timing is inconsistent with its duration or project bounds"
		case m.OriginalDuration > 0 && c.Frames.SourceOut > m.OriginalDuration:
			reason = "source range exceeds media duration"
		case c.Kind == "video" && !m.HasVideo || c.Kind == "audio" && !m.HasAudio:
			reason = "media does not contain the required stream"
		case c.Confidence != "verified":
			reason = "clip timing or track assignment is unconfirmed"
		case c.Frames.TimelineIn < ends[c.TrackIndex]:
			reason = "overlap on the same track is unsupported"
		}
		if reason != "" {
			notes[c.ID] = reason
			doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNEXPORTED_CLIP", Severity: "warning", Message: c.ID + ": " + reason + "; omitted from XML"})
			if strict {
				return fmt.Errorf("%s: %s", c.ID, reason)
			}
			continue
		}
		accepted[c.ID] = true
		ends[c.TrackIndex] = c.Frames.TimelineOut
	}
	if collect != nil {
		collect(clips, accepted, media)
		return nil
	}
	audioLane := -2
	for _, index := range trackIndices {
		for _, c := range clips {
			if accepted[c.ID] && c.Kind == "audio" && c.TrackIndex == index {
				connectedLanes[index] = audioLane
				audioLane--
				break
			}
		}
	}
	resources := node("resources")
	format := node("format", "id", "r1", "frameDuration", time(1))
	if doc.Project.Width > 0 && doc.Project.Height > 0 {
		format.Attrs = append(format.Attrs, node("format", "width", fmt.Sprint(doc.Project.Width), "height", fmt.Sprint(doc.Project.Height)).Attrs...)
	} else {
		doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_MISSING_VIDEO_FORMAT", Severity: "warning", Message: "picture dimensions are unavailable; XML format contains only the frame rate"})
	}
	resources.Children = append(resources.Children, format)
	refs := map[string]string{}
	for _, c := range clips {
		if !accepted[c.ID] || refs[c.MediaID] != "" {
			continue
		}
		m := media[c.MediaID]
		path := m.ResolvedPath
		if path == "" {
			path = m.OriginalPath
		}
		src, err := FileURL(path)
		if err != nil {
			return fmt.Errorf("media %s: %w", m.ID, err)
		}
		ref := fmt.Sprintf("r%d", len(refs)+2)
		refs[m.ID] = ref
		asset := node("asset", "id", ref, "name", m.OriginalName, "src", src, "start", "0s")
		if m.OriginalDuration > 0 {
			asset.Attrs = append(asset.Attrs, node("asset", "duration", time(m.OriginalDuration)).Attrs...)
		}
		if m.HasVideo {
			asset.Attrs = append(asset.Attrs, node("asset", "hasVideo", "1", "format", "r1").Attrs...)
		}
		if m.HasAudio {
			asset.Attrs = append(asset.Attrs, node("asset", "hasAudio", "1").Attrs...)
			if m.Audio != nil {
				asset.Attrs = append(asset.Attrs, node("asset", "audioSources", "1", "audioChannels", fmt.Sprint(m.Audio.Channels), "audioRate", fmt.Sprint(m.Audio.SampleRate)).Attrs...)
			}
		}
		resources.Children = append(resources.Children, asset)
	}
	clipNode := func(c project.Clip, offset project.Frame) xmlNode {
		clip := node("clip", "name", media[c.MediaID].OriginalName, "format", "r1",
			"offset", time(offset), "start", time(c.Frames.SourceIn), "duration", time(c.Frames.Duration))
		// Reference video and audio separately so audio is included exactly once.
		clip.Children = append(clip.Children, node("video", "ref", refs[c.MediaID],
			"offset", time(c.Frames.SourceIn), "start", time(c.Frames.SourceIn), "duration", time(c.Frames.Duration)))
		if media[c.MediaID].HasAudio {
			clip.Children = append(clip.Children, node("audio", "ref", refs[c.MediaID], "lane", "-1",
				"offset", time(c.Frames.SourceIn), "start", time(c.Frames.SourceIn), "duration", time(c.Frames.Duration)))
		}
		return clip
	}
	spine := node("spine")
	spineFrames := []project.Frames{}
	cursor := project.Frame(0)
	appendGap := func(end project.Frame) {
		if end > cursor {
			spine.Children = append(spine.Children, node("gap", "name", "Gap", "offset", time(cursor), "start", "0s", "duration", time(end-cursor)))
			spineFrames = append(spineFrames, project.Frames{TimelineIn: cursor, TimelineOut: end})
			cursor = end
		}
	}
	for _, c := range clips {
		if !accepted[c.ID] || c.TrackIndex != primaryTrack {
			continue
		}
		appendGap(c.Frames.TimelineIn)
		spine.Children = append(spine.Children, clipNode(c, c.Frames.TimelineIn))
		spineFrames = append(spineFrames, c.Frames)
		cursor = c.Frames.TimelineOut
	}
	appendGap(doc.Project.DurationFrames)
	for _, c := range clips {
		if !accepted[c.ID] || c.TrackIndex == primaryTrack {
			continue
		}
		for i, frames := range spineFrames {
			if c.Frames.TimelineIn >= frames.TimelineIn && c.Frames.TimelineIn < frames.TimelineOut {
				// Connected offsets use the parent's source time, including its trim.
				offset := frames.SourceIn + (c.Frames.TimelineIn - frames.TimelineIn)
				var child xmlNode
				if c.Kind == "audio" {
					// A connected storyline gives the soundtrack its own clip container.
					child = node("spine", "name", c.TrackName, "offset", time(offset))
					music := node("clip", "name", media[c.MediaID].OriginalName,
						"offset", "0s", "start", time(c.Frames.SourceIn), "duration", time(c.Frames.Duration))
					music.Children = append(music.Children, node("audio", "ref", refs[c.MediaID], "role", "music",
						"offset", time(c.Frames.SourceIn), "start", time(c.Frames.SourceIn), "duration", time(c.Frames.Duration)))
					child.Children = append(child.Children, music)
				} else {
					child = clipNode(c, offset)
				}
				child.Attrs = append(child.Attrs, node("clip", "lane", fmt.Sprint(connectedLanes[c.TrackIndex])).Attrs...)
				spine.Children[i].Children = append(spine.Children[i].Children, child)
				break
			}
		}
	}
	sequence := node("sequence", "format", "r1", "duration", time(doc.Project.DurationFrames), "tcStart", "0s", "tcFormat", "NDF")
	if len(doc.Warnings) > 0 {
		note := node("note")
		for _, warning := range doc.Warnings {
			note.Text += warning.Code + ": " + warning.Message + "\n"
		}
		sequence.Children = append(sequence.Children, note)
	}
	sequence.Children = append(sequence.Children, spine)
	name := doc.Project.Name
	if name == "" {
		name = doc.Source.FileName
	}
	p := node("project", "name", name)
	p.Children = []xmlNode{sequence}
	event := node("event", "name", "vsp2xml")
	event.Children = []xmlNode{p}
	library := node("library")
	library.Children = []xmlNode{event}
	root := node("fcpxml", "version", "1.7")
	root.Children = []xmlNode{resources, library}
	if _, err := io.WriteString(w, xml.Header+"<!DOCTYPE fcpxml>\n"); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(root); err != nil {
		return err
	}
	_, err := io.WriteString(w, "\n")
	if err != nil {
		return err
	}
	for i := range doc.Clips {
		c := &doc.Clips[i]
		ok := accepted[c.ID]
		c.Exported = &ok
		c.ExportNotes = nil
		if reason := notes[c.ID]; reason != "" {
			c.ExportNotes = []string{reason}
		}
	}
	return nil
}

// FileURL converts a media path to an absolute FCPXML file URL.
func FileURL(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("media path is empty")
	}
	path = strings.ReplaceAll(path, "\\", "/")
	host := ""
	switch {
	case len(path) >= 3 && path[1] == ':' && path[2] == '/':
		path = "/" + path
	case strings.HasPrefix(path, "//"):
		var found bool
		host, path, found = strings.Cut(path[2:], "/")
		if !found || host == "" {
			return "", fmt.Errorf("invalid UNC path")
		}
		path = "/" + path
	default:
		var err error
		path, err = filepath.Abs(path)
		if err != nil {
			return "", err
		}
		path = filepath.ToSlash(path)
	}
	return (&url.URL{Scheme: "file", Host: host, Path: path}).String(), nil
}

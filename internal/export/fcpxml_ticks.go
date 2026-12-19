package export

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"math/big"
	"slices"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/project"
)

// fcpxmlTicks exports exact track edits, combining matching PREL video and audio.
// It is separate from the legacy frame exporter so VSP output stays unchanged.
func fcpxmlTicks(w io.Writer, doc *project.Document, strict bool, collect mediaCollector) error {
	if doc.SchemaVersion != "1.0" {
		return fmt.Errorf("unsupported JSON schema version %q", doc.SchemaVersion)
	}
	if len(doc.Errors) > 0 {
		return fmt.Errorf("project contains errors: %s", doc.Errors[0].Message)
	}
	fps := doc.Project.FrameRate
	// A connected offset can add a media start, source in and timeline delta.
	limit := int64(math.MaxInt64 / 3)
	if doc.TimeScale <= 0 || doc.TimeScale > limit || doc.Project.DurationTicks <= 0 || doc.Project.DurationTicks > limit || fps.Numerator <= 0 || fps.Denominator <= 0 {
		return fmt.Errorf("XML requires a positive time scale, duration and frame rate within the supported range")
	}
	if strict {
		for _, warning := range doc.Warnings {
			if strings.HasPrefix(warning.Code, "W_PREL_") {
				return fmt.Errorf("strict PREL export: %s: %s", warning.Code, warning.Message)
			}
		}
	}
	time := func(ticks int64) string { return rationalSeconds(ticks, doc.TimeScale) }
	tracks := map[int]project.Track{}
	indices := []int{}
	for _, t := range doc.Tracks {
		if t.Index <= 0 || tracks[t.Index].Index != 0 || t.Kind != "video" && t.Kind != "audio" {
			return fmt.Errorf("invalid or duplicate track %d", t.Index)
		}
		tracks[t.Index] = t
		indices = append(indices, t.Index)
	}
	slices.Sort(indices)
	primary := 0
	lanes := map[int]int{}
	videoLane, audioLane := 1, -1
	for _, i := range indices {
		if tracks[i].Kind == "video" {
			if primary == 0 {
				primary = i
			} else {
				lanes[i] = videoLane
				videoLane++
			}
		} else {
			lanes[i] = audioLane
			audioLane--
		}
	}
	media := map[string]project.Media{}
	for _, m := range doc.Media {
		if m.ID == "" {
			return fmt.Errorf("empty media ID")
		}
		if _, ok := media[m.ID]; ok {
			return fmt.Errorf("duplicate media ID %s", m.ID)
		}
		if m.StartTicks < 0 || m.StartTicks > limit || m.DurationTicks < 0 || m.DurationTicks > limit {
			return fmt.Errorf("media %s: invalid timing", m.ID)
		}
		media[m.ID] = m
	}
	clips := slices.Clone(doc.Clips)
	slices.SortStableFunc(clips, func(a, b project.Clip) int {
		var x, y int64
		if a.Timing != nil {
			x = a.Timing.TimelineIn
		}
		if b.Timing != nil {
			y = b.Timing.TimelineIn
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
		return 0
	})
	ids := map[string]bool{}
	accepted := map[string]bool{}
	notes := map[string]string{}
	ends := map[int]int64{}
	for _, c := range clips {
		if c.ID == "" || ids[c.ID] {
			return fmt.Errorf("empty or duplicate clip ID %q", c.ID)
		}
		ids[c.ID] = true
		m, exists := media[c.MediaID]
		t := c.Timing
		reason := ""
		switch {
		case c.Confidence != "verified":
			reason = "unsupported or unconfirmed clip"
		case !exists:
			reason = "media reference is missing"
		case c.Kind != "video" && c.Kind != "audio" || tracks[c.TrackIndex].Kind != c.Kind:
			reason = "invalid clip kind or track"
		case t == nil:
			reason = "exact timing is missing"
		case t.SourceIn < 0 || t.SourceOut <= t.SourceIn || t.SourceOut > limit || t.TimelineIn < 0 || t.TimelineOut <= t.TimelineIn || t.TimelineOut > doc.Project.DurationTicks:
			reason = "invalid source or timeline range"
		case t.SourceOut-t.SourceIn != t.TimelineOut-t.TimelineIn:
			reason = "speed changes are unsupported"
		case m.DurationTicks > 0 && t.SourceOut > m.DurationTicks:
			reason = "source range exceeds media duration"
		case doc.Source.Format != "prel" && t.TimelineIn < ends[c.TrackIndex]:
			reason = "overlap on the same track is unsupported"
		case c.Kind == "video" && !m.HasVideo || c.Kind == "audio" && !m.HasAudio:
			reason = "required media stream is unavailable"
		case m.OriginalPath == "" && m.ResolvedPath == "":
			reason = "media path is empty"
		}
		if reason != "" {
			if strict {
				return fmt.Errorf("%s: %s", c.ID, reason)
			}
			notes[c.ID] = reason
			doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNEXPORTED_CLIP", Severity: "warning", Message: c.ID + ": " + reason + "; timeline space retained"})
			continue
		}
		accepted[c.ID] = true
		ends[c.TrackIndex] = t.TimelineOut
	}
	if collect != nil {
		collect(clips, accepted, media)
		return nil
	}
	clipLanes := map[string]int{}
	for _, c := range clips {
		clipLanes[c.ID] = lanes[c.TrackIndex]
	}
	if doc.Source.Format == "prel" {
		// Music must not share the implicit camera-audio lane, even when the
		// source project put both kinds of audio on the same track.
		for _, track := range indices {
			camera, music := false, false
			for _, c := range clips {
				if accepted[c.ID] && c.TrackIndex == track && c.Kind == "audio" {
					camera = camera || media[c.MediaID].HasVideo
					music = music || !media[c.MediaID].HasVideo
				}
			}
			if music && (camera || lanes[track] == -1) {
				for _, c := range clips {
					if c.TrackIndex == track && c.Kind == "audio" && !media[c.MediaID].HasVideo {
						clipLanes[c.ID] = audioLane
					}
				}
				audioLane--
			}
		}
		maxOverlap := new(big.Rat).Mul(big.NewRat(5, 1), big.NewRat(fps.Denominator, fps.Numerator))
		laneClips := map[int][]int{}
		for i := range clips {
			c := &clips[i]
			if !accepted[c.ID] {
				continue
			}
			lane := clipLanes[c.ID]
			conflict := false
			for _, previous := range laneClips[lane] {
				p := &clips[previous]
				overlap := p.Timing.TimelineOut - c.Timing.TimelineIn
				if overlap <= 0 {
					continue
				}
				if c.Timing.TimelineIn > p.Timing.TimelineIn && big.NewRat(overlap, doc.TimeScale).Cmp(maxOverlap) <= 0 {
					// Copy timing before changing the export view; JSON retains the edit.
					timing := *p.Timing
					timing.SourceOut -= overlap
					timing.TimelineOut -= overlap
					p.Timing = &timing
					message := fmt.Sprintf("%s: end shortened by %s to remove an overlap of at most five frames", p.ID, time(overlap))
					notes[p.ID] = message
					doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_TRIMMED_OVERLAP", Severity: "warning", Message: message})
				} else {
					conflict = true
				}
			}
			if conflict {
				if c.Kind == "audio" {
					lane = audioLane
					audioLane--
				} else {
					lane = videoLane
					videoLane++
				}
				clipLanes[c.ID] = lane
			}
			laneClips[lane] = append(laneClips[lane], i)
		}
	}
	pairedAudio := map[string]project.Clip{}
	combinedAudio := map[string]string{}
	if doc.Source.Format == "prel" {
		// Prefer stored links. Infer a pair only when neither edit has links and
		// the matching source and timeline ranges identify a unique pair.
		for _, linked := range []bool{true, false} {
			candidates := map[string][]project.Clip{}
			uses := map[string]int{}
			for _, v := range clips {
				if !accepted[v.ID] || v.Kind != "video" || pairedAudio[v.ID].ID != "" {
					continue
				}
				for _, a := range clips {
					if !accepted[a.ID] || a.Kind != "audio" || combinedAudio[a.ID] != "" || a.MediaID != v.MediaID || *a.Timing != *v.Timing ||
						(a.Muted || tracks[a.TrackIndex].Muted) != (v.Muted || tracks[v.TrackIndex].Muted) {
						continue
					}
					if linked {
						if !slices.Contains(v.LinkedClipIDs, a.ID) && !slices.Contains(a.LinkedClipIDs, v.ID) {
							continue
						}
						if len(v.LinkedClipIDs) > 0 && !slices.Contains(v.LinkedClipIDs, a.ID) || len(a.LinkedClipIDs) > 0 && !slices.Contains(a.LinkedClipIDs, v.ID) {
							continue
						}
					} else if len(v.LinkedClipIDs) > 0 || len(a.LinkedClipIDs) > 0 {
						continue
					}
					candidates[v.ID] = append(candidates[v.ID], a)
					uses[a.ID]++
				}
			}
			for videoID, matches := range candidates {
				if len(matches) == 1 && uses[matches[0].ID] == 1 {
					a := matches[0]
					pairedAudio[videoID] = a
					combinedAudio[a.ID] = videoID
					notes[a.ID] = "source audio included in combined video/audio clip " + videoID
				}
			}
		}
	}
	resources := node("resources")
	format, err := tickFormat("r1", fps, doc.Project.Width, doc.Project.Height, doc.Project.PixelAspectRatio)
	if err != nil {
		return err
	}
	resources.Children = append(resources.Children, format)
	refs := map[string]string{}
	formats := map[string]string{}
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
		ref := fmt.Sprintf("asset%d", len(refs)+1)
		refs[m.ID] = ref
		if m.HasVideo {
			v := m.Video
			if v == nil {
				return fmt.Errorf("media %s: video format is missing", m.ID)
			}
			formatID := fmt.Sprintf("format%d", len(formats)+1)
			format, err := tickFormat(formatID, v.FrameRate, v.Width, v.Height, v.PixelAspectRatio)
			if err != nil {
				return fmt.Errorf("media %s: %w", m.ID, err)
			}
			resources.Children = append(resources.Children, format)
			formats[m.ID] = formatID
		}
		asset := node("asset", "id", ref, "name", m.OriginalName, "src", src, "start", time(m.StartTicks))
		if m.DurationTicks > 0 {
			asset.Attrs = append(asset.Attrs, node("asset", "duration", time(m.DurationTicks)).Attrs...)
		}
		if m.HasVideo {
			asset.Attrs = append(asset.Attrs, node("asset", "hasVideo", "1", "format", formats[m.ID]).Attrs...)
		}
		if m.HasAudio {
			asset.Attrs = append(asset.Attrs, node("asset", "hasAudio", "1").Attrs...)
			if m.Audio != nil {
				if m.Audio.Channels > 0 {
					asset.Attrs = append(asset.Attrs, node("asset", "audioSources", "1", "audioChannels", fmt.Sprint(m.Audio.Channels)).Attrs...)
				}
				if m.Audio.SampleRate > 0 {
					asset.Attrs = append(asset.Attrs, node("asset", "audioRate", fmt.Sprint(m.Audio.SampleRate)).Attrs...)
				}
			}
		}
		resources.Children = append(resources.Children, asset)
	}
	clipNode := func(c project.Clip, offset int64) xmlNode {
		m, t := media[c.MediaID], c.Timing
		start := t.SourceIn + m.StartTicks
		duration := t.TimelineOut - t.TimelineIn
		a, paired := pairedAudio[c.ID]
		if paired || doc.Source.Format == "prel" && c.Kind == "audio" && !m.HasVideo {
			role, streams := c.AudioRole, "audio"
			if paired {
				role, streams = a.AudioRole, "all"
			}
			if role == "" {
				role = "music"
				if paired {
					role = "dialogue"
				}
			}
			clip := node("asset-clip", "name", m.OriginalName, "ref", refs[m.ID], "offset", time(offset),
				"start", time(start), "duration", time(duration), "srcEnable", streams, "audioRole", role)
			if c.Muted || tracks[c.TrackIndex].Muted {
				clip.Attrs = append(clip.Attrs, node("asset-clip", "enabled", "0").Attrs...)
			}
			return clip
		}
		clip := node("clip", "name", m.OriginalName, "offset", time(offset), "start", time(start), "duration", time(duration))
		if c.Kind == "video" {
			clip.Attrs = append(clip.Attrs, node("clip", "format", formats[m.ID]).Attrs...)
		}
		if c.Muted || tracks[c.TrackIndex].Muted {
			clip.Attrs = append(clip.Attrs, node("clip", "enabled", "0").Attrs...)
		}
		stream := node(c.Kind, "ref", refs[m.ID], "offset", time(start), "start", time(start), "duration", time(duration))
		if c.Kind == "audio" {
			role := c.AudioRole
			if role == "" {
				role = "music"
				if m.HasVideo {
					role = "dialogue"
				}
			}
			stream.Attrs = append(stream.Attrs, node("audio", "role", role).Attrs...)
		}
		clip.Children = append(clip.Children, stream)
		return clip
	}
	spine := node("spine")
	if doc.Source.Format == "prel" {
		// A shared sequence-length anchor keeps Resolve's audio track mapping
		// independent of which video clip happens to contain a music edit.
		timeline := node("gap", "name", "Timeline", "offset", "0s", "start", "0s", "duration", time(doc.Project.DurationTicks))
		for _, c := range clips {
			if !accepted[c.ID] || combinedAudio[c.ID] != "" {
				continue
			}
			lane := clipLanes[c.ID]
			if c.Kind == "video" {
				// Lane zero is occupied by the shared gap; preserve video ordering.
				lane++
			}
			// Resolve retains individual music asset-clips here; multi-clip
			// connected storylines lost all but their first edit on import.
			child := clipNode(c, c.Timing.TimelineIn)
			child.Attrs = append(child.Attrs, node("clip", "lane", fmt.Sprint(lane)).Attrs...)
			timeline.Children = append(timeline.Children, child)
		}
		spine.Children = append(spine.Children, timeline)
	} else {
		type anchor struct{ start, end, source int64 }
		anchors := []anchor{}
		cursor := int64(0)
		gap := func(end int64) {
			if end > cursor {
				spine.Children = append(spine.Children, node("gap", "name", "Gap", "offset", time(cursor), "start", "0s", "duration", time(end-cursor)))
				anchors = append(anchors, anchor{start: cursor, end: end})
				cursor = end
			}
		}
		for _, c := range clips {
			if !accepted[c.ID] || clipLanes[c.ID] != 0 {
				continue
			}
			t := c.Timing
			gap(t.TimelineIn)
			spine.Children = append(spine.Children, clipNode(c, t.TimelineIn))
			anchors = append(anchors, anchor{start: t.TimelineIn, end: t.TimelineOut, source: t.SourceIn + media[c.MediaID].StartTicks})
			cursor = t.TimelineOut
		}
		gap(doc.Project.DurationTicks)
		for _, c := range clips {
			if !accepted[c.ID] || clipLanes[c.ID] == 0 || combinedAudio[c.ID] != "" {
				continue
			}
			for i, a := range anchors {
				if c.Timing.TimelineIn >= a.start && c.Timing.TimelineIn < a.end {
					offset := a.source + c.Timing.TimelineIn - a.start
					child := clipNode(c, offset)
					child.Attrs = append(child.Attrs, node("clip", "lane", fmt.Sprint(clipLanes[c.ID])).Attrs...)
					spine.Children[i].Children = append(spine.Children[i].Children, child)
					break
				}
			}
		}
	}
	sequence := node("sequence", "format", "r1", "duration", time(doc.Project.DurationTicks), "tcStart", "0s", "tcFormat", "NDF")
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
	if _, err := io.WriteString(w, "\n"); err != nil {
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

func rationalSeconds(n, d int64) string {
	a, b := n, d
	for b != 0 {
		a, b = b, a%b
	}
	if a == 0 {
		return "0s"
	}
	return fmt.Sprintf("%d/%ds", n/a, d/a)
}

func tickFormat(id string, fps project.Rational, width, height int, par *project.Rational) (xmlNode, error) {
	if fps.Numerator <= 0 || fps.Denominator <= 0 || width <= 0 || height <= 0 {
		return xmlNode{}, fmt.Errorf("invalid video format")
	}
	n := node("format", "id", id, "frameDuration", rationalSeconds(fps.Denominator, fps.Numerator), "width", fmt.Sprint(width), "height", fmt.Sprint(height))
	if par != nil {
		if par.Numerator <= 0 || par.Denominator <= 0 {
			return xmlNode{}, fmt.Errorf("invalid pixel aspect ratio")
		}
		n.Attrs = append(n.Attrs, node("format", "paspH", fmt.Sprint(par.Numerator), "paspV", fmt.Sprint(par.Denominator)).Attrs...)
	}
	return n, nil
}

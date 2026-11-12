// Package prel reads Premiere Elements XML projects into the shared project model.
package prel

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/project"
)

const ticksPerSecond int64 = 254016000000

type element struct {
	XMLName  xml.Name
	Attrs    []xml.Attr `xml:",any,attr"`
	Text     string     `xml:",chardata"`
	Children []element  `xml:",any"`
}

func (e *element) attr(name string) string {
	if e != nil {
		for _, a := range e.Attrs {
			if a.Name.Local == name {
				return a.Value
			}
		}
	}
	return ""
}

func (e *element) at(path string) *element {
	for _, name := range strings.Split(path, "/") {
		var next *element
		if e != nil {
			for i := range e.Children {
				if e.Children[i].XMLName.Local == name {
					next = &e.Children[i]
					break
				}
			}
		}
		e = next
	}
	return e
}

func (e *element) text(path string) string {
	if n := e.at(path); n != nil {
		return strings.TrimSpace(n.Text)
	}
	return ""
}

func number(e *element, path string, optional bool) (int64, error) {
	s := e.text(path)
	if s == "" && optional {
		return 0, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s object %s: invalid %s %q", e.XMLName.Local, e.attr("ObjectID"), path, s)
	}
	return n, nil
}

type parser struct {
	objects          map[string]*element
	doc              project.Document
	media            map[string]int
	versions         map[string]bool
	observedVersions map[string]string
	components       int
}

func (p *parser) version(e *element) error {
	v := e.attr("Version")
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fmt.Errorf("%s object %s: missing or invalid version %q", e.XMLName.Local, e.attr("ObjectID"), v)
	}
	key := e.XMLName.Local + "/" + v
	if known := p.observedVersions[e.XMLName.Local]; known != "" && known != v && !p.versions[key] {
		p.warn("W_PREL_VERSION", fmt.Sprintf("%s version %s is unvalidated; reading common XML fields", e.XMLName.Local, v))
	}
	p.versions[key] = true
	return nil
}

func (p *parser) warn(code, message string) {
	p.doc.Warnings = append(p.doc.Warnings, project.Diagnostic{Code: code, Message: message, Severity: "warning"})
}

func (p *parser) ref(e *element, path, kind string) (*element, error) {
	reference := e
	if path != "" {
		reference = e.at(path)
	}
	id := reference.attr("ObjectRef")
	n := p.objects[id]
	if n == nil {
		return nil, fmt.Errorf("%s object %s: unresolved %s reference %q", e.XMLName.Local, e.attr("ObjectID"), path, id)
	}
	if kind != "" && n.XMLName.Local != kind {
		return nil, fmt.Errorf("object %s: expected %s, found %s", id, kind, n.XMLName.Local)
	}
	if err := p.version(n); err != nil {
		return nil, err
	}
	return n, nil
}

type contextReader struct {
	ctx context.Context
	io.Reader
}

func (r contextReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(b)
}

// ParseFile reads a plain XML PREL project containing exactly one sequence.
// Unrecognized serialization versions warn; missing required structure fails.
func ParseFile(ctx context.Context, path string) (project.Document, error) {
	doc, err := parseFile(ctx, path)
	if err != nil {
		return project.Document{}, fmt.Errorf("parse PREL: %w", err)
	}
	return doc, nil
}

func parseFile(ctx context.Context, path string) (project.Document, error) {
	f, err := os.Open(path)
	if err != nil {
		return project.Document{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return project.Document{}, err
	}
	d := xml.NewDecoder(contextReader{ctx, f})
	var root element
	if err := d.Decode(&root); err != nil {
		return project.Document{}, fmt.Errorf("read XML: %w", err)
	}
	if root.XMLName.Local != "PremiereData" {
		return project.Document{}, fmt.Errorf("expected PremiereData XML, found %s", root.XMLName.Local)
	}
	for {
		t, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return project.Document{}, err
		}
		if text, ok := t.(xml.CharData); ok && strings.TrimSpace(string(text)) == "" {
			continue
		}
		if _, ok := t.(xml.Comment); ok {
			continue
		}
		return project.Document{}, fmt.Errorf("unexpected content after PremiereData")
	}
	p := parser{objects: map[string]*element{}, media: map[string]int{}, versions: map[string]bool{},
		// Serialization versions are independent of application release numbers.
		observedVersions: map[string]string{
			"PremiereData": "3", "Project": "20", "Sequence": "9",
			"VideoTrackGroup": "4", "AudioTrackGroup": "5",
			"VideoClipTrack": "1", "AudioClipTrack": "6",
			"VideoClipTrackItem": "4", "AudioClipTrackItem": "5",
			"SubClip": "3", "VideoClip": "7", "AudioClip": "6",
			"VideoMediaSource": "2", "AudioMediaSource": "2", "Media": "19",
			"VideoStream": "11", "AudioStream": "5", "VideoSettings": "8",
			"ClipTrackItem": "6", "TrackItem": "3", "Clip": "14",
			"Track": "2", "ClipTrack": "2", "TrackGroup": "1",
		}, doc: project.Document{
			SchemaVersion: "1.0", TimeScale: ticksPerSecond,
			Source: project.Source{Format: "prel", Version: root.attr("Version"), FilePath: path, FileName: filepath.Base(path), SizeBytes: info.Size()},
			Media:  []project.Media{}, Tracks: []project.Track{}, Clips: []project.Clip{}, Raw: map[string]any{},
		}}
	if err := p.version(&root); err != nil {
		return p.doc, err
	}
	var sequence *element
	for i := range root.Children {
		n := &root.Children[i]
		id := n.attr("ObjectID")
		if id == "" {
			continue
		}
		if p.objects[id] != nil {
			return p.doc, fmt.Errorf("duplicate top-level object ID %s", id)
		}
		p.objects[id] = n
		if n.XMLName.Local == "Sequence" {
			if sequence != nil {
				return p.doc, fmt.Errorf("multiple sequences are not supported; found %s and %s", sequence.attr("ObjectID"), id)
			}
			sequence = n
		}
	}
	if _, err := p.ref(&root, "Project", "Project"); err != nil {
		return p.doc, err
	}
	if sequence == nil {
		return p.doc, fmt.Errorf("no sequence found")
	}
	if err := p.version(sequence); err != nil {
		return p.doc, err
	}
	settings, err := p.ref(sequence, "VideoSettings", "VideoSettings")
	if err != nil {
		return p.doc, err
	}
	frameTicks, err := number(settings, "FrameRate", false)
	if err != nil || frameTicks <= 0 || frameTicks > ticksPerSecond {
		return p.doc, fmt.Errorf("invalid sequence frame duration %q", settings.text("FrameRate"))
	}
	width, height, err := dimensions(settings.text("FrameSize"))
	if err != nil {
		return p.doc, err
	}
	par, err := aspect(settings.text("PixelAspectRatio"))
	if err != nil {
		return p.doc, err
	}
	p.doc.Project = project.Project{Name: sequence.text("Name"), FrameRate: ratio(ticksPerSecond, frameTicks), Width: width, Height: height, PixelAspectRatio: par}
	groups := sequence.at("TrackGroups")
	if groups == nil {
		return p.doc, fmt.Errorf("sequence has no TrackGroups")
	}
	for i := range groups.Children {
		if err := ctx.Err(); err != nil {
			return p.doc, err
		}
		g := &groups.Children[i]
		group, err := p.ref(g, "Second", "")
		if err != nil {
			return p.doc, err
		}
		kind := ""
		switch group.XMLName.Local {
		case "VideoTrackGroup":
			kind = "video"
		case "AudioTrackGroup":
			kind = "audio"
		default:
			return p.doc, fmt.Errorf("unsupported track group %s", group.XMLName.Local)
		}
		tracks := group.at("TrackGroup/Tracks")
		if tracks == nil {
			return p.doc, fmt.Errorf("object %s: no tracks", group.attr("ObjectID"))
		}
		if err := p.version(group.at("TrackGroup")); err != nil {
			return p.doc, err
		}
		ordered := slices.Clone(tracks.Children)
		positions := map[string]int{}
		seenPositions := map[int]bool{}
		for _, entry := range ordered {
			position, err := strconv.Atoi(entry.attr("Index"))
			if err != nil || position < 0 || seenPositions[position] {
				return p.doc, fmt.Errorf("track group %s: invalid or duplicate track index %q", group.attr("ObjectID"), entry.attr("Index"))
			}
			if _, exists := positions[entry.attr("ObjectRef")]; exists {
				return p.doc, fmt.Errorf("duplicate track reference %s", entry.attr("ObjectRef"))
			}
			positions[entry.attr("ObjectRef")] = position
			seenPositions[position] = true
		}
		slices.SortFunc(ordered, func(a, b element) int { return positions[a.attr("ObjectRef")] - positions[b.attr("ObjectRef")] })
		for j := range ordered {
			track, err := p.ref(&ordered[j], "", "")
			if err != nil {
				return p.doc, err
			}
			if err := p.track(ctx, track, kind, frameTicks); err != nil {
				return p.doc, err
			}
		}
	}
	// Link membership is separate from source identity: detached edits stay separate.
	clips := map[string]int{}
	for i, c := range p.doc.Clips {
		clips[c.ID] = i
	}
	if links := sequence.at("PersistentGroupContainer/LinkContainer/Links"); links != nil {
		for _, linkRef := range links.Children {
			link := p.objects[linkRef.attr("ObjectRef")]
			if link == nil {
				return p.doc, fmt.Errorf("unresolved link %s", linkRef.attr("ObjectRef"))
			}
			if members := link.at("TrackItemGroup/TrackItems"); members != nil {
				for _, a := range members.Children {
					for _, b := range members.Children {
						aID, bID := "prel-"+a.attr("ObjectRef"), "prel-"+b.attr("ObjectRef")
						if ai, ok := clips[aID]; ok && aID != bID {
							if _, ok := clips[bID]; ok {
								p.doc.Clips[ai].LinkedClipIDs = append(p.doc.Clips[ai].LinkedClipIDs, bID)
							}
						}
					}
				}
			}
		}
	}
	if p.components > 0 {
		p.warn("W_PREL_COMPONENTS", fmt.Sprintf("component chains on %d clips are not exported, including effects, motion, opacity, gain and automation; appearance and mix may differ", p.components))
	}
	p.doc.Project.DurationFrames = project.Frame(p.doc.Project.DurationTicks / frameTicks)
	if p.doc.Project.DurationTicks%frameTicks != 0 {
		p.doc.Project.DurationFrames++
	}
	p.doc.Raw["serializationVersions"] = p.versions
	p.doc.Raw["sequenceObjectId"] = sequence.attr("ObjectID")
	return p.doc, nil
}

func (p *parser) track(ctx context.Context, n *element, kind string, frameTicks int64) error {
	if n.XMLName.Local != "VideoClipTrack" && n.XMLName.Local != "AudioClipTrack" {
		return fmt.Errorf("unsupported track %s", n.XMLName.Local)
	}
	if (kind == "video") != (n.XMLName.Local == "VideoClipTrack") {
		return fmt.Errorf("track %s does not match its group", n.attr("ObjectID"))
	}
	t := n.at("ClipTrack/Track")
	if t == nil {
		return fmt.Errorf("track %s has no Track", n.attr("ObjectID"))
	}
	if err := p.version(n.at("ClipTrack")); err != nil {
		return err
	}
	if err := p.version(t); err != nil {
		return err
	}
	index := len(p.doc.Tracks) + 1
	name := t.text("Name")
	if name == "" {
		name = fmt.Sprintf("%s %s", kind, t.text("Index"))
	}
	track := project.Track{Index: index, Name: name, Kind: kind, Muted: t.text("IsMuted") == "true"}
	p.doc.Tracks = append(p.doc.Tracks, track)
	if transitions := n.at("ClipTrack/TransitionItems/TrackItems"); transitions != nil && len(transitions.Children) > 0 {
		p.warn("W_PREL_TRANSITIONS", fmt.Sprintf("track %s: %d transitions are not exported", n.attr("ObjectID"), len(transitions.Children)))
	}
	if n.at("ClipTrack/ClipItems") == nil {
		return fmt.Errorf("track %s: missing ClipItems", n.attr("ObjectID"))
	}
	items := n.at("ClipTrack/ClipItems/TrackItems")
	if items == nil {
		return nil
	}
	for _, entry := range items.Children {
		if err := ctx.Err(); err != nil {
			return err
		}
		item := p.objects[entry.attr("ObjectRef")]
		if item == nil {
			return fmt.Errorf("unresolved track item %s", entry.attr("ObjectRef"))
		}
		if err := p.clip(item, track, frameTicks); err != nil {
			return err
		}
	}
	return nil
}

func (p *parser) clip(item *element, track project.Track, frameTicks int64) error {
	if err := p.version(item); err != nil {
		return err
	}
	ci := item.at("ClipTrackItem")
	ti := ci.at("TrackItem")
	if ci == nil || ti == nil {
		return fmt.Errorf("unsupported track item %s object %s", item.XMLName.Local, item.attr("ObjectID"))
	}
	if err := p.version(ci); err != nil {
		return err
	}
	if err := p.version(ti); err != nil {
		return err
	}
	start, err := number(ti, "Start", false)
	if err != nil {
		return err
	}
	end, err := number(ti, "End", false)
	if err != nil {
		return err
	}
	if start < 0 || end <= start || end > math.MaxInt64/2 {
		return fmt.Errorf("item %s: invalid timeline range", item.attr("ObjectID"))
	}
	p.doc.Project.DurationTicks = max(p.doc.Project.DurationTicks, end)
	sub, err := p.ref(ci, "SubClip", "SubClip")
	if err != nil {
		return err
	}
	clip, err := p.ref(sub, "Clip", "")
	if err != nil {
		return err
	}
	if track.Kind == "video" && (item.XMLName.Local != "VideoClipTrackItem" || clip.XMLName.Local != "VideoClip") || track.Kind == "audio" && (item.XMLName.Local != "AudioClipTrackItem" || clip.XMLName.Local != "AudioClip") {
		return fmt.Errorf("item %s: clip kind does not match track", item.attr("ObjectID"))
	}
	c := clip.at("Clip")
	if c == nil {
		return fmt.Errorf("object %s: missing Clip", clip.attr("ObjectID"))
	}
	if err := p.version(c); err != nil {
		return err
	}
	in, err := number(c, "InPoint", true)
	if err != nil {
		return err
	}
	out, err := number(c, "OutPoint", false)
	if err != nil {
		return err
	}
	if in < 0 || out <= in || out > math.MaxInt64/2 {
		return fmt.Errorf("item %s: invalid source range", item.attr("ObjectID"))
	}
	source, err := p.ref(c, "Source", "")
	if err != nil {
		return err
	}
	id := "prel-" + item.attr("ObjectID")
	result := project.Clip{ID: id, Kind: track.Kind, TrackIndex: track.Index, TrackName: track.Name, Muted: track.Muted || ci.text("IsMuted") == "true", Confidence: "verified",
		Timing:    &project.TickTiming{SourceIn: in, SourceOut: out, TimelineIn: start, TimelineOut: end},
		Frames:    project.Frames{SourceIn: project.Frame(in / frameTicks), SourceOut: project.Frame(out / frameTicks), TimelineIn: project.Frame(start / frameTicks), TimelineOut: project.Frame(end / frameTicks), Duration: project.Frame((end - start) / frameTicks)},
		RawFields: map[string]any{"objectId": item.attr("ObjectID"), "subClipObjectId": sub.attr("ObjectID"), "clipObjectId": clip.attr("ObjectID"), "sourceObjectId": source.attr("ObjectID")},
	}
	if ci.at("ComponentOwner/Components") != nil {
		p.components++
		result.RawFields["componentChainObjectId"] = ci.at("ComponentOwner/Components").attr("ObjectRef")
	}
	if source.XMLName.Local != "VideoMediaSource" && source.XMLName.Local != "AudioMediaSource" {
		result.Confidence = "unsupported"
		p.warn("W_PREL_SOURCE", fmt.Sprintf("%s: %s is not exported; timeline space is retained", id, source.XMLName.Local))
	} else {
		media, err := p.ref(source, "MediaSource/Media", "Media")
		if err != nil {
			return err
		}
		mi, err := p.readMedia(media, frameTicks)
		if err != nil {
			return err
		}
		result.MediaID = p.doc.Media[mi].ID
		if track.Kind == "video" && p.doc.Media[mi].Video != nil {
			rate, err := number(c, "FrameRate", false)
			if err != nil {
				return err
			}
			if rate <= 0 || rate > ticksPerSecond {
				return fmt.Errorf("clip %s: invalid interpreted frame rate", clip.attr("ObjectID"))
			}
			if ratio(ticksPerSecond, rate) != p.doc.Media[mi].Video.FrameRate {
				result.Confidence = "unsupported"
				p.warn("W_PREL_RETIME", fmt.Sprintf("%s: interpreted source frame rate differs from media; timeline space is retained", id))
			}
		}
		if media.text("Infinite") == "true" && filepath.Ext(media.text("FilePath")) == "" {
			result.Confidence = "unsupported"
			p.warn("W_PREL_TITLE", fmt.Sprintf("%s: embedded title/generator %q is not exported; timeline space is retained", id, media.text("Title")))
		}
	}
	retimed := out-in != end-start || clip.text("FrameHold") != "" && clip.text("FrameHold") != "0"
	if speed := c.text("PlaybackSpeed"); speed != "" {
		value, err := strconv.ParseFloat(speed, 64)
		if err != nil || value != 1 {
			retimed = true
		}
	}
	if retimed {
		result.Confidence = "unsupported"
		p.warn("W_PREL_RETIME", fmt.Sprintf("%s: speed change, frame hold or unequal source/timeline durations is not exported; timeline space is retained", id))
	}
	p.doc.Clips = append(p.doc.Clips, result)
	return nil
}

func (p *parser) readMedia(n *element, frameTicks int64) (int, error) {
	id := n.attr("ObjectID")
	if i, ok := p.media[id]; ok {
		return i, nil
	}
	path := n.text("FilePath")
	m := project.Media{ID: "prel-media-" + id, OriginalPath: path, OriginalName: n.text("Title"), OriginalExtension: strings.ToLower(filepath.Ext(path))}
	if m.OriginalName == "" {
		m.OriginalName = filepath.Base(strings.ReplaceAll(path, "\\", "/"))
	}
	start, err := number(n, "Start", true)
	if err != nil {
		return 0, err
	}
	if start < 0 || start > math.MaxInt64/2 {
		return 0, fmt.Errorf("media %s: invalid start time", id)
	}
	m.StartTicks = start
	for _, kind := range []string{"VideoStream", "AudioStream"} {
		if n.at(kind) == nil {
			continue
		}
		stream, err := p.ref(n, kind, kind)
		if err != nil {
			return 0, err
		}
		duration, err := number(stream, "Duration", true)
		if err != nil {
			return 0, err
		}
		if duration < 0 || duration > math.MaxInt64/2 {
			duration = 0
		}
		m.DurationTicks = max(m.DurationTicks, duration)
		rate, err := number(stream, "FrameRate", false)
		if err != nil {
			return 0, err
		}
		if rate <= 0 || rate > ticksPerSecond {
			return 0, fmt.Errorf("stream %s: invalid frame/sample duration", stream.attr("ObjectID"))
		}
		if kind == "VideoStream" {
			m.HasVideo = n.text("IgnoreVideo") != "true"
			w, h, err := dimensions(stream.text("FrameRect"))
			if err != nil {
				return 0, err
			}
			parText := stream.text("OriginalPAR")
			if stream.text("IsPAROverridden") == "true" {
				parText = stream.text("OverriddenPAR")
			}
			par, err := aspect(parText)
			if err != nil {
				return 0, err
			}
			if stream.text("IsFrameRateOverridden") == "true" {
				return 0, fmt.Errorf("stream %s: overridden frame rates are unsupported", stream.attr("ObjectID"))
			}
			m.Video = &project.VideoInfo{FrameRate: ratio(ticksPerSecond, rate), Width: w, Height: h, FrameCount: project.Frame(duration / rate), PixelAspectRatio: par}
		} else {
			m.HasAudio = n.text("IgnoreAudio") != "true"
			m.Audio = &project.AudioInfo{SampleRate: int(ticksPerSecond / rate)}
			// Only the observed mono/stereo channel layouts are decoded.
			switch stream.text("ChannelType") {
			case "0":
				m.Audio.Channels = 1
			case "1":
				m.Audio.Channels = 2
			default:
				p.warn("W_PREL_AUDIO_LAYOUT", fmt.Sprintf("media %s: unrecognized audio channel layout %q", id, stream.text("ChannelType")))
			}
		}
	}
	m.OriginalDuration = project.Frame(m.DurationTicks / frameTicks)
	i := len(p.doc.Media)
	p.media[id] = i
	p.doc.Media = append(p.doc.Media, m)
	return i, nil
}

func ratio(n, d int64) project.Rational {
	a, b := n, d
	for b != 0 {
		a, b = b, a%b
	}
	return project.Rational{Numerator: n / a, Denominator: d / a}
}

func dimensions(s string) (int, int, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return 0, 0, fmt.Errorf("invalid frame rectangle %q", s)
	}
	var v [4]int
	for i := range v {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err != nil || n < 0 || n > 65536 {
			return 0, 0, fmt.Errorf("invalid frame rectangle %q", s)
		}
		v[i] = n
	}
	if v[2] <= v[0] || v[3] <= v[1] {
		return 0, 0, fmt.Errorf("invalid frame rectangle %q", s)
	}
	return v[2] - v[0], v[3] - v[1], nil
}

func aspect(s string) (*project.Rational, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid pixel aspect ratio %q", s)
	}
	n, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 32)
	if err != nil || n <= 0 {
		return nil, fmt.Errorf("invalid pixel aspect ratio %q", s)
	}
	d, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 32)
	if err != nil || d <= 0 {
		return nil, fmt.Errorf("invalid pixel aspect ratio %q", s)
	}
	r := ratio(n, d)
	return &r, nil
}

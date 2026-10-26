// Package vsp reads version-specific Contents layouts into the generic project
// model. Only counted track records create clips; library paths and empty track
// definitions do not. Binary field evidence is documented in docs/VSP_Documentation.md.
package vsp

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/cfb"
	"github.com/archeopternix/vsp2xml/internal/project"
)

var (
	versionRE     = regexp.MustCompile(`V[0-9]+\.[0-9]+`)
	timecodeRE    = regexp.MustCompile(`[0-9]{2}:[0-9]{2}:[0-9]{2}[.:][0-9]{2}`)
	projectPathRE = regexp.MustCompile(`(?i)[a-z]:\\[^\x00-\x1f\x7f-\xff]*?\.vsp\b`)
)

// ParseFile reads the supported V25 layout. Use ParseVersionedFile for inputs
// whose version is not already known.
func ParseFile(path string) (project.Document, error) {
	doc := project.Document{SchemaVersion: "1.0"}
	data, err := os.ReadFile(path)
	if err != nil {
		return doc, err
	}
	r, err := cfb.Open(data)
	if err != nil {
		return doc, err
	}
	contents, err := r.Stream("Contents")
	if err != nil {
		return doc, err
	}
	return parse(path, int64(len(data)), contents)
}

func parse(path string, fileSize int64, contents []byte) (project.Document, error) {
	if len(contents) < 0xAE3 {
		return project.Document{}, fmt.Errorf("Contents stream is too short for VSP V25 track groups")
	}
	version := first(versionRE.FindString(string(contents[:min(256, len(contents))])))
	if version == "" {
		return project.Document{}, fmt.Errorf("VSP version not found")
	}
	tc := timecodeRE.FindString(string(contents[0x0A:0x15]))
	// Project FPS comes only from the header, never from source or audio packet rates.
	rawFPS := binary.LittleEndian.Uint32(contents[0x45:0x49])
	if rawFPS == 0 {
		return project.Document{}, fmt.Errorf("invalid project frame rate in Contents header")
	}
	fps := project.Rational{Numerator: int64(rawFPS), Denominator: 1000}
	records, unsupported, err := mediaRecords(contents)
	if err != nil {
		return project.Document{}, err
	}
	doc := project.Document{
		SchemaVersion: "1.0",
		Source:        project.Source{FilePath: path, FileName: filepath.Base(path), SizeBytes: fileSize, VSPVersion: version},
		Project: project.Project{Name: projectName(contents, filepath.Base(path)), FrameRate: fps,
			DurationFrames: project.Frame(tcFrames(tc, fps)), DurationTimecode: tc,
			Width: int(binary.LittleEndian.Uint16(contents[0x49:])), Height: int(binary.LittleEndian.Uint16(contents[0x4B:]))},
		Media: []project.Media{}, Tracks: []project.Track{}, Clips: []project.Clip{},
		Raw: map[string]any{"contentsSizeBytes": len(contents)},
	}
	if len(unsupported) != 0 {
		doc.Raw["unsupportedTrackGroups"] = unsupported
		for _, group := range unsupported {
			doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNSUPPORTED_TRACK_GROUP", Severity: "warning",
				Message: fmt.Sprintf("track %q at 0x%04X: %d title clip(s) retained as raw data; omitted from XML", group.Name, group.Offset, group.ClipCount)})
		}
	}
	paths := []string{}
	mediaIndices := map[string]int{}
	trackIndices := map[int]int{}
	var timelineEnd project.Frame
	var transitions []removedTransition
	for _, record := range records {
		r, e := record.start, record.end
		if binary.LittleEndian.Uint32(contents[r:]) == 64 {
			transitions = append(transitions, removedTransition{
				Offset: r, GroupOffset: record.groupOffset, TrackName: record.trackName,
				TimelineIn: project.Frame(binary.LittleEndian.Uint32(contents[r+4:])),
				Duration:   project.Frame(binary.LittleEndian.Uint32(contents[r+16:])),
				Data:       contents[r:record.recordEnd],
			})
			continue
		}
		descriptor := e + record.descriptorExtra
		if record.prefixExtra != 0 {
			doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNEXPORTED_EFFECT", Severity: "warning",
				Message: fmt.Sprintf("video record at 0x%04X: DeShAkE effect retained as raw data; effect omitted from XML", r)})
		}
		kind := "video"
		if binary.LittleEndian.Uint32(contents[r:]) == 2 {
			kind = "audio"
		}
		key := strings.ToLower(record.path)
		index, found := mediaIndices[key]
		if !found {
			index = len(doc.Media)
			mediaIndices[key] = index
			paths = append(paths, record.path)
			doc.Media = append(doc.Media, project.Media{
				ID: fmt.Sprintf("media-%d", index+1), OriginalPath: record.path,
				OriginalName:      filepath.Base(strings.ReplaceAll(record.path, "\\", "/")),
				OriginalExtension: strings.ToLower(filepath.Ext(record.path)),
			})
		}
		media := &doc.Media[index]
		sourceIn := project.Frame(read24(contents, r+8))
		mediaLen := project.Frame(read24(contents, r+12))
		duration := project.Frame(read24(contents, r+16))
		timelineIn := project.Frame(read24(contents, r+4))
		if kind == "video" {
			media.HasVideo = true
			media.OriginalDuration = mediaLen
			media.Video = &project.VideoInfo{
				FrameRate:  project.Rational{Numerator: int64(binary.LittleEndian.Uint32(contents[descriptor+0x20C:])), Denominator: 1000},
				Width:      int(binary.LittleEndian.Uint16(contents[descriptor+0x204:])),
				Height:     int(binary.LittleEndian.Uint16(contents[descriptor+0x206:])),
				FrameCount: project.Frame(binary.LittleEndian.Uint32(contents[descriptor+0x200:])),
			}
		} else {
			media.HasAudio = true
			if !media.HasVideo {
				media.OriginalDuration = mediaLen
			}
		}
		// Embedded audio metadata does not create a separate timeline clip.
		if audio := audioInfo(contents, descriptor, kind); audio != nil {
			media.HasAudio, media.Audio = true, audio
		}
		trackIndex, found := trackIndices[record.group]
		if !found {
			trackIndex = len(doc.Tracks) + 1
			trackIndices[record.group] = trackIndex
			doc.Tracks = append(doc.Tracks, project.Track{Index: trackIndex, Name: record.trackName, Kind: kind})
		}
		clip := project.Clip{
			ID: fmt.Sprintf("clip-%d", len(doc.Clips)+1), MediaID: media.ID, Kind: kind,
			TrackIndex: trackIndex, TrackName: record.trackName,
			Frames: project.Frames{
				Duration: duration, SourceIn: sourceIn, SourceOut: sourceIn + duration,
				TimelineIn: timelineIn, TimelineOut: timelineIn + duration,
			},
			Confidence: "verified", ParserRecordOffset: int64(r),
			RawFields: map[string]any{
				"sourceInOffset":      fmt.Sprintf("0x%04X", r+8),
				"mediaLengthOffset":   fmt.Sprintf("0x%04X", r+12),
				"durationOffset":      fmt.Sprintf("0x%04X", r+16),
				"timelineInOffset":    fmt.Sprintf("0x%04X", r+4),
				"sourceInRawUInt24LE": sourceIn, "mediaLengthRawUInt24LE": mediaLen,
				"durationRawUInt24LE": duration, "timelineInRawUInt24LE": timelineIn,
				"timingRawUInt32LE": []uint32{
					binary.LittleEndian.Uint32(contents[r+4:]), binary.LittleEndian.Uint32(contents[r+8:]),
					binary.LittleEndian.Uint32(contents[r+12:]), binary.LittleEndian.Uint32(contents[r+16:]),
				},
				"trackCode": binary.LittleEndian.Uint32(contents[r+0x14:]),
				"groupCode": record.groupCode, "groupOffset": record.groupOffset,
				"groupClipCount": record.groupCount, "recordSizeBytes": record.recordEnd - r,
			},
		}
		if kind == "video" {
			clip.RawFields["videoModeRawUInt32LE"] = binary.LittleEndian.Uint32(contents[r+0x74:])
			clip.RawFields["videoAudioDescriptorMeaning"] = "strongly_inferred"
			clip.RawFields["precedingGapRawUInt32LE"] = binary.LittleEndian.Uint32(contents[r+0x166+record.prefixExtra:])
			clip.RawFields["videoDescriptorMeaning"] = "strongly_inferred"
			if record.descriptorExtra != 0 {
				clip.RawFields["keyframeEntryCount"] = binary.LittleEndian.Uint32(contents[e+0x48:])
				clip.RawFields["keyframeEntriesRaw"] = contents[e+0x4C : descriptor+0xD4]
				doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNEXPORTED_KEYFRAMES", Severity: "warning",
					Message: fmt.Sprintf("%s: three video keyframe entries retained as raw data; keyframe automation omitted from XML", clip.ID)})
			}
			if record.prefixExtra != 0 {
				clip.RawFields["sourcePathLengthOffset"] = fmt.Sprintf("0x%04X", record.pathOffset)
				clip.RawFields["extraPrefixBytes"] = record.prefixExtra
				clip.RawFields["effectPrefixRaw"] = contents[r : record.pathOffset+1]
			}
		} else {
			clip.AudioRole = "dialogue"
			if record.group >= 53 {
				clip.AudioRole = "music"
			}
			count := int(binary.LittleEndian.Uint32(contents[e+0x3E:]))
			positions := make([]uint32, count)
			for j := range count {
				positions[j] = binary.LittleEndian.Uint32(contents[e+0x46+j*0x44:])
			}
			clip.RawFields["audioEntryCount"], clip.RawFields["audioEntryPositionsRawUInt32LE"] = count, positions
			// Retain the previous audio raw keys with their now established meaning.
			clip.RawFields["rawEndOrLengthOffset"] = fmt.Sprintf("0x%04X", r+12)
			clip.RawFields["rawEndOrLengthUInt24LE"] = mediaLen
			clip.RawFields["endMeaning"], clip.RawFields["trackAssignment"] = "untrimmed_source_length", "record_group"
		}
		for _, offset := range []int{4, 8, 12, 16} {
			if contents[r+offset+3] != 0 {
				clip.Confidence = "candidate"
				doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNKNOWN_TIMING_WIDTH", Severity: "warning",
					Message: fmt.Sprintf("%s: nonzero upper timing byte; full timing-slot interpretation is unknown", clip.ID)})
				break
			}
		}
		doc.Clips = append(doc.Clips, clip)
		timelineEnd = max(timelineEnd, clip.Frames.TimelineOut)
	}
	for i := range doc.Clips {
		video := &doc.Clips[i]
		if video.Kind != "video" || video.RawFields["videoModeRawUInt32LE"] != uint32(9) {
			continue
		}
		// Mode 9 also occurs on overlays. Infer separation only with a unique
		// video and audio pair sharing the same media and source range.
		videos, audios := 0, 0
		for _, clip := range doc.Clips {
			if clip.MediaID != video.MediaID || clip.Frames.SourceIn != video.Frames.SourceIn || clip.Frames.SourceOut != video.Frames.SourceOut {
				continue
			}
			if clip.Kind == "video" {
				videos++
			} else if clip.Kind == "audio" {
				audios++
			}
		}
		if videos == 1 && audios == 1 {
			enabled := false
			video.AudioEnabled = &enabled
			video.RawFields["audioSeparationMeaning"] = "strongly_inferred"
		}
	}
	if len(transitions) != 0 {
		if err := removeTransitions(&doc, transitions); err != nil {
			return project.Document{}, err
		}
		doc.Raw["removedTransitions"] = transitions
	}
	doc.Raw["mediaPaths"] = paths
	doc.Raw["timelineEndFrames"] = timelineEnd
	if tc == "" {
		doc.Project.DurationFrames = timelineEnd
	}
	if len(doc.Clips) > 0 && doc.Project.DurationFrames != timelineEnd {
		doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_DURATION_MISMATCH", Severity: "warning",
			Message: fmt.Sprintf("header duration is %d frames, parsed clip duration is %d frames", doc.Project.DurationFrames, timelineEnd)})
	}
	doc.SeparateCameraAudio()
	return doc, nil
}

type removedTransition struct {
	Offset      int           `json:"offset"`
	GroupOffset int           `json:"groupOffset"`
	TrackName   string        `json:"trackName"`
	TimelineIn  project.Frame `json:"timelineIn"`
	Duration    project.Frame `json:"duration"`
	Data        []byte        `json:"data"`
}

func removeTransitions(doc *project.Document, transitions []removedTransition) error {
	for _, transition := range transitions {
		var indices []int
		for i, clip := range doc.Clips {
			if clip.Kind == "video" && clip.RawFields["groupOffset"] == transition.GroupOffset {
				indices = append(indices, i)
			}
		}
		slices.SortFunc(indices, func(a, b int) int {
			return int(doc.Clips[a].Frames.TimelineIn - doc.Clips[b].Frames.TimelineIn)
		})
		message := fmt.Sprintf("transition at 0x%04X on track %q removed; gaps and later clip positions preserved", transition.Offset, transition.TrackName)
		for i := 1; i < len(indices); i++ {
			left, right := &doc.Clips[indices[i-1]], &doc.Clips[indices[i]]
			overlap := left.Frames.TimelineOut - right.Frames.TimelineIn
			if overlap <= 0 || transition.TimelineIn >= left.Frames.TimelineOut || transition.TimelineIn+transition.Duration <= right.Frames.TimelineIn {
				continue
			}
			if transition.TimelineIn != right.Frames.TimelineIn || transition.Duration != overlap {
				return fmt.Errorf("transition at 0x%04X does not match the adjacent video overlap", transition.Offset)
			}
			trimLeft, trimRight := overlap/2, overlap-overlap/2
			if trimLeft >= left.Frames.Duration || trimRight >= right.Frames.Duration {
				return fmt.Errorf("transition at 0x%04X would consume an entire video clip", transition.Offset)
			}
			for _, clip := range []*project.Clip{left, right} {
				if _, exists := clip.RawFields["originalFramesBeforeTransitionRemoval"]; !exists {
					clip.RawFields["originalFramesBeforeTransitionRemoval"] = clip.Frames
				}
			}
			left.Frames.SourceOut -= trimLeft
			left.Frames.TimelineOut -= trimLeft
			left.Frames.Duration -= trimLeft
			right.Frames.SourceIn += trimRight
			right.Frames.TimelineIn += trimRight
			right.Frames.Duration -= trimRight
			message += fmt.Sprintf("; trimmed %s end by %d frames and %s start by %d frames", left.ID, trimLeft, right.ID, trimRight)
			break
		}
		doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_REMOVED_TRANSITION", Severity: "warning", Message: message})
	}
	return nil
}

func read24(b []byte, off int) uint32 {
	return uint32(b[off]) | uint32(b[off+1])<<8 | uint32(b[off+2])<<16
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func first(s string) string { return s }

func tcFrames(tc string, fps project.Rational) int64 {
	if tc == "" {
		return 0
	}
	var h, m, s, f int
	if _, err := fmt.Sscanf(strings.ReplaceAll(tc, ".", ":"), "%d:%d:%d:%d", &h, &m, &s, &f); err != nil {
		return 0
	}
	// Timecodes count nominal frames; XML seconds use the exact header rate.
	nominalFPS := (fps.Numerator + fps.Denominator/2) / fps.Denominator
	return int64((h*60+m)*60+s)*nominalFPS + int64(f)
}

// Records are counted within 61 V25 groups, including empty track definitions.
type mediaRecord struct {
	path, trackName                           string
	start, end, recordEnd, group, groupOffset int
	pathOffset, prefixExtra                   int
	descriptorExtra                           int
	groupCode, groupCount                     uint32
}

type unsupportedTrackGroup struct {
	Index     int    `json:"index"`
	Code      uint32 `json:"code"`
	ClipCount uint32 `json:"clipCount"`
	Name      string `json:"name"`
	Offset    int    `json:"offset"`
	// Opaque bytes are base64 encoded by the JSON encoder.
	Data []byte `json:"data"`
}

// mediaRecords follows group counts and variable record lengths rather than
// scanning arbitrary paths, which would also find unused library sources.
// Descriptor offsets are relative to the length-prefixed source path's end.
func mediaRecords(b []byte) ([]mediaRecord, []unsupportedTrackGroup, error) {
	var records []mediaRecord
	var unsupported []unsupportedTrackGroup
	t := 0xAE3
	for group := range 61 {
		if t+8 > len(b) {
			return nil, nil, fmt.Errorf("truncated track group at 0x%04X", t)
		}
		code, count := binary.LittleEndian.Uint32(b[t:]), binary.LittleEndian.Uint32(b[t+4:])
		expectedCode := uint32(group)
		if group >= 50 {
			expectedCode = uint32(group - 43)
		}
		if code != expectedCode {
			return nil, nil, fmt.Errorf("unsupported track group code %d at 0x%04X; expected %d", code, t, expectedCode)
		}
		firstRecord := len(records)
		r := t + 8
		// Title payloads have no supported media-record layout. Preserve a whole
		// group only when its footer and the following group are unambiguous.
		if (group == 50 || group == 51) && count != 0 {
			footer, name, err := titleGroupFooter(b, r, code+1)
			if err != nil {
				return nil, nil, err
			}
			unsupported = append(unsupported, unsupportedTrackGroup{
				Index: group, Code: code, ClipCount: count, Name: name, Offset: t, Data: b[r:footer],
			})
			t = footer + 0x22 + int(b[footer+0x21])
			continue
		}
		for range count {
			if r+0x184 > len(b) {
				return nil, nil, fmt.Errorf("truncated clip record at 0x%04X", r)
			}
			if binary.LittleEndian.Uint32(b[r:]) == 64 {
				// Only the observed V25 BWOUT layout has a verified boundary.
				end := r + 0x227
				if end > len(b) || binary.LittleEndian.Uint32(b[r+0x183:]) != 0x94 ||
					!bytes.Contains(b[r+0x18B:end], []byte("BWOUT.VFX\x00")) ||
					binary.LittleEndian.Uint32(b[r+16:]) == 0 {
					return nil, nil, fmt.Errorf("unsupported or truncated transition layout at 0x%04X", r)
				}
				records = append(records, mediaRecord{start: r, recordEnd: end, group: group, groupOffset: t, groupCode: code, groupCount: count})
				r = end
				continue
			}
			if recordType := binary.LittleEndian.Uint32(b[r:]); recordType != 1 && recordType != 2 {
				return nil, nil, fmt.Errorf("unsupported clip record type %d at 0x%04X", recordType, r)
			}
			pathOffset, extra := r+0x183, 0
			// Observed V25 variant: one DeShAkE block extends the common
			// prefix by 383 bytes. Other effect layouts remain unsupported.
			if binary.LittleEndian.Uint32(b[r:]) == 1 &&
				binary.LittleEndian.Uint32(b[r+0x78:]) == 1 &&
				bytes.Equal(b[r+0x93:r+0x9B], []byte("\x07DeShAkE")) {
				extra = 0x17F
				pathOffset += extra
			}
			if pathOffset >= len(b) {
				return nil, nil, fmt.Errorf("truncated source path at 0x%04X", r)
			}
			length := int(b[pathOffset])
			e := pathOffset + 1 + length
			if e > len(b) {
				return nil, nil, fmt.Errorf("truncated source path at 0x%04X", r)
			}
			path := string(b[pathOffset+1 : e])
			if !windowsSourcePath(path) {
				return nil, nil, fmt.Errorf("unsupported source path layout at 0x%04X (length byte at 0x%04X)", r, pathOffset)
			}
			end, descriptorExtra := 0, 0
			switch binary.LittleEndian.Uint32(b[r:]) {
			case 1:
				end = e + 0x32E
				if end > len(b) {
					return nil, nil, fmt.Errorf("truncated video record at 0x%04X", r)
				}
				entries := binary.LittleEndian.Uint32(b[e+0x48:])
				if entries != 2 && entries != 3 {
					return nil, nil, fmt.Errorf("unsupported video record layout at 0x%04X: keyframe entry count %d", r, entries)
				}
				// The observed third keyframe entry shifts the source descriptor
				// and record end by one 68-byte entry, without changing clip timing.
				descriptorExtra = (int(entries) - 2) * 0x44
				end += descriptorExtra
				if end > len(b) {
					return nil, nil, fmt.Errorf("truncated video keyframe record at 0x%04X", r)
				}
				descriptor := e + descriptorExtra
				if descriptorExtra != 0 && binary.LittleEndian.Uint32(b[descriptor+0xE8:]) != 0x174 {
					return nil, nil, fmt.Errorf("unsupported video source descriptor at 0x%04X", r)
				}
				if (extra != 0 || descriptorExtra != 0) && (descriptor+0xEC+length >= end || !bytes.Equal(b[descriptor+0xEC:descriptor+0xEC+length], []byte(path)) || b[descriptor+0xEC+length] != 0) {
					return nil, nil, fmt.Errorf("unverified extended video descriptor at 0x%04X", r)
				}
			case 2:
				if e+0x42 > len(b) {
					return nil, nil, fmt.Errorf("truncated audio record at 0x%04X", r)
				}
				k := uint64(binary.LittleEndian.Uint32(b[e+0x3E:]))
				recordEnd := uint64(e) + 0x42 + k*0x44 + 0x0D
				if recordEnd > uint64(len(b)) {
					return nil, nil, fmt.Errorf("truncated audio entries at 0x%04X", r)
				}
				end = int(recordEnd)
			default:
				return nil, nil, fmt.Errorf("unsupported clip record type at 0x%04X", r)
			}
			records = append(records, mediaRecord{
				path: path, start: r, end: e, recordEnd: end, pathOffset: pathOffset, prefixExtra: extra,
				descriptorExtra: descriptorExtra,
				group:           group, groupOffset: t, groupCode: code, groupCount: count,
			})
			r = end
		}
		if r+0x22 > len(b) {
			return nil, nil, fmt.Errorf("truncated track footer at 0x%04X", r)
		}
		if !trackFooter(b, r) {
			return nil, nil, fmt.Errorf("unsupported track footer at 0x%04X", r)
		}
		n := int(b[r+0x21])
		if r+0x22+n > len(b) {
			return nil, nil, fmt.Errorf("truncated track name at 0x%04X", r)
		}
		name := decodeTrackName(b[r+0x22 : r+0x22+n])
		for i := firstRecord; i < len(records); i++ {
			records[i].trackName = name
		}
		t = r + 0x22 + n
	}
	return records, unsupported, nil
}

func windowsSourcePath(path string) bool {
	if len(path) < 4 || strings.IndexByte(path, 0) >= 0 {
		return false
	}
	return ((path[0] >= 'A' && path[0] <= 'Z' || path[0] >= 'a' && path[0] <= 'z') && path[1:3] == ":\\") || strings.HasPrefix(path, `\\`)
}

func titleGroupFooter(b []byte, start int, nextCode uint32) (int, string, error) {
	found, name := -1, ""
	for f := start; f+0x22+8 <= len(b); f++ {
		if !trackFooter(b, f) {
			continue
		}
		n := int(b[f+0x21])
		next := f + 0x22 + n
		if n == 0 || next+8 > len(b) || binary.LittleEndian.Uint32(b[next:]) != nextCode {
			continue
		}
		valid := true
		for _, c := range b[f+0x22 : next] {
			if c < 0x20 || c == 0x7F {
				valid = false
			}
		}
		if !valid {
			continue
		}
		if found >= 0 {
			return 0, "", fmt.Errorf("ambiguous title group footer after 0x%04X", start)
		}
		found, name = f, decodeTrackName(b[f+0x22:next])
	}
	if found < 0 {
		return 0, "", fmt.Errorf("unsupported title group layout at 0x%04X", start)
	}
	return found, name, nil
}

func trackFooter(b []byte, f int) bool {
	var zeros [21]byte
	return f >= 0 && f+0x22 <= len(b) && binary.LittleEndian.Uint32(b[f:]) == 0 &&
		(binary.LittleEndian.Uint32(b[f+4:]) == 0 || binary.LittleEndian.Uint32(b[f+4:]) == 5) &&
		binary.LittleEndian.Uint32(b[f+8:]) == 0x201 && bytes.Equal(b[f+12:f+0x21], zeros[:])
}

// The observed one-byte Ü is shared by Windows-1252 and ISO-8859-1.
func decodeTrackName(b []byte) string {
	return strings.ReplaceAll(string(b), "\xDC", "Ü")
}

// audioInfo decodes plausible PCM metadata for the known record kind. Byte rate
// is decoded PCM throughput, not compressed source bitrate. Neither filenames
// nor unidentified descriptor values establish a bitrate or codec ID.
func audioInfo(b []byte, end int, kind string) *project.AudioInfo {
	if end+0x2C > len(b) {
		return nil
	}
	a := &project.AudioInfo{
		Channels:      int(binary.LittleEndian.Uint16(b[end+0x1E:])),
		SampleRate:    int(binary.LittleEndian.Uint32(b[end+0x20:])),
		PCMByteRate:   int(binary.LittleEndian.Uint32(b[end+0x24:])),
		BlockAlign:    int(binary.LittleEndian.Uint16(b[end+0x28:])),
		BitsPerSample: int(binary.LittleEndian.Uint16(b[end+0x2A:])),
	}
	if kind == "video" {
		if end+0x224 > len(b) {
			return nil
		}
		a.Channels = int(binary.LittleEndian.Uint16(b[end+0x21C:]))
		a.BitsPerSample = int(binary.LittleEndian.Uint16(b[end+0x21E:]))
		a.SampleRate = int(binary.LittleEndian.Uint32(b[end+0x220:]))
		a.BlockAlign = a.Channels * a.BitsPerSample / 8
		a.PCMByteRate = a.SampleRate * a.BlockAlign
	}
	if a.Channels < 1 || a.Channels > 8 || a.SampleRate < 8000 || a.SampleRate > 384000 || a.BitsPerSample < 1 || a.BitsPerSample > 64 || a.BitsPerSample%8 != 0 || a.BlockAlign != a.Channels*a.BitsPerSample/8 || a.PCMByteRate != a.SampleRate*a.BlockAlign {
		return nil
	}
	return a
}

// projectName prefers the last internal ASCII .VSP path over the input filename.
// Normalize Windows separators before filepath.Base so this also works on Unix.
func projectName(b []byte, fallback string) string {
	paths := projectPathRE.FindAllString(string(b), -1)
	if len(paths) == 0 {
		return fallback
	}
	return filepath.Base(strings.ReplaceAll(paths[len(paths)-1], "\\", "/"))
}

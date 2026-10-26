package vsp

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/project"
)

// parseV9 implements the layout inferred from Marco_2006_BadKleinkirchheim.VSP;
// that sample is not bundled. V9 has five groups, full uint32 timing slots and
// 36-byte counted entries, unlike V25. See section 9 of the format specification.
// Accepted clips use verified model confidence, not independently verified playback.
func parseV9(path string, size int64, b []byte) (project.Document, error) {
	if len(b) < 0x5B3 || !bytes.Equal(b[:5], []byte("\x049.00")) {
		return project.Document{}, fmt.Errorf("invalid or truncated VSP 9.00 header")
	}
	fps := project.Rational{Numerator: int64(binary.LittleEndian.Uint32(b[0x3F:])), Denominator: 1000}
	tc := timecodeRE.FindString(string(b[0x08:0x13]))
	if fps.Numerator == 0 || tc == "" {
		return project.Document{}, fmt.Errorf("invalid VSP 9.00 project frame rate or timecode")
	}
	doc := project.Document{
		SchemaVersion: "1.0",
		Source:        project.Source{FilePath: path, FileName: filepath.Base(path), SizeBytes: size, VSPVersion: "9.00"},
		Project: project.Project{Name: projectName(b, filepath.Base(path)), FrameRate: fps,
			DurationFrames: project.Frame(tcFrames(tc, fps)), DurationTimecode: tc,
			Width: int(binary.LittleEndian.Uint16(b[0x43:])), Height: int(binary.LittleEndian.Uint16(b[0x45:]))},
		Media: []project.Media{}, Tracks: []project.Track{}, Clips: []project.Clip{},
		Raw: map[string]any{"contentsSizeBytes": len(b)},
	}
	mediaIndices := map[string]int{}
	var paths []string
	var unsupported []unsupportedTrackGroup
	var timelineEnd project.Frame
	names := []string{"Video", "Overlay", "Title", "Voice", "Music"}
	t := 0x5AB
	for group, name := range names {
		if t+8 > len(b) || binary.LittleEndian.Uint32(b[t:]) != uint32(group) {
			return project.Document{}, fmt.Errorf("unsupported VSP 9.00 track group %d at 0x%04X", group, t)
		}
		count := binary.LittleEndian.Uint32(b[t+4:])
		r := t + 8
		if (group == 1 || group == 2) && count != 0 {
			next, err := v9NextGroup(b, r, group+1)
			if err != nil {
				return project.Document{}, err
			}
			unsupported = append(unsupported, unsupportedTrackGroup{Index: group, Code: uint32(group),
				ClipCount: count, Name: name, Offset: t, Data: b[r : next-4]})
			doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNSUPPORTED_TRACK_GROUP", Severity: "warning",
				Message: fmt.Sprintf("VSP 9.00 track %q: %d image/title record(s) retained as raw data; omitted from XML", name, count)})
			t = next
			continue
		}
		kind, recordType := "video", uint32(1)
		if group >= 3 {
			kind, recordType = "audio", 2
		}
		trackIndex := len(doc.Tracks) + 1
		if count != 0 {
			doc.Tracks = append(doc.Tracks, project.Track{Index: trackIndex, Name: name, Kind: kind})
		}
		for range count {
			if r+0x116 > len(b) || binary.LittleEndian.Uint32(b[r:]) != recordType || binary.LittleEndian.Uint32(b[r+0x14:]) != uint32(group) {
				return project.Document{}, fmt.Errorf("unsupported VSP 9.00 %s record at 0x%04X", kind, r)
			}
			p := r + 0x115
			effect := binary.LittleEndian.Uint32(b[r+0x78:])
			if effect != 0 {
				// The supplied V9 project has four identical uvColAdj prefix layouts.
				if kind != "video" || effect != 1 || !bytes.Equal(b[r+0x90:r+0x9F], []byte("\x0eUlead uvColAdj")) {
					return project.Document{}, fmt.Errorf("unsupported VSP 9.00 effect prefix at 0x%04X", r)
				}
				p += 0x277
			}
			if p >= len(b) || p+1+int(b[p]) > len(b) {
				return project.Document{}, fmt.Errorf("truncated VSP 9.00 source path at 0x%04X", r)
			}
			e := p + 1 + int(b[p])
			sourcePath := decodeV9Text(b[p+1 : e])
			if !windowsSourcePath(sourcePath) {
				return project.Document{}, fmt.Errorf("unsupported VSP 9.00 source path at 0x%04X", p)
			}
			countOffset, entriesOffset, tailSize := 0x48, 0x4C, 0x10
			if kind == "audio" {
				countOffset, entriesOffset, tailSize = 0x3E, 0x42, 0x0C
			}
			if e+entriesOffset > len(b) {
				return project.Document{}, fmt.Errorf("truncated VSP 9.00 descriptor at 0x%04X", e)
			}
			entries := binary.LittleEndian.Uint32(b[e+countOffset:])
			end := uint64(e+entriesOffset) + uint64(entries)*0x24 + uint64(tailSize)
			if end > uint64(len(b)) {
				return project.Document{}, fmt.Errorf("truncated VSP 9.00 keyframe entries at 0x%04X", e)
			}
			key := strings.ToLower(sourcePath)
			index, exists := mediaIndices[key]
			if !exists {
				index = len(doc.Media)
				mediaIndices[key] = index
				paths = append(paths, sourcePath)
				doc.Media = append(doc.Media, project.Media{ID: fmt.Sprintf("media-%d", index+1), OriginalPath: sourcePath,
					OriginalName: filepath.Base(strings.ReplaceAll(sourcePath, "\\", "/")), OriginalExtension: strings.ToLower(filepath.Ext(sourcePath))})
			}
			media := &doc.Media[index]
			media.OriginalDuration = project.Frame(binary.LittleEndian.Uint32(b[r+12:]))
			if kind == "video" {
				// V9 camera clips assume source audio; channel and rate metadata remain unknown.
				media.HasVideo, media.HasAudio = true, true
			} else {
				media.HasAudio = true
				media.Audio = v9AudioInfo(b[e:])
			}
			timelineIn := project.Frame(binary.LittleEndian.Uint32(b[r+4:]))
			sourceIn := project.Frame(binary.LittleEndian.Uint32(b[r+8:]))
			duration := project.Frame(binary.LittleEndian.Uint32(b[r+16:]))
			if duration == 0 || sourceIn+duration > media.OriginalDuration {
				return project.Document{}, fmt.Errorf("invalid VSP 9.00 source range at 0x%04X", r)
			}
			clip := project.Clip{ID: fmt.Sprintf("clip-%d", len(doc.Clips)+1), MediaID: media.ID, Kind: kind,
				TrackIndex: trackIndex, TrackName: name, Confidence: "verified", ParserRecordOffset: int64(r),
				Frames: project.Frames{Duration: duration, SourceIn: sourceIn, SourceOut: sourceIn + duration,
					TimelineIn: timelineIn, TimelineOut: timelineIn + duration},
				RawFields: map[string]any{"groupCode": group, "groupOffset": t, "groupClipCount": count,
					"recordSizeBytes": int(end) - r, "sourcePathLengthOffset": fmt.Sprintf("0x%04X", p),
					"keyframeEntryCount": entries, "timingMeaning": "strongly_inferred_v9_uint32_frames"},
			}
			if kind == "audio" {
				clip.AudioRole = "dialogue"
				if group == 4 {
					clip.AudioRole = "music"
				}
			}
			if effect != 0 {
				clip.RawFields["effectPrefixRaw"] = b[r : p+1]
				doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNEXPORTED_EFFECT", Severity: "warning",
					Message: fmt.Sprintf("%s: VSP 9.00 uvColAdj effect retained as raw data; omitted from XML", clip.ID)})
			}
			doc.Clips = append(doc.Clips, clip)
			timelineEnd = max(timelineEnd, clip.Frames.TimelineOut)
			r = int(end)
		}
		// Only the observed zero transition-count footer is supported.
		if r+4 > len(b) || binary.LittleEndian.Uint32(b[r:]) != 0 {
			return project.Document{}, fmt.Errorf("unsupported VSP 9.00 track footer or transitions at 0x%04X", r)
		}
		t = r + 4
	}
	doc.Raw["mediaPaths"], doc.Raw["timelineEndFrames"] = paths, timelineEnd
	if len(unsupported) != 0 {
		doc.Raw["unsupportedTrackGroups"] = unsupported
	}
	if doc.Project.DurationFrames != timelineEnd {
		doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_DURATION_MISMATCH", Severity: "warning",
			Message: fmt.Sprintf("header duration is %d frames, parsed clip duration is %d frames", doc.Project.DurationFrames, timelineEnd)})
	}
	return doc, nil
}

// v9NextGroup preserves opaque image/title payloads only when exactly one next
// group matches the observed footer and record checks. It does not decode titles.
func v9NextGroup(b []byte, start, group int) (int, error) {
	found := -1
	for t := start + 4; t+8 <= len(b); t++ {
		if binary.LittleEndian.Uint32(b[t-4:]) != 0 || binary.LittleEndian.Uint32(b[t:]) != uint32(group) {
			continue
		}
		count := binary.LittleEndian.Uint32(b[t+4:])
		r := t + 8
		if count == 0 {
			if r+8 > len(b) || binary.LittleEndian.Uint32(b[r:]) != 0 || binary.LittleEndian.Uint32(b[r+4:]) != uint32(group+1) {
				continue
			}
		} else {
			typ := uint32(16)
			if group == 3 {
				typ = 2
			}
			if uint64(count)*0x116 > uint64(len(b)-r) || r+0x18 > len(b) || binary.LittleEndian.Uint32(b[r:]) != typ || binary.LittleEndian.Uint32(b[r+0x14:]) != uint32(group) {
				continue
			}
		}
		if found >= 0 {
			return 0, fmt.Errorf("ambiguous VSP 9.00 unsupported track boundary after 0x%04X", start)
		}
		found = t
	}
	if found < 0 {
		return 0, fmt.Errorf("unsupported VSP 9.00 track boundary after 0x%04X", start)
	}
	return found, nil
}

func decodeV9Text(b []byte) string {
	// V9 paths in the supplied project use Windows-1252, including accented names.
	controls := []rune("€\u0081‚ƒ„…†‡ˆ‰Š‹Œ\u008dŽ\u008f\u0090‘’“”•–—˜™š›œ\u009džŸ")
	var result strings.Builder
	for _, c := range b {
		r := rune(c)
		if c >= 0x80 && c < 0xA0 {
			r = controls[c-0x80]
		}
		result.WriteRune(r)
	}
	return result.String()
}

func v9AudioInfo(b []byte) *project.AudioInfo {
	a := &project.AudioInfo{
		Channels:      int(binary.LittleEndian.Uint16(b[0x1E:])),
		SampleRate:    int(binary.LittleEndian.Uint32(b[0x20:])),
		PCMByteRate:   int(binary.LittleEndian.Uint32(b[0x24:])),
		BitsPerSample: int(binary.LittleEndian.Uint16(b[0x2A:])),
	}
	// The V9 compressed-audio descriptor stores no decoded PCM block alignment.
	a.BlockAlign = a.Channels * a.BitsPerSample / 8
	if a.Channels < 1 || a.Channels > 8 || a.SampleRate < 8000 || a.SampleRate > 384000 ||
		a.BitsPerSample < 1 || a.BitsPerSample > 64 || a.BitsPerSample%8 != 0 || a.PCMByteRate != a.SampleRate*a.BlockAlign {
		return nil
	}
	return a
}

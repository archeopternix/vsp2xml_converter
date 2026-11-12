package vsp

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/archeopternix/vsp2xml/internal/project"
)

// parseV6 follows the compact records observed in Italien2003.VSP and Canada2004.VSP. Timing
// interpretation is inferred from source bounds and the contiguous video edits;
// playback against the original media has not been independently verified.
func parseV6(path string, size int64, b []byte) (project.Document, error) {
	if len(b) < 0x54D || !bytes.Equal(b[:5], []byte("\x046.01")) {
		return project.Document{}, fmt.Errorf("invalid or truncated VSP 6.01 header")
	}
	fps := project.Rational{Numerator: int64(binary.LittleEndian.Uint32(b[0x3F:])), Denominator: 1000}
	tc := timecodeRE.FindString(string(b[0x08:0x13]))
	if fps.Numerator == 0 || tc == "" {
		return project.Document{}, fmt.Errorf("invalid VSP 6.01 project frame rate or timecode")
	}
	doc := newDocument(path, size, "6.01", b, project.Project{
		FrameRate: fps, DurationTimecode: tc,
		Width: int(binary.LittleEndian.Uint16(b[0x43:])), Height: int(binary.LittleEndian.Uint16(b[0x45:])),
	})
	mediaIndices := map[string]int{}
	var paths []string
	var unsupported []unsupportedTrackGroup
	var transitions []removedTransition
	var timelineEnd project.Frame
	t := 0x545
	for group, name := range []string{"Video", "Overlay", "Title", "Voice", "Music"} {
		if t+8 > len(b) || binary.LittleEndian.Uint32(b[t:]) != uint32(group) {
			return project.Document{}, fmt.Errorf("unsupported VSP 6.01 track group %d at 0x%04X", group, t)
		}
		count := binary.LittleEndian.Uint32(b[t+4:])
		r := t + 8
		kind, recordType := "video", uint32(1)
		if group == 2 {
			recordType = 16
		} else if group >= 3 {
			kind, recordType = "audio", 2
		}
		trackIndex := len(doc.Tracks) + 1
		if count != 0 && group != 2 {
			doc.Tracks = append(doc.Tracks, project.Track{Index: trackIndex, Name: name, Kind: kind})
		}
		for range count {
			if r+0x98 > len(b) {
				return project.Document{}, fmt.Errorf("unsupported VSP 6.01 %s record at 0x%04X", name, r)
			}
			typ := binary.LittleEndian.Uint32(b[r:])
			if group < 2 && typ == 64 {
				// The observed BOARD and PUSH transitions have fixed 0x94-byte payloads.
				end := r + 0x12C
				if end > len(b) || binary.LittleEndian.Uint32(b[r+0x14:]) != uint32(group) ||
					binary.LittleEndian.Uint32(b[r+0x94:]) != 0x94 ||
					(!bytes.Equal(b[r+0xB0:r+0xBA], []byte("BOARD.VFX\x00")) &&
						!bytes.Equal(b[r+0xB0:r+0xB9], []byte("PUSH.VFX\x00"))) ||
					binary.LittleEndian.Uint32(b[r+16:]) == 0 {
					return project.Document{}, fmt.Errorf("unsupported VSP 6.01 transition at 0x%04X", r)
				}
				transitions = append(transitions, removedTransition{Offset: r, GroupOffset: t, TrackName: name,
					TimelineIn: project.Frame(binary.LittleEndian.Uint32(b[r+4:])),
					Duration:   project.Frame(binary.LittleEndian.Uint32(b[r+16:])), Data: b[r:end]})
				r = end
				continue
			}
			still := group < 2 && typ == 4
			if (typ != recordType && !still) || binary.LittleEndian.Uint32(b[r+0x14:]) != uint32(group) {
				return project.Document{}, fmt.Errorf("unsupported VSP 6.01 %s record at 0x%04X", name, r)
			}
			if group == 2 {
				// Titles have a uint32-sized opaque payload and a four-byte tail.
				end := uint64(r) + 0x9C + uint64(binary.LittleEndian.Uint32(b[r+0x94:]))
				if end > uint64(len(b)) {
					return project.Document{}, fmt.Errorf("truncated VSP 6.01 title at 0x%04X", r)
				}
				r = int(end)
				continue
			}
			p := r + 0x94
			e := p + 1 + int(b[p])
			tail := 0x20
			if still {
				// BMP descriptors store a double, a counted format name and three uint32 slots.
				if e+0x23 > len(b) || !bytes.Equal(b[e+8:e+23], []byte("\x0eWindows Bitmap")) {
					return project.Document{}, fmt.Errorf("unsupported VSP 6.01 image descriptor at 0x%04X", e)
				}
				tail = 0x23
			}
			if kind == "audio" {
				tail = 0x2E
			}
			if e+tail > len(b) {
				return project.Document{}, fmt.Errorf("truncated VSP 6.01 source descriptor at 0x%04X", p)
			}
			sourcePath := decodeLegacyText(b[p+1 : e])
			if !windowsSourcePath(sourcePath) {
				return project.Document{}, fmt.Errorf("unsupported VSP 6.01 source path at 0x%04X", p)
			}
			index, added := registerMedia(&doc, mediaIndices, sourcePath)
			if added {
				paths = append(paths, sourcePath)
			}
			media := &doc.Media[index]
			media.OriginalDuration = project.Frame(binary.LittleEndian.Uint32(b[r+12:]))
			if kind == "video" {
				// Like V9, camera clips assume source audio; its format is unknown.
				media.HasVideo = true
				if !still {
					media.HasAudio = true
				}
			} else {
				media.HasAudio = true
				media.Audio = legacyAudioInfo(b[e:])
			}
			timelineIn := project.Frame(binary.LittleEndian.Uint32(b[r+4:]))
			sourceIn := project.Frame(binary.LittleEndian.Uint32(b[r+8:]))
			duration := project.Frame(binary.LittleEndian.Uint32(b[r+16:]))
			if duration == 0 || sourceIn+duration > media.OriginalDuration {
				return project.Document{}, fmt.Errorf("invalid VSP 6.01 source range at 0x%04X", r)
			}
			clip := project.Clip{ID: fmt.Sprintf("clip-%d", len(doc.Clips)+1), MediaID: media.ID, Kind: kind,
				TrackIndex: trackIndex, TrackName: name, Confidence: "verified", ParserRecordOffset: int64(r),
				Frames: newFrames(sourceIn, timelineIn, duration),
				RawFields: map[string]any{"groupCode": group, "groupOffset": t, "groupClipCount": count, "recordType": typ,
					"recordSizeBytes": e + tail - r, "sourcePathLengthOffset": fmt.Sprintf("0x%04X", p),
					"timingMeaning": "strongly_inferred_v6_uint32_frames", "recordRaw": b[r : e+tail]},
			}
			if kind == "audio" {
				clip.AudioRole = "dialogue"
				if group == 4 {
					clip.AudioRole = "music"
				}
			}
			doc.Clips = append(doc.Clips, clip)
			timelineEnd = max(timelineEnd, clip.Frames.TimelineOut)
			r = e + tail
		}
		if group == 2 && count != 0 {
			unsupported = append(unsupported, unsupportedTrackGroup{Index: group, Code: uint32(group),
				ClipCount: count, Name: name, Offset: t, Data: b[t+8 : r]})
			doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNSUPPORTED_TRACK_GROUP", Severity: "warning",
				Message: fmt.Sprintf("VSP 6.01 track %q: %d title record(s) retained as raw data; omitted from XML", name, count)})
		}
		// V6 groups follow one another directly, without V9 transition footers.
		t = r
	}
	if len(transitions) != 0 {
		if err := removeTransitions(&doc, transitions); err != nil {
			return project.Document{}, err
		}
		doc.Raw["removedTransitions"] = transitions
	}
	doc.Raw["mediaPaths"], doc.Raw["timelineEndFrames"] = paths, timelineEnd
	if len(unsupported) != 0 {
		doc.Raw["unsupportedTrackGroups"] = unsupported
	}
	if doc.Project.DurationFrames != timelineEnd {
		warnDurationMismatch(&doc, timelineEnd)
	}
	return doc, nil
}

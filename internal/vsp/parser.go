package vsp

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/cfb"
	"github.com/archeopternix/vsp2xml/internal/project"
)

var (
	versionRE     = regexp.MustCompile(`V[0-9]+\.[0-9]+`)
	timecodeRE    = regexp.MustCompile(`[0-9]{2}:[0-9]{2}:[0-9]{2}[.:][0-9]{2}`)
	projectPathRE = regexp.MustCompile(`(?i)[a-z]:\\[^\x00-\x1f\x7f-\xff]*?\.vsp\b`)
)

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
	rawFPS := binary.LittleEndian.Uint32(contents[0x45:0x49])
	if rawFPS == 0 {
		return project.Document{}, fmt.Errorf("invalid project frame rate in Contents header")
	}
	fps := project.Rational{Numerator: int64(rawFPS), Denominator: 1000}
	records, err := mediaRecords(contents)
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
	paths := []string{}
	mediaIndices := map[string]int{}
	trackIndices := map[int]int{}
	var timelineEnd project.Frame
	for _, record := range records {
		r, e := record.start, record.end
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
				FrameRate:  project.Rational{Numerator: int64(binary.LittleEndian.Uint32(contents[e+0x20C:])), Denominator: 1000},
				Width:      int(binary.LittleEndian.Uint16(contents[e+0x204:])),
				Height:     int(binary.LittleEndian.Uint16(contents[e+0x206:])),
				FrameCount: project.Frame(binary.LittleEndian.Uint32(contents[e+0x200:])),
			}
		} else {
			media.HasAudio = true
			if !media.HasVideo {
				media.OriginalDuration = mediaLen
			}
		}
		// Embedded audio metadata does not create a separate timeline clip.
		if audio := audioInfo(contents, e); audio != nil {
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
			SourceInFrames: sourceIn, SourceOutFrames: sourceIn + duration, DurationFrames: duration,
			TimelineInFrames: timelineIn, TimelineOutFrames: timelineIn + duration,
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
			clip.RawFields["precedingGapRawUInt32LE"] = binary.LittleEndian.Uint32(contents[r+0x166:])
			clip.RawFields["videoDescriptorMeaning"] = "strongly_inferred"
		} else {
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
		timelineEnd = max(timelineEnd, clip.TimelineOutFrames)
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
	return doc, nil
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
	groupCode, groupCount                     uint32
}

func mediaRecords(b []byte) ([]mediaRecord, error) {
	var records []mediaRecord
	t := 0xAE3
	for group := range 61 {
		if t+8 > len(b) {
			return nil, fmt.Errorf("truncated track group at 0x%04X", t)
		}
		code, count := binary.LittleEndian.Uint32(b[t:]), binary.LittleEndian.Uint32(b[t+4:])
		firstRecord := len(records)
		r := t + 8
		for range count {
			if r+0x184 > len(b) {
				return nil, fmt.Errorf("truncated clip record at 0x%04X", r)
			}
			length := int(b[r+0x183])
			e := r + 0x184 + length
			if e > len(b) {
				return nil, fmt.Errorf("truncated source path at 0x%04X", r)
			}
			end := 0
			switch binary.LittleEndian.Uint32(b[r:]) {
			case 1:
				end = e + 0x32E
				if end > len(b) {
					return nil, fmt.Errorf("truncated video record at 0x%04X", r)
				}
				if binary.LittleEndian.Uint32(b[e+0x48:]) != 2 {
					return nil, fmt.Errorf("unsupported video record layout at 0x%04X", r)
				}
			case 2:
				if e+0x42 > len(b) {
					return nil, fmt.Errorf("truncated audio record at 0x%04X", r)
				}
				k := uint64(binary.LittleEndian.Uint32(b[e+0x3E:]))
				recordEnd := uint64(e) + 0x42 + k*0x44 + 0x0D
				if recordEnd > uint64(len(b)) {
					return nil, fmt.Errorf("truncated audio entries at 0x%04X", r)
				}
				end = int(recordEnd)
			default:
				return nil, fmt.Errorf("unsupported clip record type at 0x%04X", r)
			}
			records = append(records, mediaRecord{
				path: string(b[r+0x184 : e]), start: r, end: e, recordEnd: end,
				group: group, groupOffset: t, groupCode: code, groupCount: count,
			})
			r = end
		}
		if r+0x22 > len(b) {
			return nil, fmt.Errorf("truncated track footer at 0x%04X", r)
		}
		n := int(b[r+0x21])
		if r+0x22+n > len(b) {
			return nil, fmt.Errorf("truncated track name at 0x%04X", r)
		}
		name := decodeTrackName(b[r+0x22 : r+0x22+n])
		for i := firstRecord; i < len(records); i++ {
			records[i].trackName = name
		}
		t = r + 0x22 + n
	}
	return records, nil
}

// The observed one-byte Ü is shared by Windows-1252 and ISO-8859-1.
func decodeTrackName(b []byte) string {
	return strings.ReplaceAll(string(b), "\xDC", "Ü")
}

func audioInfo(b []byte, end int) *project.AudioInfo {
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
	if a.Channels < 1 || a.Channels > 8 || a.SampleRate < 8000 || a.SampleRate > 384000 || a.BitsPerSample < 1 || a.BitsPerSample > 64 || a.BitsPerSample%8 != 0 || a.BlockAlign != a.Channels*a.BitsPerSample/8 || a.PCMByteRate != a.SampleRate*a.BlockAlign {
		return nil
	}
	return a
}

func projectName(b []byte, fallback string) string {
	paths := projectPathRE.FindAllString(string(b), -1)
	if len(paths) == 0 {
		return fallback
	}
	return filepath.Base(strings.ReplaceAll(paths[len(paths)-1], "\\", "/"))
}

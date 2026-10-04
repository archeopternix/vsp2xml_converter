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
	timecodeRE    = regexp.MustCompile(`[0-9]{2}:[0-9]{2}:[0-9]{2}:[0-9]{2}`)
	projectPathRE = regexp.MustCompile(`(?i)[a-z]:\\[^\x00-\x1f\x7f-\xff]*?\.vsp\b`)
)

const (
	sourceInOffset = 0x0af3
	mediaLenOffset = 0x0af7
	durationOffset = 0x0afb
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
	version := first(versionRE.FindString(string(contents[:min(256, len(contents))])))
	if version == "" {
		return project.Document{}, fmt.Errorf("VSP version not found")
	}
	if len(contents) <= durationOffset+3 {
		return project.Document{}, fmt.Errorf("Contents stream is too short for VSP V25 timing fields")
	}
	tc := first(timecodeRE.FindString(string(contents[:min(256, len(contents))])))
	rawFPS := binary.LittleEndian.Uint32(contents[0x45:0x49])
	if rawFPS == 0 {
		return project.Document{}, fmt.Errorf("invalid project frame rate in Contents header")
	}
	fps := project.Rational{Numerator: int64(rawFPS), Denominator: 1000}
	records := mediaRecords(contents)
	if len(records) == 0 {
		return project.Document{}, fmt.Errorf("no media source record found")
	}
	var paths []string
	var mediaItems []project.Media
	for _, record := range records {
		path := record.path
		index := -1
		for i := range mediaItems {
			if strings.EqualFold(mediaItems[i].OriginalPath, path) {
				index = i
				break
			}
		}
		if index < 0 {
			index = len(mediaItems)
			paths = append(paths, path)
			mediaItems = append(mediaItems, project.Media{
				ID: fmt.Sprintf("media-%d", index+1), OriginalPath: path,
				OriginalName:      filepath.Base(strings.ReplaceAll(path, "\\", "/")),
				OriginalExtension: strings.ToLower(filepath.Ext(path)),
				HasVideo:          !audioPath(path), HasAudio: audioPath(path),
			})
		}
		if audio := audioInfo(contents, record.end); audio != nil {
			mediaItems[index].Audio = audio
			mediaItems[index].HasAudio = true
		}
	}
	sourceIn := project.Frame(read24(contents, sourceInOffset))
	mediaLen := project.Frame(read24(contents, mediaLenOffset))
	duration := project.Frame(read24(contents, durationOffset))
	if mediaItems[0].HasVideo && duration <= 0 {
		return project.Document{}, fmt.Errorf("no positive video duration found")
	}
	mediaID := "media-1"
	clipID := "clip-1"
	clip := project.Clip{
		ID:                 clipID,
		MediaID:            mediaID,
		Kind:               "video",
		TrackIndex:         1,
		TrackName:          "Video 1",
		SourceInFrames:     sourceIn,
		SourceOutFrames:    sourceIn + duration,
		DurationFrames:     duration,
		TimelineInFrames:   0,
		TimelineOutFrames:  duration,
		Confidence:         "verified",
		ParserRecordOffset: sourceInOffset,
		RawFields: map[string]any{
			"sourceInOffset":         fmt.Sprintf("0x%04X", sourceInOffset),
			"mediaLengthOffset":      fmt.Sprintf("0x%04X", mediaLenOffset),
			"durationOffset":         fmt.Sprintf("0x%04X", durationOffset),
			"sourceInRawUInt24LE":    sourceIn,
			"mediaLengthRawUInt24LE": mediaLen,
			"durationRawUInt24LE":    duration,
		},
	}
	if mediaItems[0].HasVideo {
		mediaItems[0].OriginalDuration = mediaLen
	} else {
		duration = 0
	}
	durationFrames := project.Frame(tcFrames(tc, fps))
	if durationFrames == 0 {
		durationFrames = duration
	}
	doc := project.Document{
		SchemaVersion: "1.0",
		Source:        project.Source{FilePath: path, FileName: filepath.Base(path), SizeBytes: fileSize, VSPVersion: version},
		Project:       project.Project{Name: projectName(contents, filepath.Base(path)), FrameRate: fps, DurationFrames: durationFrames, DurationTimecode: tc, Width: int(binary.LittleEndian.Uint16(contents[0x49:0x4B])), Height: int(binary.LittleEndian.Uint16(contents[0x4B:0x4D]))},
		Media:         mediaItems,
		Tracks:        []project.Track{},
		Clips:         []project.Clip{},
		Raw:           map[string]any{"contentsSizeBytes": len(contents), "mediaPaths": paths},
	}
	if mediaItems[0].HasVideo {
		doc.Tracks = append(doc.Tracks, project.Track{Index: 1, Name: "Video 1", Kind: "video"})
		doc.Clips = append(doc.Clips, clip)
	}
	appendAudio(&doc, contents, records)
	if len(doc.Clips) == 0 {
		doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNKNOWN_TIMELINE", Severity: "warning", Message: "media sources detected, but no supported timeline assignment found"})
	}
	for _, clip := range doc.Clips {
		duration = max(duration, clip.TimelineOutFrames)
	}
	if tcFrames(tc, fps) == 0 {
		doc.Project.DurationFrames = duration
	}
	if len(doc.Clips) > 0 && doc.Project.DurationFrames != duration {
		doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_DURATION_MISMATCH", Severity: "warning", Message: fmt.Sprintf("header duration is %d frames, parsed clip duration is %d frames", doc.Project.DurationFrames, duration)})
	}
	return doc, nil
}

func appendAudio(doc *project.Document, contents []byte, records []mediaRecord) {
	// Observed V25 audio records: type 2, audio tag 0x34, then a
	// length-prefixed media path at +0x184. Timing fields precede the path.
	const pathOffset = 0x184
	trackIndex := len(doc.Tracks) + 1
	for _, record := range records {
		off := record.offset + 1 - pathOffset
		if off < durationOffset+3 || binary.LittleEndian.Uint32(contents[off:]) != 2 || binary.LittleEndian.Uint32(contents[off+0x14:]) != 0x34 {
			continue
		}
		sourceIn := project.Frame(read24(contents, off+8))
		rawEndOrLength := project.Frame(read24(contents, off+12))
		duration := project.Frame(read24(contents, off+16))
		timelineIn := project.Frame(read24(contents, off+4))
		if duration == 0 {
			doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNCERTAIN_AUDIO_TIMING", Severity: "warning", Message: fmt.Sprintf("audio record at 0x%04X has no positive duration; skipped", off)})
			continue
		}
		mediaID := ""
		for i := range doc.Media {
			if strings.EqualFold(doc.Media[i].OriginalPath, record.path) {
				mediaID = doc.Media[i].ID
				doc.Media[i].HasAudio = true
				break
			}
		}
		if len(doc.Tracks) < trackIndex {
			doc.Tracks = append(doc.Tracks, project.Track{Index: trackIndex, Name: "Audio 1", Kind: "audio"})
		}
		clipID := fmt.Sprintf("clip-%d", len(doc.Clips)+1)
		doc.Clips = append(doc.Clips, project.Clip{
			ID: clipID, MediaID: mediaID, Kind: "audio", TrackIndex: trackIndex, TrackName: "Audio 1",
			SourceInFrames: sourceIn, SourceOutFrames: sourceIn + duration, DurationFrames: duration,
			TimelineInFrames: timelineIn, TimelineOutFrames: timelineIn + duration,
			Confidence: "candidate", ParserRecordOffset: int64(off + 8),
			RawFields: map[string]any{
				"sourceInOffset":       fmt.Sprintf("0x%04X", off+8),
				"rawEndOrLengthOffset": fmt.Sprintf("0x%04X", off+12),
				"durationOffset":       fmt.Sprintf("0x%04X", off+16),
				"timelineInOffset":     fmt.Sprintf("0x%04X", off+4),
				"sourceInRawUInt24LE":  sourceIn, "rawEndOrLengthUInt24LE": rawEndOrLength,
				"durationRawUInt24LE": duration, "timelineInRawUInt24LE": timelineIn,
				"endMeaning": "unknown", "trackAssignment": "assumed_audio_1",
			},
		})
		doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_UNCERTAIN_AUDIO_TIMING", Severity: "warning", Message: fmt.Sprintf("%s: audio timing fields are candidates; end/length meaning and Audio 1 track assignment are unconfirmed", clipID)})
	}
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
	if _, err := fmt.Sscanf(tc, "%d:%d:%d:%d", &h, &m, &s, &f); err != nil {
		return 0
	}
	// Timecodes count nominal frames; XML seconds use the exact header rate.
	nominalFPS := (fps.Numerator + fps.Denominator/2) / fps.Denominator
	return int64((h*60+m)*60+s)*nominalFPS + int64(f)
}

// The prefix locates source metadata independently of its absolute position.
type mediaRecord struct {
	path        string
	offset, end int
}

func mediaRecords(b []byte) []mediaRecord {
	var records []mediaRecord
	for pos := 0; pos < len(b); pos++ {
		n := int(b[pos])
		end := pos + 1 + n
		if n < 3 || end > len(b) {
			continue
		}
		path := string(b[pos+1 : end])
		if !windowsPath(path) {
			continue
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".mp4", ".mov", ".avi", ".mxf", ".mkv":
		default:
			if !audioPath(path) {
				continue
			}
		}
		records = append(records, mediaRecord{path: path, offset: pos, end: end})
		pos = end - 1
	}
	return records
}

func windowsPath(path string) bool {
	if len(path) < 3 || !((path[0] >= 'A' && path[0] <= 'Z') || (path[0] >= 'a' && path[0] <= 'z')) || path[1] != ':' || path[2] != '\\' {
		return false
	}
	for i := range len(path) {
		if path[i] < 32 || path[i] >= 127 {
			return false
		}
	}
	return true
}

func audioPath(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3", ".m4a", ".aac", ".wav", ".wma", ".flac", ".ogg", ".opus":
		return true
	}
	return false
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

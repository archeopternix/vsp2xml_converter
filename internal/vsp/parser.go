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
	versionRE  = regexp.MustCompile(`V[0-9]+\.[0-9]+`)
	timecodeRE = regexp.MustCompile(`[0-9]{2}:[0-9]{2}:[0-9]{2}:[0-9]{2}`)
	fpsRE      = regexp.MustCompile(`(?i)([0-9]{1,3})p`)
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
	fps := findFPS(contents)
	warnings := []project.Diagnostic{}
	if fps == 0 {
		fps = 60
		warnings = append(warnings, project.Diagnostic{Code: "W_DEFAULT_FPS", Severity: "warning", Message: "frame rate metadata not found; defaulted to 60 fps"})
	}

	sourceIn := project.Frame(read24(contents, sourceInOffset))
	mediaLen := project.Frame(read24(contents, mediaLenOffset))
	duration := project.Frame(read24(contents, durationOffset))
	if duration <= 0 {
		return project.Document{}, fmt.Errorf("no positive video duration found")
	}
	paths := mediaPaths(contents)
	if len(paths) == 0 {
		return project.Document{}, fmt.Errorf("no media path found")
	}
	mediaPath := paths[0]
	if len(paths) > 1 && strings.HasSuffix(strings.ToLower(paths[0]), ".vsp") {
		mediaPath = paths[1]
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
	media := project.Media{
		ID:                mediaID,
		OriginalPath:      mediaPath,
		OriginalName:      filepath.Base(strings.ReplaceAll(mediaPath, "\\", "/")),
		OriginalExtension: strings.ToLower(filepath.Ext(mediaPath)),
		HasVideo:          true,
		HasAudio:          false,
		OriginalDuration:  mediaLen,
	}
	durationFrames := project.Frame(tcFrames(tc, fps))
	if durationFrames == 0 {
		durationFrames = duration
	}
	doc := project.Document{
		SchemaVersion: "1.0",
		Source:        project.Source{FilePath: path, FileName: filepath.Base(path), SizeBytes: fileSize, VSPVersion: version},
		Project:       project.Project{FrameRate: project.Rational{Numerator: int64(fps), Denominator: 1}, DurationFrames: durationFrames, DurationTimecode: tc},
		Media:         []project.Media{media},
		Tracks:        []project.Track{{Index: 1, Name: "Video 1", Kind: "video"}},
		Clips:         []project.Clip{clip},
		Raw:           map[string]any{"contentsSizeBytes": len(contents), "mediaPaths": paths},
		Warnings:      warnings,
	}
	appendAudio(&doc, contents)
	for _, clip := range doc.Clips {
		duration = max(duration, clip.TimelineOutFrames)
	}
	if tcFrames(tc, fps) == 0 {
		doc.Project.DurationFrames = duration
	}
	if doc.Project.DurationFrames != duration {
		doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_DURATION_MISMATCH", Severity: "warning", Message: fmt.Sprintf("header duration is %d frames, parsed clip duration is %d frames", doc.Project.DurationFrames, duration)})
	}
	return doc, nil
}

func appendAudio(doc *project.Document, contents []byte) {
	// Observed V25 audio records: type 2, audio tag 0x34, then a
	// length-prefixed media path at +0x184. Timing fields precede the path.
	const pathOffset = 0x184
	trackIndex := len(doc.Tracks) + 1
	for off := durationOffset + 3; off+pathOffset < len(contents); off++ {
		if binary.LittleEndian.Uint32(contents[off:]) != 2 || binary.LittleEndian.Uint32(contents[off+0x14:]) != 0x34 {
			continue
		}
		pathStart := off + pathOffset
		pathEnd := pathStart + int(contents[pathStart-1])
		if pathEnd > len(contents) || pathEnd-pathStart < 3 {
			continue
		}
		paths := mediaPaths(contents[pathStart:pathEnd])
		if len(paths) != 1 || paths[0] != string(contents[pathStart:pathEnd]) {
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
			if strings.EqualFold(doc.Media[i].OriginalPath, paths[0]) {
				mediaID = doc.Media[i].ID
				doc.Media[i].HasAudio = true
				break
			}
		}
		if mediaID == "" {
			mediaID = fmt.Sprintf("media-%d", len(doc.Media)+1)
			doc.Media = append(doc.Media, project.Media{
				ID: mediaID, OriginalPath: paths[0], HasAudio: true,
				OriginalName:      filepath.Base(strings.ReplaceAll(paths[0], "\\", "/")),
				OriginalExtension: strings.ToLower(filepath.Ext(paths[0])),
			})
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

func tcFrames(tc string, fps int) int64 {
	if tc == "" {
		return 0
	}
	var h, m, s, f int
	if _, err := fmt.Sscanf(tc, "%d:%d:%d:%d", &h, &m, &s, &f); err != nil {
		return 0
	}
	return int64(((h*60+m)*60+s)*fps + f)
}

func findFPS(b []byte) int {
	texts := []string{string(b), string(asciiUTF16(b))}
	for _, text := range texts {
		m := fpsRE.FindStringSubmatch(text)
		if len(m) == 2 {
			var fps int
			fmt.Sscanf(m[1], "%d", &fps)
			if fps > 0 {
				return fps
			}
		}
	}
	return 0
}

func asciiUTF16(b []byte) []byte {
	out := make([]byte, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		if b[i+1] == 0 && b[i] >= 32 && b[i] < 127 {
			out = append(out, b[i])
		}
	}
	return out
}

func mediaPaths(b []byte) []string {
	var paths []string
	seen := map[string]bool{}
	for i := 0; i+2 < len(b); i++ {
		if !((b[i] >= 'A' && b[i] <= 'Z') || (b[i] >= 'a' && b[i] <= 'z')) || b[i+1] != ':' || b[i+2] != '\\' {
			continue
		}
		start := i
		for i < len(b) && b[i] >= 32 && b[i] < 127 {
			i++
		}
		candidate := string(b[start:i])
		for _, ext := range []string{".mp4", ".mov", ".avi", ".mxf", ".mkv", ".mp3", ".wav"} {
			if n := strings.Index(strings.ToLower(candidate), ext); n >= 0 {
				candidate = candidate[:n+len(ext)]
				if !seen[candidate] {
					paths = append(paths, candidate)
					seen[candidate] = true
				}
				break
			}
		}
	}
	return paths
}

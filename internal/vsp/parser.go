// Package vsp reads version-specific Contents layouts into the generic project
// model. Only counted track records create clips; library paths and empty track
// definitions do not. Binary field evidence is documented in docs/VSP_Documentation.md.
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
	timecodeRE    = regexp.MustCompile(`[0-9]{2}:[0-9]{2}:[0-9]{2}[.:][0-9]{2}`)
	projectPathRE = regexp.MustCompile(`(?i)[a-z]:\\[^\x00-\x1f\x7f-\xff]*?\.vsp\b`)
)

func newDocument(path string, size int64, version string, contents []byte, info project.Project) project.Document {
	info.Name = projectName(contents, filepath.Base(path))
	info.DurationFrames = project.Frame(tcFrames(info.DurationTimecode, info.FrameRate))
	return project.Document{
		SchemaVersion: "1.0",
		Source:        project.Source{FilePath: path, FileName: filepath.Base(path), SizeBytes: size, VSPVersion: version},
		Project:       info,
		Media:         []project.Media{}, Tracks: []project.Track{}, Clips: []project.Clip{},
		Raw: map[string]any{"contentsSizeBytes": len(contents)},
	}
}

func registerMedia(doc *project.Document, indices map[string]int, path string) (index int, added bool) {
	key := strings.ToLower(path)
	if index, found := indices[key]; found {
		return index, false
	}
	index = len(doc.Media)
	indices[key] = index
	doc.Media = append(doc.Media, project.Media{
		ID: fmt.Sprintf("media-%d", index+1), OriginalPath: path,
		OriginalName:      filepath.Base(strings.ReplaceAll(path, "\\", "/")),
		OriginalExtension: strings.ToLower(filepath.Ext(path)),
	})
	return index, true
}

func newFrames(sourceIn, timelineIn, duration project.Frame) project.Frames {
	return project.Frames{
		Duration: duration, SourceIn: sourceIn, SourceOut: sourceIn + duration,
		TimelineIn: timelineIn, TimelineOut: timelineIn + duration,
	}
}

func warnDurationMismatch(doc *project.Document, timelineEnd project.Frame) {
	doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_DURATION_MISMATCH", Severity: "warning",
		Message: fmt.Sprintf("header duration is %d frames, parsed clip duration is %d frames", doc.Project.DurationFrames, timelineEnd)})
}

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
	return parseV25(path, int64(len(data)), contents)
}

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

type unsupportedTrackGroup struct {
	Index     int    `json:"index"`
	Code      uint32 `json:"code"`
	ClipCount uint32 `json:"clipCount"`
	Name      string `json:"name"`
	Offset    int    `json:"offset"`
	// Opaque bytes are base64 encoded by the JSON encoder.
	Data []byte `json:"data"`
}

func windowsSourcePath(path string) bool {
	if len(path) < 4 || strings.IndexByte(path, 0) >= 0 {
		return false
	}
	return ((path[0] >= 'A' && path[0] <= 'Z' || path[0] >= 'a' && path[0] <= 'z') && path[1:3] == ":\\") || strings.HasPrefix(path, `\\`)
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

func decodeLegacyText(b []byte) string {
	// Legacy source paths use Windows-1252, including accented names.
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

func legacyAudioInfo(b []byte) *project.AudioInfo {
	a := &project.AudioInfo{
		Channels:      int(binary.LittleEndian.Uint16(b[0x1E:])),
		SampleRate:    int(binary.LittleEndian.Uint32(b[0x20:])),
		PCMByteRate:   int(binary.LittleEndian.Uint32(b[0x24:])),
		BitsPerSample: int(binary.LittleEndian.Uint16(b[0x2A:])),
	}
	// Legacy compressed-audio descriptors store no decoded PCM block alignment.
	a.BlockAlign = a.Channels * a.BitsPerSample / 8
	if a.Channels < 1 || a.Channels > 8 || a.SampleRate < 8000 || a.SampleRate > 384000 ||
		a.BitsPerSample < 1 || a.BitsPerSample > 64 || a.BitsPerSample%8 != 0 || a.PCMByteRate != a.SampleRate*a.BlockAlign {
		return nil
	}
	return a
}

func readVSPContents(path string) ([]byte, int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, fmt.Errorf("read VSP: %w", err)
	}
	r, err := cfb.Open(data)
	if err != nil {
		return nil, 0, fmt.Errorf("open VSP container: %w", err)
	}
	b, err := r.Stream("Contents")
	if err != nil {
		return nil, 0, fmt.Errorf("read VSP Contents: %w", err)
	}
	return b, int64(len(data)), nil
}

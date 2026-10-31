package vsp

import (
	"bytes"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/archeopternix/vsp2xml/internal/project"
)

// Small fixtures pin documented edit constellations; the larger projects also
// pin observed regression values, which do not certify playback correctness.
func TestProjectFixtures(t *testing.T) {
	cases := []struct {
		name, file, version string
		fps                 int64
		media, clips        int
		duration, end       project.Frame
	}{
		{"V6/Italien2003", "Italien2003", "6.01", 25000, 43, 47, 6547, 6544},
		{"V6/Canada2004Images", "Canada2004", "6.01", 25000, 31, 60, 6782, 6782},
		{"V9/Marco2006BadKleinkirchheim", "Marco_2006_BadKleinkirchheim", "9.00", 25000, 75, 78, 9975, 9975},
		{"V25/2022OsternIngolstadt", "2022 Ostern Ingolstadt", "25.00", 59999, 10, 18, 4810, 2410},
		{"V25/2014Halloween", "2014 Halloween", "25.00", 29715, 7, 8, 1629, 1629},
		{"V25/Empty", "Test0101", "25.00", 29970, 0, 0, 0, 0},
		{"V25/LibraryWithoutTimeline", "Test0102", "25.00", 29970, 0, 0, 0, 0},
		{"V25/Untrimmed", "Test0103", "25.00", 29970, 1, 1, 352, 352},
		{"V25/LeadingGap", "Test0201", "25.00", 29970, 1, 1, 671, 671},
		{"V25/TrimBaseline", "Test0301", "25.00", 29970, 1, 1, 352, 352},
		{"V25/TrimStart", "Test0302", "25.00", 29970, 1, 1, 274, 274},
		{"V25/TrimEnd", "Test0303", "25.00", 29970, 1, 1, 260, 260},
		{"V25/TrimBoth", "Test0304", "25.00", 29970, 1, 1, 192, 192},
		{"V25/Consecutive", "Test0401", "25.00", 29970, 1, 2, 704, 704},
		{"V25/GapBetweenClips", "Test0402", "25.00", 29970, 1, 2, 800, 800},
		{"V25/ThreeCuts", "Test0403", "25.00", 29970, 1, 3, 231, 231},
		{"V25/TwoSources", "Test0501", "25.00", 29970, 2, 2, 457, 457},
		{"V25/ReorderedSources", "Test0502", "25.00", 29970, 2, 2, 457, 457},
		{"V25/TwoOverlays", "Test0802", "25.00", 29970, 1, 3, 225, 225},
		{"V25/DetachedAudio", "Test0901", "25.00", 29970, 1, 2, 105, 105},
		{"V25/MovedDetachedAudio", "Test0902", "25.00", 29970, 1, 2, 153, 153},
		{"V25/DetachedAudioAndMusic", "Test0903", "25.00", 29970, 2, 3, 153, 153},
		{"V25/BeforeMiddleDeletion", "Test1001", "25.00", 29970, 3, 3, 332, 332},
		{"V25/AfterMiddleDeletion", "Test1002", "25.00", 29970, 2, 2, 233, 233},
		{"V25/LongAudio", "Audio0601", "25.00", 29970, 1, 1, 11255, 11243},
		{"V25/MovedAudio", "Audio0602", "25.00", 29970, 1, 1, 11315, 11303},
		{"V25/TrimmedAudio", "Audio0603", "25.00", 29970, 1, 1, 10803, 10791},
		{"V25/TrimmedAudioCopy", "Audio0604", "25.00", 29970, 1, 1, 10803, 10791},
		{"V25/ShortAudio", "Audio0605", "25.00", 29970, 1, 1, 492, 492},
		{"V25/MultipleAudioTracks", "Audio0701", "25.00", 29970, 1, 3, 506, 506},
		{"V25/MultipleAudioTracksCopy", "Audio0801", "25.00", 29970, 1, 3, 506, 506},
		{"V25/M4A", "AudioM4A", "25.00", 29970, 1, 1, 150, 150},
		{"V25/MP3", "AudioMP3", "25.00", 29970, 1, 1, 151, 151},
		{"V25/59940FPS", "Test1", "25.00", 59940, 1, 1, 1111, 1111},
		{"V25/59940Trimmed", "Test2", "25.00", 59940, 1, 1, 473, 473},
		{"V25/59940Short", "Test3", "25.00", 59940, 1, 1, 300, 300},
		{"V25/VideoAndAudioSameSource", "Test4", "25.00", 59940, 1, 2, 300, 300},
		{"V25/29970FPS", "Test30p2", "25.00", 29970, 1, 1, 90, 90},
		{"V25/60104FPS", "Test60p", "25.00", 60104, 1, 1, 389, 209},
	}
	covered := map[string]bool{}
	for _, tc := range cases {
		covered[tc.file+".VSP"] = true
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join("testdata", tc.file+".VSP")
			version, err := GetVSPVersion(path)
			if err != nil || version != tc.version {
				t.Fatalf("version = %q, %v; want %q", version, err, tc.version)
			}
			doc, err := ParseVersionedFile(path)
			if err != nil {
				t.Fatal(err)
			}
			clips := storedClips(doc)
			if len(doc.Media) != tc.media || len(clips) != tc.clips {
				t.Fatalf("media/clips = %d/%d, want %d/%d", len(doc.Media), len(clips), tc.media, tc.clips)
			}
			if doc.Project.FrameRate != (project.Rational{Numerator: tc.fps, Denominator: 1000}) || doc.Project.DurationFrames != tc.duration || doc.Raw["timelineEndFrames"] != tc.end {
				t.Errorf("project/end = %+v / %v", doc.Project, doc.Raw["timelineEndFrames"])
			}
			if doc.Source.FilePath != path || doc.Source.FileName != tc.file+".VSP" || doc.Source.SizeBytes <= 0 {
				t.Errorf("source = %+v", doc.Source)
			}
			mismatches := warningCounts(doc)["W_DURATION_MISMATCH"]
			if (tc.duration != tc.end) != (mismatches == 1) {
				t.Errorf("duration mismatch warning count = %d", mismatches)
			}
			checkReferences(t, doc)
			checkFixtureDetails(t, tc.file, doc, clips)
		})
	}
	files, err := filepath.Glob("testdata/*.VSP")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if !covered[filepath.Base(file)] {
			t.Errorf("fixture has no named case: %s", file)
		}
	}
}

func checkFixtureDetails(t *testing.T, file string, doc project.Document, clips []project.Clip) {
	t.Helper()
	// Expected frame values are constants, independent of the parser under test.
	frames := map[string][]project.Frames{
		"Test0103": {{Duration: 352, SourceIn: 0, SourceOut: 352, TimelineIn: 0, TimelineOut: 352}},
		"Test0201": {{Duration: 352, SourceIn: 0, SourceOut: 352, TimelineIn: 319, TimelineOut: 671}},
		"Test0301": {{Duration: 352, SourceIn: 0, SourceOut: 352, TimelineIn: 0, TimelineOut: 352}},
		"Test0302": {{Duration: 274, SourceIn: 78, SourceOut: 352, TimelineIn: 0, TimelineOut: 274}},
		"Test0303": {{Duration: 260, SourceIn: 0, SourceOut: 260, TimelineIn: 0, TimelineOut: 260}},
		"Test0304": {{Duration: 192, SourceIn: 68, SourceOut: 260, TimelineIn: 0, TimelineOut: 192}},
		"Test0401": {{Duration: 352, SourceIn: 0, SourceOut: 352, TimelineIn: 0, TimelineOut: 352}, {Duration: 352, SourceIn: 0, SourceOut: 352, TimelineIn: 352, TimelineOut: 704}},
		"Test0402": {{Duration: 352, SourceIn: 0, SourceOut: 352, TimelineIn: 0, TimelineOut: 352}, {Duration: 352, SourceIn: 0, SourceOut: 352, TimelineIn: 448, TimelineOut: 800}},
		"Test1001": {{Duration: 105, SourceIn: 0, SourceOut: 105, TimelineIn: 0, TimelineOut: 105}, {Duration: 99, SourceIn: 0, SourceOut: 99, TimelineIn: 105, TimelineOut: 204}, {Duration: 128, SourceIn: 0, SourceOut: 128, TimelineIn: 204, TimelineOut: 332}},
		"Test1002": {{Duration: 105, SourceIn: 0, SourceOut: 105, TimelineIn: 0, TimelineOut: 105}, {Duration: 128, SourceIn: 0, SourceOut: 128, TimelineIn: 105, TimelineOut: 233}},
	}
	if want, ok := frames[file]; ok && !reflect.DeepEqual(clipFrames(clips), want) {
		t.Errorf("frames = %+v, want %+v", clipFrames(clips), want)
	}
	if strings.HasPrefix(file, "Test090") {
		if clips[0].AudioEnabled == nil || *clips[0].AudioEnabled || clips[0].MediaID != clips[1].MediaID {
			t.Error("detached audio association/state lost")
		}
		start := project.Frame(0)
		if file != "Test0901" {
			start = 48
		}
		if clips[1].Frames.TimelineIn != start || clips[0].Frames.TimelineIn != 0 || clips[0].Frames.SourceIn != clips[1].Frames.SourceIn || clips[0].Frames.SourceOut != clips[1].Frames.SourceOut {
			t.Error("detached audio source range or position changed")
		}
		if len(doc.Clips) != len(clips) {
			t.Error("detached audio generated duplicate camera audio")
		}
	}
	var first, last project.Frames
	var paths, tracks []string
	var width, height, unsupported int
	warnings := map[string]int{}
	switch file {
	case "Canada2004":
		first, last = project.Frames{Duration: 95, SourceIn: 0, SourceOut: 95, TimelineIn: 0, TimelineOut: 95}, project.Frames{Duration: 858, SourceIn: 0, SourceOut: 858, TimelineIn: 5357, TimelineOut: 6215}
		paths = []string{`d:\video\camcorder\heliskiing2004\uvs040414-001-9.AVI`}
		tracks = []string{"Video", "Voice", "Music"}
		width, height, unsupported = 720, 576, 1
		warnings = map[string]int{"W_UNSUPPORTED_TRACK_GROUP": 1, "W_REMOVED_TRANSITION": 1}
		checkCanadaImages(t, doc, clips)
	case "Italien2003":
		first, last = project.Frames{Duration: 164, SourceIn: 0, SourceOut: 164, TimelineIn: 0, TimelineOut: 164}, project.Frames{Duration: 2454, SourceIn: 0, SourceOut: 2454, TimelineIn: 3960, TimelineOut: 6414}
		paths = []string{`c:\video\camcorder\italien2003\uvs030722-001-61.AVI`}
		tracks = []string{"Video", "Voice"}
		width, height, unsupported = 720, 576, 1
		warnings = map[string]int{"W_UNSUPPORTED_TRACK_GROUP": 1, "W_DURATION_MISMATCH": 1}
	case "Marco_2006_BadKleinkirchheim":
		first, last = project.Frames{Duration: 86, SourceIn: 91, SourceOut: 177, TimelineIn: 0, TimelineOut: 86}, project.Frames{Duration: 2123, SourceIn: 69, SourceOut: 2192, TimelineIn: 7186, TimelineOut: 9309}
		tracks = []string{"Video", "Voice", "Music"}
		width, height, unsupported = 720, 576, 2
		warnings = map[string]int{"W_UNEXPORTED_EFFECT": 4, "W_UNSUPPORTED_TRACK_GROUP": 2}
	case "2022 Ostern Ingolstadt":
		first, last = project.Frames{Duration: 157, SourceIn: 0, SourceOut: 157, TimelineIn: 0, TimelineOut: 157}, project.Frames{Duration: 357, SourceIn: 296, SourceOut: 653, TimelineIn: 2050, TimelineOut: 2407}
		paths = []string{`D:\VideoEdit\_DONE\2022 Ostern Ingolstadt\VID_20220417_092824.mp4`}
		tracks = []string{"Video", "Musik1"}
		width, height, unsupported = 1920, 1080, 1
		warnings = map[string]int{"W_UNSUPPORTED_TRACK_GROUP": 1, "W_UNEXPORTED_EFFECT": 1, "W_DURATION_MISMATCH": 1}
	case "2014 Halloween":
		first, last = project.Frames{Duration: 279, SourceIn: 0, SourceOut: 279, TimelineIn: 0, TimelineOut: 279}, project.Frames{Duration: 583, SourceIn: 298, SourceOut: 881, TimelineIn: 0, TimelineOut: 583}
		tracks = []string{"Video", "Sprache", "Musik1"}
		width, height, unsupported = 3840, 2160, 1
		warnings = map[string]int{"W_UNSUPPORTED_TRACK_GROUP": 1, "W_UNEXPORTED_KEYFRAMES": 2, "W_REMOVED_TRANSITION": 1}
	default:
		if doc.Project.DurationFrames != doc.Raw["timelineEndFrames"] {
			warnings["W_DURATION_MISMATCH"] = 1
		}
		if !reflect.DeepEqual(warningCounts(doc), warnings) {
			t.Errorf("warnings = %v, want %v", warningCounts(doc), warnings)
		}
		return
	}
	if clips[0].Frames != first || clips[len(clips)-1].Frames != last {
		t.Errorf("first/last frames = %+v / %+v", clips[0].Frames, clips[len(clips)-1].Frames)
	}
	if doc.Project.Name != file+".VSP" || doc.Project.Width != width || doc.Project.Height != height {
		t.Errorf("project metadata = %+v", doc.Project)
	}
	if !reflect.DeepEqual(warningCounts(doc), warnings) {
		t.Errorf("warnings = %v, want %v", warningCounts(doc), warnings)
	}
	var names []string
	for _, clip := range clips {
		if len(names) == 0 || names[len(names)-1] != clip.TrackName {
			names = append(names, clip.TrackName)
		}
	}
	if !reflect.DeepEqual(names, tracks) {
		t.Errorf("stored tracks = %v, want %v", names, tracks)
	}
	for i, path := range paths {
		if doc.Media[i].OriginalPath != path {
			t.Errorf("media path = %q, want %q", doc.Media[i].OriginalPath, path)
		}
	}
	groups, ok := doc.Raw["unsupportedTrackGroups"].([]unsupportedTrackGroup)
	if !ok || len(groups) != unsupported {
		t.Fatalf("unsupported groups = %v", doc.Raw["unsupportedTrackGroups"])
	}
	b, _, err := readVSPContents(filepath.Join("testdata", file+".VSP"))
	if err != nil {
		t.Fatal(err)
	}
	for _, group := range groups {
		if group.ClipCount == 0 || group.Name == "" || len(group.Data) == 0 || !bytes.Contains(b, group.Data) {
			t.Errorf("invalid opaque group: %s/%d", group.Name, group.ClipCount)
		}
	}
	for _, clip := range clips {
		if raw, ok := clip.RawFields["effectPrefixRaw"].([]byte); ok && (len(raw) == 0 || !bytes.Contains(b, raw)) {
			t.Errorf("%s effect payload was not preserved", clip.ID)
		}
	}
	if file == "2014 Halloween" {
		removed, ok := doc.Raw["removedTransitions"].([]removedTransition)
		if !ok || len(removed) != 1 || removed[0].Duration != 30 || len(removed[0].Data) == 0 {
			t.Fatalf("removed transition = %v", doc.Raw["removedTransitions"])
		}
		for _, index := range []int{2, 3} {
			original, ok := clips[index].RawFields["originalFramesBeforeTransitionRemoval"].(project.Frames)
			if !ok || original.Duration-clips[index].Frames.Duration != 15 {
				t.Errorf("clip %d transition trimming changed", index+1)
			}
		}
		if clips[2].Frames.TimelineOut != clips[3].Frames.TimelineIn {
			t.Error("transition removal left overlap/gap")
		}
	}
}

func checkCanadaImages(t *testing.T, doc project.Document, clips []project.Clip) {
	t.Helper()
	images := []struct {
		index, offset int
		path          string
		frames        project.Frames
	}{
		{1, 0x0637, `D:\Video\CamCorder\HeliSkiing2004\uvs040415-001.BMP`, project.Frames{Duration: 28, SourceIn: 0, SourceOut: 28, TimelineIn: 95, TimelineOut: 123}},
		{24, 0x1B47, `D:\Video\CamCorder\HeliSkiing2004\uvs040415-002.BMP`, project.Frames{Duration: 28, SourceIn: 0, SourceOut: 28, TimelineIn: 2236, TimelineOut: 2264}},
		{51, 0x351A, `D:\Video\CamCorder\HeliSkiing2004\uvs040415-003.BMP`, project.Frames{Duration: 15, SourceIn: 0, SourceOut: 15, TimelineIn: 6530, TimelineOut: 6545}},
		{53, 0x36EF, `D:\Video\CamCorder\HeliSkiing2004\uvs040415-004.BMP`, project.Frames{Duration: 11, SourceIn: 0, SourceOut: 11, TimelineIn: 6570, TimelineOut: 6581}},
	}
	media := map[string]project.Media{}
	imageCount := 0
	for _, m := range doc.Media {
		media[m.ID] = m
		if m.OriginalExtension == ".bmp" {
			imageCount++
		}
	}
	if imageCount != len(images) {
		t.Fatalf("BMP media count = %d, want %d", imageCount, len(images))
	}
	doc.SeparateCameraAudio()
	derived := map[string]bool{}
	for _, clip := range doc.Clips {
		if clip.DerivedFromClipID != "" {
			derived[clip.DerivedFromClipID] = true
		}
	}
	for _, want := range images {
		clip := clips[want.index]
		m := media[clip.MediaID]
		if m.OriginalPath != want.path || !m.HasVideo || m.HasAudio {
			t.Errorf("%s image media = %+v", clip.ID, m)
		}
		if clip.Kind != "video" || clip.TrackName != "Video" || clip.ParserRecordOffset != int64(want.offset) || clip.Frames != want.frames {
			t.Errorf("%s image offset/frames = 0x%04X/%+v, want 0x%04X/%+v", clip.ID, clip.ParserRecordOffset, clip.Frames, want.offset, want.frames)
		}
		if clips[want.index+1].Frames.TimelineIn != want.frames.TimelineOut {
			t.Errorf("%s image descriptor shifted the following video", clip.ID)
		}
		if derived[clip.ID] {
			t.Errorf("%s image generated camera audio", clip.ID)
		}
	}
	if !derived[clips[0].ID] {
		t.Error("camera video did not generate audio")
	}
	checkReferences(t, doc)
	removed, ok := doc.Raw["removedTransitions"].([]removedTransition)
	if !ok || len(removed) != 1 || removed[0].Offset != 0x2E7E || removed[0].Duration != 25 || !bytes.Contains(removed[0].Data, []byte("BOARD.VFX\x00")) {
		t.Fatalf("removed transition = %v", doc.Raw["removedTransitions"])
	}
	for i, trim := range []project.Frame{12, 13} {
		clip := clips[44+i]
		original, ok := clip.RawFields["originalFramesBeforeTransitionRemoval"].(project.Frames)
		if !ok || original.Duration-clip.Frames.Duration != trim {
			t.Errorf("%s transition trim changed", clip.ID)
		}
	}
	if clips[44].Frames.TimelineOut != 5583 || clips[45].Frames.TimelineIn != 5583 {
		t.Error("transition cut moved from frame 5583")
	}
}

func TestV9RejectsAmbiguousOpaqueBoundary(t *testing.T) {
	// Two individually plausible Title boundaries must never be guessed between.
	b := make([]byte, 80)
	for _, offset := range []int{12, 40} {
		put32(b, offset, 2)
		put32(b, offset+12, 3)
	}
	_, err := v9NextGroup(b, 0, 2)
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("error = %v", err)
	}
}

func TestV25RejectsAmbiguousTitleFooter(t *testing.T) {
	b := make([]byte, 120)
	for _, offset := range []int{0, 60} {
		put32(b, offset+8, 0x201)
		b[offset+0x21] = 1
		b[offset+0x22] = 'T'
		put32(b, offset+0x23, 8)
	}
	_, _, err := titleGroupFooter(b, 0, 8)
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("error = %v", err)
	}
}

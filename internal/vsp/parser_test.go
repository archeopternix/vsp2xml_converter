package vsp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/archeopternix/vsp2xml/internal/project"
)

func storedClips(doc project.Document) []project.Clip {
	var clips []project.Clip
	for _, clip := range doc.Clips {
		if clip.DerivedFromClipID == "" {
			clips = append(clips, clip)
		}
	}
	return clips
}

func warningCounts(doc project.Document) map[string]int {
	counts := map[string]int{}
	for _, warning := range doc.Warnings {
		counts[warning.Code]++
	}
	return counts
}

func checkReferences(t *testing.T, doc project.Document) {
	t.Helper()
	media := map[string]bool{}
	for _, m := range doc.Media {
		if m.ID == "" || media[m.ID] {
			t.Errorf("empty/duplicate media ID %q", m.ID)
		}
		media[m.ID] = true
	}
	tracks := map[int]project.Track{}
	for _, track := range doc.Tracks {
		if _, exists := tracks[track.Index]; exists || track.Index <= 0 {
			t.Errorf("invalid/duplicate track %d", track.Index)
		}
		tracks[track.Index] = track
	}
	ids := map[string]project.Clip{}
	for _, clip := range doc.Clips {
		if _, exists := ids[clip.ID]; exists || clip.ID == "" {
			t.Errorf("invalid/duplicate clip ID %q", clip.ID)
		}
		ids[clip.ID] = clip
		if !media[clip.MediaID] {
			t.Errorf("%s: missing media %s", clip.ID, clip.MediaID)
		}
		track, exists := tracks[clip.TrackIndex]
		if !exists || track.Name != clip.TrackName || track.Kind != clip.Kind {
			t.Errorf("%s: inconsistent track reference", clip.ID)
		}
		f := clip.Frames
		if f.Duration <= 0 || f.SourceOut != f.SourceIn+f.Duration || f.TimelineOut != f.TimelineIn+f.Duration {
			t.Errorf("%s: invalid frames %+v", clip.ID, f)
		}
	}
	for _, clip := range doc.Clips {
		if clip.DerivedFromClipID == "" {
			continue
		}
		video, exists := ids[clip.DerivedFromClipID]
		if !exists || video.Kind != "video" || clip.Kind != "audio" || video.MediaID != clip.MediaID || video.Frames != clip.Frames {
			t.Errorf("%s: invalid derived audio reference", clip.ID)
		}
	}
}

func TestParserScenarios(t *testing.T) {
	for _, version := range []string{"6.01", "9.00", "25.00"} {
		t.Run("V"+version, func(t *testing.T) {
			video := scenarioClip{path: `C:\media\camera.avi`, length: 1000, duration: 100}
			audioGroup := 3
			if version == "25.00" {
				audioGroup = 52
			}
			cases := []struct {
				name   string
				tracks []scenarioTrack
				end    project.Frame
				media  int
			}{
				{"Empty", nil, 0, 0},
				{"SingleVideo", []scenarioTrack{{0, "Video", []scenarioClip{video}}}, 100, 1},
				{"RepeatedMediaAndGap", []scenarioTrack{{0, "Video", []scenarioClip{video, {path: `c:\MEDIA\CAMERA.avi`, timeline: 150, source: 25, length: 1000, duration: 50}}}}, 200, 1},
				{"ConsecutiveCutsAndTrim", []scenarioTrack{{0, "Video", []scenarioClip{{path: video.path, source: 20, length: 1000, duration: 40}, {path: `C:\media\second.avi`, timeline: 40, source: 10, length: 500, duration: 60}}}}, 100, 2},
				{"VideoAndSoundtrack", []scenarioTrack{{0, "Video", []scenarioClip{video}}, {audioGroup, "Voice", []scenarioClip{{path: `C:\media\sound.wav`, timeline: 10, source: 5, length: 500, duration: 120}}}}, 130, 2},
				{"AudioOnly", []scenarioTrack{{audioGroup, "Voice", []scenarioClip{{path: `C:\media\sound.wav`, length: 500, duration: 100}}}}, 100, 1},
				{"MusicTrack", []scenarioTrack{{audioGroup + 1, "Music", []scenarioClip{{path: `C:\media\music.wav`, length: 500, duration: 100}}}}, 100, 1},
			}
			if version != "9.00" {
				cases = append(cases, struct {
					name   string
					tracks []scenarioTrack
					end    project.Frame
					media  int
				}{"Overlay", []scenarioTrack{{0, "Video", []scenarioClip{video}}, {1, "Overlay", []scenarioClip{{path: `C:\media\overlay.avi`, timeline: 25, length: 100, duration: 50}}}}, 100, 2})
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					s := baseScenario(version)
					s.tracks = tc.tracks
					if tc.end == 0 {
						s.timecode = "00:00:00:00"
					}
					doc, err := parseScenario(t, s, s.contents(t))
					if err != nil {
						t.Fatal(err)
					}
					if doc.SchemaVersion != "1.0" || strings.TrimPrefix(doc.Source.VSPVersion, "V") != version || doc.Project.FrameRate != (project.Rational{Numerator: 25000, Denominator: 1000}) || doc.Project.Width != 720 || doc.Project.Height != 576 {
						t.Fatalf("unexpected metadata: %+v / %+v", doc.Source, doc.Project)
					}
					if len(doc.Media) != tc.media || doc.Raw["timelineEndFrames"] != tc.end {
						t.Fatalf("media/end = %d/%v, want %d/%d", len(doc.Media), doc.Raw["timelineEndFrames"], tc.media, tc.end)
					}
					wantTracks := len(tc.tracks)
					if version == "25.00" {
						for _, track := range tc.tracks {
							if track.group < audioGroup && len(track.clips) > 0 {
								wantTracks++
							}
						}
					}
					if len(doc.Tracks) != wantTracks {
						t.Errorf("tracks = %d, want %d", len(doc.Tracks), wantTracks)
					}
					clips := storedClips(doc)
					index := 0
					for _, track := range tc.tracks {
						for _, c := range track.clips {
							if index >= len(clips) {
								t.Fatal("missing stored clip")
							}
							clip := clips[index]
							index++
							want := project.Frames{Duration: project.Frame(c.duration), SourceIn: project.Frame(c.source), SourceOut: project.Frame(c.source + c.duration), TimelineIn: project.Frame(c.timeline), TimelineOut: project.Frame(c.timeline + c.duration)}
							if clip.Frames != want || clip.Confidence != "verified" {
								t.Errorf("%s = %+v (%s), want %+v", clip.ID, clip.Frames, clip.Confidence, want)
							}
							wantName := track.name
							if version != "25.00" {
								wantName = []string{"Video", "Overlay", "Title", "Voice", "Music"}[track.group]
							}
							if clip.TrackName != wantName {
								t.Errorf("track = %q, want %q", clip.TrackName, wantName)
							}
							wantKind, wantRole := "video", ""
							if track.group >= audioGroup {
								wantKind, wantRole = "audio", "dialogue"
							}
							if track.group > audioGroup {
								wantRole = "music"
							}
							if clip.Kind != wantKind || clip.AudioRole != wantRole {
								t.Errorf("kind/role = %s/%s, want %s/%s", clip.Kind, clip.AudioRole, wantKind, wantRole)
							}
							m := doc.Media[0]
							for _, candidate := range doc.Media {
								if candidate.ID == clip.MediaID {
									m = candidate
								}
							}
							if !strings.EqualFold(m.OriginalPath, c.path) || m.OriginalDuration != project.Frame(c.length) {
								t.Errorf("incorrect media association: %+v", m)
							}
							if clip.Kind == "audio" && (m.Audio == nil || *m.Audio != (project.AudioInfo{Channels: 2, SampleRate: 44100, BitsPerSample: 16, BlockAlign: 4, PCMByteRate: 176400})) {
								t.Errorf("incorrect audio metadata: %+v", m.Audio)
							}
						}
					}
					if index != len(clips) {
						t.Errorf("extra stored clips: %d", len(clips)-index)
					}
					if tc.end == 0 && (doc.Media == nil || doc.Tracks == nil || doc.Clips == nil) {
						t.Error("empty collections must be non-nil")
					}
					wantWarnings := map[string]int{}
					if tc.end != 0 && tc.end != 100 {
						wantWarnings["W_DURATION_MISMATCH"] = 1
					}
					if !reflect.DeepEqual(warningCounts(doc), wantWarnings) {
						t.Errorf("warnings = %v, want %v", warningCounts(doc), wantWarnings)
					}
					checkReferences(t, doc)
				})
			}
		})
	}
}

func TestParserVersionSpecificRecords(t *testing.T) {
	for _, version := range []string{"6.01", "9.00", "25.00"} {
		t.Run("V"+version, func(t *testing.T) {
			s := baseScenario(version)
			path := "C:\\media\\caf\xe9.avi"
			if version == "25.00" {
				path = `C:\media\camera.avi`
			}
			c := scenarioClip{path: path, length: 1000, source: 20, duration: 100}
			if version != "6.01" {
				c.effect = true
				c.entries = 3
			}
			s.tracks = []scenarioTrack{{0, "Video", []scenarioClip{c}}}
			doc, err := parseScenario(t, s, s.contents(t))
			if err != nil {
				t.Fatal(err)
			}
			clip := storedClips(doc)[0]
			if clip.Frames.SourceIn != 20 || clip.Frames.Duration != 100 {
				t.Fatalf("timing changed: %+v", clip.Frames)
			}
			if version != "25.00" {
				if doc.Media[0].OriginalPath != "C:\\media\\café.avi" {
					t.Errorf("legacy path = %q", doc.Media[0].OriginalPath)
				}
				if !doc.Media[0].HasAudio || doc.Media[0].Video != nil {
					t.Error("legacy video must retain assumed audio without invented video metadata")
				}
			}
			if c.effect {
				if warningCounts(doc)["W_UNEXPORTED_EFFECT"] != 1 {
					t.Error("missing effect warning")
				}
				if raw, ok := clip.RawFields["effectPrefixRaw"].([]byte); !ok || len(raw) == 0 {
					t.Error("missing effect bytes")
				}
				if clip.RawFields["keyframeEntryCount"] != uint32(3) {
					t.Errorf("keyframe count = %v", clip.RawFields["keyframeEntryCount"])
				}
			}
			if version == "25.00" {
				m := doc.Media[0]
				if m.Video == nil || m.Video.FrameRate.Numerator != 30000 || m.Video.Width != 640 || m.Video.Height != 480 || m.Video.FrameCount != 1000 {
					t.Errorf("source video metadata: %+v", m.Video)
				}
				if doc.Project.FrameRate.Numerator != 25000 || warningCounts(doc)["W_UNEXPORTED_KEYFRAMES"] != 1 {
					t.Error("source rate replaced project rate or keyframe warning missing")
				}
			}
		})
	}
}

func TestParserRejectsDamagedRecords(t *testing.T) {
	for _, version := range []string{"6.01", "9.00", "25.00"} {
		t.Run("V"+version, func(t *testing.T) {
			s := baseScenario(version)
			s.tracks = []scenarioTrack{{0, "Video", []scenarioClip{{path: `C:\media\camera.avi`, length: 1000, duration: 100}}}}
			original := s.contents(t)
			group, pathOffset := 0x545, 0x94
			if version == "9.00" {
				group, pathOffset = 0x5AB, 0x115
			}
			if version == "25.00" {
				group, pathOffset = 0xAE3, 0x183
			}
			r := group + 8
			cases := []struct {
				name    string
				change  func([]byte) []byte
				message string
			}{
				{"ShortHeader", func(b []byte) []byte { return b[:4] }, "header"},
				{"ZeroFPS", func(b []byte) []byte {
					offset := 0x3F
					if version == "25.00" {
						offset = 0x45
					}
					put32(b, offset, 0)
					return b
				}, "frame rate"},
				{"WrongGroupCode", func(b []byte) []byte { put32(b, group, 99); return b }, "track group"},
				{"ExcessiveCount", func(b []byte) []byte { put32(b, group+4, 0xFFFFFFFF); return b }, "record"},
				{"UnknownRecordType", func(b []byte) []byte { put32(b, r, 99); return b }, "record"},
				{"TruncatedPath", func(b []byte) []byte { return b[:r+pathOffset+2] }, "truncated"},
				{"RelativePath", func(b []byte) []byte { b[r+pathOffset+2] = '?'; return b }, "source path"},
				{"TruncatedDescriptor", func(b []byte) []byte { return b[:r+pathOffset+1+len(`C:\media\camera.avi`)+2] }, "truncated"},
			}
			if version == "25.00" {
				cases[0].message = "too short"
			}
			if version == "6.01" {
				cases[5].message = "unsupported"
			}
			if version == "9.00" {
				cases = append(cases, struct {
					name    string
					change  func([]byte) []byte
					message string
				}{"UnknownEffect", func(b []byte) []byte {
					put32(b, r+0x78, 7)
					return b
				}, "unsupported"})
			}
			if version != "25.00" {
				cases = append(cases, struct {
					name    string
					change  func([]byte) []byte
					message string
				}{"SourceRangeOverflow", func(b []byte) []byte { put32(b, r+8, 999); return b }, "source range"})
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					_, err := parseScenario(t, s, tc.change(bytes.Clone(original)))
					if err == nil || !strings.Contains(err.Error(), tc.message) {
						t.Fatalf("error = %v, want containing %q", err, tc.message)
					}
				})
			}
		})
	}
}

func TestVersionedFileDispatch(t *testing.T) {
	for _, version := range []string{"6.01", "9.00", "25.00"} {
		t.Run("V"+version, func(t *testing.T) {
			s := baseScenario(version)
			s.tracks = []scenarioTrack{{0, "Video", []scenarioClip{{path: `C:\media\camera.avi`, length: 1000, duration: 100}}}}
			b := s.contents(t)
			path := writeScenarioFile(t, b)
			got, err := GetVSPVersion(path)
			if err != nil || got != version {
				t.Fatalf("version = %q, %v", got, err)
			}
			doc, err := ParseVersionedFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimPrefix(doc.Source.VSPVersion, "V") != version || len(storedClips(doc)) != 1 || doc.Source.FilePath != path {
				t.Fatalf("wrong dispatch result: %+v", doc.Source)
			}
			if version == "25.00" {
				direct, err := ParseFile(path)
				if err != nil || !reflect.DeepEqual(doc, direct) {
					t.Fatalf("ParseFile differs from dispatch: %v", err)
				}
			}
			// Valid header, invalid first group: dispatch must return this parser's error.
			group := 0x545
			if version == "9.00" {
				group = 0x5AB
			}
			if version == "25.00" {
				group = 0xAE3
			}
			put32(b, group, 99)
			_, wantErr := parseScenario(t, s, b)
			_, err = ParseVersionedFile(writeScenarioFile(t, b))
			if wantErr == nil || err == nil || err.Error() != wantErr.Error() {
				t.Fatalf("dispatch error = %v, direct = %v", err, wantErr)
			}
		})
	}
	t.Run("UnsupportedVersion", func(t *testing.T) {
		b := baseScenario("9.00").contents(t)
		copy(b[1:], "8.00")
		_, err := ParseVersionedFile(writeScenarioFile(t, b))
		if err == nil || !strings.Contains(err.Error(), `unsupported VSP version "8.00"`) {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("InvalidVersion", func(t *testing.T) {
		b := baseScenario("9.00").contents(t)
		copy(b[1:], "oops")
		_, err := ParseVersionedFile(writeScenarioFile(t, b))
		if err == nil || !strings.Contains(err.Error(), "detect VSP version") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("MissingFile", func(t *testing.T) {
		_, err := ParseVersionedFile(filepath.Join(t.TempDir(), "missing.VSP"))
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestCameraAudioDerivation(t *testing.T) {
	for _, version := range []string{"6.01", "9.00", "25.00"} {
		t.Run("V"+version, func(t *testing.T) {
			for _, detached := range []bool{false, true} {
				t.Run(fmt.Sprintf("Detached=%t", detached), func(t *testing.T) {
					s := baseScenario(version)
					video := scenarioClip{path: `C:\media\camera.avi`, length: 1000, source: 10, duration: 100, mode: 9}
					s.tracks = []scenarioTrack{{0, "Video", []scenarioClip{video}}}
					if detached {
						group := 3
						if version == "25.00" {
							group = 52
						}
						audio := video
						audio.timeline = 25
						s.tracks = append(s.tracks, scenarioTrack{group, "Voice", []scenarioClip{audio}})
					}
					doc, err := parseScenario(t, s, s.contents(t))
					if err != nil {
						t.Fatal(err)
					}
					before := storedClips(doc)
					if version != "25.00" && len(doc.Clips) != len(before) {
						t.Error("legacy parser unexpectedly derives audio")
					}
					doc.SeparateCameraAudio()
					want := 2
					if len(doc.Clips) != want || !reflect.DeepEqual(clipFrames(before), clipFrames(storedClips(doc))) {
						t.Fatal("derivation changed stored cuts or produced wrong count")
					}
					if detached && slices.ContainsFunc(doc.Clips, func(c project.Clip) bool { return c.DerivedFromClipID != "" }) {
						t.Error("detached audio duplicated")
					}
					if !detached && doc.Clips[1].DerivedFromClipID != before[0].ID {
						t.Error("missing derived camera audio")
					}
					checkReferences(t, doc)
					snapshot, err := json.Marshal(doc)
					if err != nil {
						t.Fatal(err)
					}
					doc.SeparateCameraAudio()
					after, err := json.Marshal(doc)
					if err != nil {
						t.Fatal(err)
					}
					if !bytes.Equal(after, snapshot) {
						t.Error("derivation is not idempotent")
					}
				})
			}
		})
	}
}

func clipFrames(clips []project.Clip) []project.Frames {
	frames := make([]project.Frames, len(clips))
	for i, clip := range clips {
		frames[i] = clip.Frames
	}
	return frames
}

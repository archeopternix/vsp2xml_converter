package vsp

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectHeaderSettings(t *testing.T) {
	for _, version := range []string{"6.01", "9.00", "25.00"} {
		t.Run("V"+version, func(t *testing.T) {
			s := baseScenario(version)
			s.fps, s.width, s.height, s.timecode = 29970, 1280, 720, "00:00:04.00"
			s.tracks = []scenarioTrack{{0, "Video", []scenarioClip{{path: `C:\media\camera.avi`, length: 1000, duration: 120}}}}
			doc, err := parseScenario(t, s, s.contents(t))
			if err != nil {
				t.Fatal(err)
			}
			if doc.Project.FrameRate.Numerator != 29970 || doc.Project.FrameRate.Denominator != 1000 || doc.Project.Width != 1280 || doc.Project.Height != 720 || doc.Project.DurationFrames != 120 || doc.Project.DurationTimecode != s.timecode || doc.Project.Name != "scenario.VSP" {
				t.Fatalf("header = %+v", doc.Project)
			}
			s.timecode = ""
			doc, err = parseScenario(t, s, s.contents(t))
			if version == "25.00" {
				if err != nil || doc.Project.DurationFrames != 120 || doc.Project.DurationTimecode != "" {
					t.Fatalf("missing-timecode fallback = %+v, %v", doc.Project, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "timecode") {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestVariableAudioEntryCounts(t *testing.T) {
	for _, version := range []string{"9.00", "25.00"} {
		for _, entries := range []int{1, 3, 7} {
			t.Run(fmt.Sprintf("V%s/Entries%d", version, entries), func(t *testing.T) {
				s := baseScenario(version)
				group := 3
				if version == "25.00" {
					group = 52
				}
				s.tracks = []scenarioTrack{{group, "Voice", []scenarioClip{
					{path: `C:\media\first.wav`, length: 500, duration: 40, entries: entries},
					{path: `C:\media\second.wav`, timeline: 40, source: 20, length: 500, duration: 60, entries: 2},
				}}}
				doc, err := parseScenario(t, s, s.contents(t))
				if err != nil {
					t.Fatal(err)
				}
				clips := storedClips(doc)
				if len(clips) != 2 || len(doc.Media) != 2 || clips[1].Frames.TimelineIn != 40 || clips[1].Frames.SourceIn != 20 || doc.Raw["timelineEndFrames"] != clips[1].Frames.TimelineOut {
					t.Fatalf("record boundaries lost following clip: %+v", clips)
				}
				key := "keyframeEntryCount"
				var want any = uint32(entries)
				if version == "25.00" {
					key, want = "audioEntryCount", entries
				}
				if clips[0].RawFields[key] != want {
					t.Errorf("entry count = %v, want %v", clips[0].RawFields[key], want)
				}
			})
		}
	}
}

func TestTimingSlotWidths(t *testing.T) {
	for _, version := range []string{"6.01", "9.00", "25.00"} {
		t.Run("V"+version, func(t *testing.T) {
			s := baseScenario(version)
			s.tracks = []scenarioTrack{{0, "Video", []scenarioClip{{path: `C:\media\camera.avi`, timeline: 0x01000005, length: 1000, duration: 100}}}}
			doc, err := parseScenario(t, s, s.contents(t))
			if err != nil {
				t.Fatal(err)
			}
			clip := storedClips(doc)[0]
			if version == "25.00" {
				if clip.Frames.TimelineIn != 5 || clip.Confidence != "candidate" || warningCounts(doc)["W_UNKNOWN_TIMING_WIDTH"] != 1 {
					t.Fatalf("V25 upper timing byte handling: %+v", clip)
				}
				raw, ok := clip.RawFields["timingRawUInt32LE"].([]uint32)
				if !ok || raw[0] != 0x01000005 {
					t.Error("full timing slot not preserved")
				}
			} else if clip.Frames.TimelineIn != 0x01000005 || clip.Confidence != "verified" {
				t.Fatalf("legacy uint32 timing lost: %+v", clip)
			}
		})
	}
}

func TestVersionSpecificBoundaries(t *testing.T) {
	t.Run("V9/NonzeroTransitionFooter", func(t *testing.T) {
		s := baseScenario("9.00")
		s.tracks = []scenarioTrack{{0, "Video", []scenarioClip{{path: `C:\media\camera.avi`, length: 1000, duration: 100}}}}
		b := s.contents(t)
		footer := 0x5AB + 8 + len(encodeScenarioClip(t, s.version, 0, s.tracks[0].clips[0]))
		put32(b, footer, 1)
		_, err := parseScenario(t, s, b)
		if err == nil || !strings.Contains(err.Error(), "footer or transitions") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("V25/InvalidTrackFooter", func(t *testing.T) {
		s := baseScenario("25.00")
		b := s.contents(t)
		put32(b, 0xAE3+8+8, 0)
		_, err := parseScenario(t, s, b)
		if err == nil || !strings.Contains(err.Error(), "track footer") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("V25/UnsupportedKeyframeCount", func(t *testing.T) {
		s := baseScenario("25.00")
		s.tracks = []scenarioTrack{{0, "Video", []scenarioClip{{path: `C:\media\camera.avi`, length: 1000, duration: 100}}}}
		b := s.contents(t)
		put32(b, 0xAE3+8+0x184+len(s.tracks[0].clips[0].path)+0x48, 4)
		_, err := parseScenario(t, s, b)
		if err == nil || !strings.Contains(err.Error(), "keyframe entry count 4") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("V25/UnrecognizedTransition", func(t *testing.T) {
		s := baseScenario("25.00")
		s.tracks = []scenarioTrack{{0, "Video", []scenarioClip{{path: `C:\media\camera.avi`, length: 1000, duration: 100}}}}
		b := s.contents(t)
		put32(b, 0xAE3+8, 64)
		_, err := parseScenario(t, s, b)
		if err == nil || !strings.Contains(err.Error(), "transition layout") {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestContainerFailures(t *testing.T) {
	t.Run("InvalidContainer", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "invalid.VSP")
		if err := os.WriteFile(path, []byte("not a container"), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := ParseVersionedFile(path)
		if err == nil || !strings.Contains(err.Error(), "not an OLE/CFB document") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("MissingContents", func(t *testing.T) {
		path := writeScenarioFile(t, baseScenario("9.00").contents(t))
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// Rename the directory entry while keeping a valid container.
		put16(b, 1024+128, 'X')
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
		_, err = ParseVersionedFile(path)
		if err == nil || !strings.Contains(err.Error(), `stream "Contents" not found`) {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestCameraAudioDisabledAndMultipleTracks(t *testing.T) {
	// Exercise model finalization independently of parser-specific invocation.
	for _, muted := range []bool{false, true} {
		name := "MultipleVideoTracks"
		if muted {
			name = "MutedVideo"
		}
		t.Run(name, func(t *testing.T) {
			s := baseScenario("6.01")
			c := scenarioClip{path: `C:\media\camera.avi`, length: 1000, duration: 100}
			s.tracks = []scenarioTrack{{0, "Video", []scenarioClip{c}}, {1, "Overlay", []scenarioClip{c}}}
			doc, err := parseScenario(t, s, s.contents(t))
			if err != nil {
				t.Fatal(err)
			}
			if muted {
				enabled := false
				doc.Clips[0].AudioEnabled = &enabled
			}
			doc.SeparateCameraAudio()
			wantClips, wantTracks := 4, 4
			if muted {
				wantClips, wantTracks = 3, 3
			}
			if len(doc.Clips) != wantClips || len(doc.Tracks) != wantTracks {
				t.Fatalf("clips/tracks = %d/%d, want %d/%d", len(doc.Clips), len(doc.Tracks), wantClips, wantTracks)
			}
			checkReferences(t, doc)
			for i, clip := range doc.Clips {
				if clip.DerivedFromClipID == "" {
					continue
				}
				if i == 0 || doc.Clips[i-1].ID != clip.DerivedFromClipID || clip.TrackIndex != doc.Clips[i-1].TrackIndex+1 {
					t.Errorf("derived clip %s does not follow its video", clip.ID)
				}
				if muted && clip.DerivedFromClipID == "clip-1" {
					t.Error("muted video generated audio")
				}
			}
		})
	}
}

func TestOpaquePayloadsRetainFollowingCuts(t *testing.T) {
	for _, file := range []string{"Italien2003", "Marco_2006_BadKleinkirchheim", "2022 Ostern Ingolstadt"} {
		t.Run(file, func(t *testing.T) {
			path := filepath.Join("testdata", file+".VSP")
			doc, err := ParseVersionedFile(path)
			if err != nil {
				t.Fatal(err)
			}
			b, _, err := readVSPContents(path)
			if err != nil {
				t.Fatal(err)
			}
			groups := doc.Raw["unsupportedTrackGroups"].([]unsupportedTrackGroup)
			for _, group := range groups {
				foundLater := false
				for _, clip := range storedClips(doc) {
					if clip.ParserRecordOffset > int64(group.Offset+8+len(group.Data)) {
						foundLater = true
					}
				}
				if !foundLater || !bytes.Contains(b, group.Data) {
					t.Errorf("opaque group %q lost payload or following cuts", group.Name)
				}
			}
		})
	}
}

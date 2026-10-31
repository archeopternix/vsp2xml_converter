package vsp

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"

	"github.com/archeopternix/vsp2xml/internal/project"
)

// The factory writes the documented layouts independently of parser helpers.
// It deliberately supports only the record variants exercised by these tests.
type scenario struct {
	version       string
	fps           uint32
	width, height uint16
	timecode      string
	tracks        []scenarioTrack
}

type scenarioTrack struct {
	group int
	name  string
	clips []scenarioClip
}

type scenarioClip struct {
	path                               string // Raw path bytes: legacy versions use Windows-1252.
	timeline, source, length, duration uint32
	entries                            int
	effect                             bool
	mode                               uint32
}

func baseScenario(version string) scenario {
	return scenario{version: version, fps: 25000, width: 720, height: 576, timecode: "00:00:04:00"}
}

func (s scenario) contents(t *testing.T) []byte {
	t.Helper()
	start, groups, fpsOffset, tcOffset := 0x545, 5, 0x3F, 8
	storedVersion := s.version
	switch s.version {
	case "6.01":
	case "9.00":
		start = 0x5AB
	case "25.00":
		start, groups, fpsOffset, tcOffset, storedVersion = 0xAE3, 61, 0x45, 10, "V25.00"
	default:
		t.Fatalf("factory: unsupported version %q", s.version)
	}
	b := make([]byte, start)
	b[0] = byte(len(storedVersion))
	copy(b[1:], storedVersion)
	copy(b[tcOffset:], s.timecode)
	put32(b, fpsOffset, s.fps)
	put16(b, fpsOffset+4, s.width)
	put16(b, fpsOffset+6, s.height)
	tracks := make(map[int]scenarioTrack)
	for _, track := range s.tracks {
		if track.group < 0 || track.group >= groups {
			t.Fatalf("factory: invalid group %d", track.group)
		}
		if _, exists := tracks[track.group]; exists {
			t.Fatalf("factory: duplicate group %d", track.group)
		}
		tracks[track.group] = track
	}
	for group := range groups {
		track := tracks[group]
		code := group
		if s.version == "25.00" && group >= 50 {
			code -= 43
		}
		header := make([]byte, 8)
		put32(header, 0, uint32(code))
		put32(header, 4, uint32(len(track.clips)))
		b = append(b, header...)
		for _, clip := range track.clips {
			b = append(b, encodeScenarioClip(t, s.version, group, clip)...)
		}
		if s.version == "9.00" {
			b = append(b, 0, 0, 0, 0)
		}
		if s.version == "25.00" {
			name := track.name
			if name == "" {
				name = fmt.Sprintf("Track%d", group)
			}
			if len(name) > 255 {
				t.Fatal("factory: track name exceeds 255 bytes")
			}
			footer := make([]byte, 0x22)
			put32(footer, 8, 0x201)
			footer[0x21] = byte(len(name))
			b = append(b, footer...)
			b = append(b, name...)
		}
	}
	return b
}

func encodeScenarioClip(t *testing.T, version string, group int, c scenarioClip) []byte {
	t.Helper()
	audio := group >= 3
	if version == "25.00" {
		audio = group >= 52
	}
	if (version != "25.00" && group == 2) || (version == "9.00" && group == 1) || (version == "25.00" && (group == 50 || group == 51)) {
		t.Fatal("factory: opaque groups require explicit payloads; use real fixtures")
	}
	if len(c.path) == 0 || len(c.path) > 255 {
		t.Fatal("factory: path must contain 1..255 bytes")
	}
	prefix, tail := 0x94, 0x20
	entries := c.entries
	if entries < 0 || entries > 100 {
		t.Fatal("factory: entry count must be in 0..100")
	}
	if entries == 0 {
		entries = 2
	}
	switch version {
	case "6.01":
		if c.effect || c.entries != 0 {
			t.Fatal("factory: V6 effects/keyframes unsupported")
		}
		if audio {
			tail = 0x2E
		}
	case "9.00":
		prefix, tail = 0x115, 0x4C+entries*0x24+0x10
		if audio {
			tail = 0x42 + entries*0x24 + 0x0C
		}
		if c.effect {
			prefix += 0x277
		}
	case "25.00":
		prefix, tail = 0x183, 0x32E+(entries-2)*0x44
		if audio {
			tail = 0x42 + entries*0x44 + 0x0D
		} else if entries != 2 && entries != 3 {
			t.Fatal("factory: V25 video requires 2 or 3 entries")
		}
		if c.effect {
			prefix += 0x17F
		}
	}
	if audio && c.effect {
		t.Fatal("factory: audio effect unsupported")
	}
	e := prefix + 1 + len(c.path)
	b := make([]byte, e+tail)
	put32(b, 0, 1)
	if audio {
		put32(b, 0, 2)
	}
	put32(b, 4, c.timeline)
	put32(b, 8, c.source)
	put32(b, 12, c.length)
	put32(b, 16, c.duration)
	put32(b, 0x14, uint32(group))
	if version != "6.01" {
		put32(b, 0x74, c.mode)
	}
	if c.effect {
		put32(b, 0x78, 1)
		if version == "9.00" {
			copy(b[0x90:], "\x0eUlead uvColAdj")
		} else {
			copy(b[0x93:], "\x07DeShAkE")
		}
	}
	b[prefix] = byte(len(c.path))
	copy(b[prefix+1:], c.path)
	if version != "6.01" {
		countOffset := 0x48
		if audio {
			countOffset = 0x3E
		}
		put32(b, e+countOffset, uint32(entries))
	}
	if audio {
		put16(b, e+0x1E, 2)
		put32(b, e+0x20, 44100)
		put32(b, e+0x24, 176400)
		put16(b, e+0x28, 4)
		put16(b, e+0x2A, 16)
	} else if version == "25.00" {
		d := e + (entries-2)*0x44
		put32(b, d+0xE8, 0x174)
		copy(b[d+0xEC:], c.path)
		put32(b, d+0x200, c.length)
		put16(b, d+0x204, 640)
		put16(b, d+0x206, 480)
		put32(b, d+0x20C, 30000)
		put16(b, d+0x21C, 2)
		put16(b, d+0x21E, 16)
		put32(b, d+0x220, 48000)
	}
	return b
}

func parseScenario(t *testing.T, s scenario, b []byte) (project.Document, error) {
	t.Helper()
	switch s.version {
	case "6.01":
		return parseV6("scenario.VSP", int64(len(b)), b)
	case "9.00":
		return parseV9("scenario.VSP", int64(len(b)), b)
	case "25.00":
		return parse("scenario.VSP", int64(len(b)), b)
	default:
		t.Fatalf("unsupported version %s", s.version)
		return project.Document{}, nil
	}
}

func put32(b []byte, offset int, value uint32) { binary.LittleEndian.PutUint32(b[offset:], value) }
func put16(b []byte, offset int, value uint16) { binary.LittleEndian.PutUint16(b[offset:], value) }

// writeScenarioFile wraps Contents in a minimal CFB v3 container. Streams are
// padded to 4096 bytes so no mini-stream or production CFB writer is needed.
func writeScenarioFile(t *testing.T, contents []byte) string {
	t.Helper()
	size := max(4096, len(contents))
	sectors := (size + 511) / 512
	if sectors+2 > 128 {
		t.Fatal("factory: scenario exceeds single FAT sector")
	}
	b := make([]byte, (sectors+3)*512)
	copy(b, []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1})
	put16(b, 24, 0x3E)
	put16(b, 26, 3)
	put16(b, 28, 0xFFFE)
	put16(b, 30, 9)
	put16(b, 32, 6)
	put32(b, 44, 1)
	put32(b, 48, 1)
	put32(b, 56, 4096)
	put32(b, 60, 0xFFFFFFFE)
	put32(b, 68, 0xFFFFFFFE)
	for i := range 109 {
		put32(b, 76+i*4, 0xFFFFFFFF)
	}
	put32(b, 76, 0)
	for i := range 128 {
		put32(b, 512+i*4, 0xFFFFFFFF)
	}
	put32(b, 512, 0xFFFFFFFD)
	put32(b, 516, 0xFFFFFFFE)
	for i := range sectors {
		next := uint32(i + 3)
		if i == sectors-1 {
			next = 0xFFFFFFFE
		}
		put32(b, 512+(i+2)*4, next)
	}
	for i, name := range []string{"Root Entry", "Contents"} {
		off := 1024 + i*128
		for j, c := range utf16.Encode([]rune(name)) {
			put16(b, off+j*2, c)
		}
		put16(b, off+64, uint16((len(name)+1)*2))
		b[off+66], b[off+67] = 2, 1
		put32(b, off+68, 0xFFFFFFFF)
		put32(b, off+72, 0xFFFFFFFF)
		put32(b, off+76, 0xFFFFFFFF)
		if i == 0 {
			b[off+66] = 5
			put32(b, off+76, 1)
			put32(b, off+116, 0xFFFFFFFE)
		} else {
			put32(b, off+116, 2)
			put32(b, off+120, uint32(size))
		}
	}
	copy(b[1536:], contents)
	path := filepath.Join(t.TempDir(), "scenario.VSP")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

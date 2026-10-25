package vsp

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/cfb"
	"github.com/archeopternix/vsp2xml/internal/project"
)

var headerVersionRE = regexp.MustCompile(`^V?[0-9]+\.[0-9]+$`)

// GetVSPVersion reads the Contents header without parsing tracks or clips.
// The returned version has no V prefix, for example "25.00" or "9.00".
func GetVSPVersion(path string) (string, error) {
	b, _, err := readVSPContents(path)
	if err != nil {
		return "", err
	}
	if len(b) < 2 || int(b[0])+1 > len(b) {
		return "", fmt.Errorf("missing or truncated VSP version header")
	}
	version := string(b[1 : 1+int(b[0])])
	if !headerVersionRE.MatchString(version) {
		return "", fmt.Errorf("invalid VSP version header %q", version)
	}
	return strings.TrimPrefix(version, "V"), nil
}

// ParseVersionedFile selects exactly one parser using the stored VSP version.
func ParseVersionedFile(path string) (project.Document, error) {
	version, err := GetVSPVersion(path)
	if err != nil {
		return project.Document{}, fmt.Errorf("detect VSP version: %w", err)
	}
	switch version {
	case "25.00":
		return ParseFile(path)
	case "9.00":
		b, size, err := readVSPContents(path)
		if err != nil {
			return project.Document{}, err
		}
		return parseV9(path, size, b)
	default:
		return project.Document{}, fmt.Errorf("unsupported VSP version %q; supported versions: 25.00, 9.00", version)
	}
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

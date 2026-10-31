package vsp

import (
	"fmt"
	"regexp"
	"strings"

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
	return vspVersion(b)
}

func vspVersion(b []byte) (string, error) {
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
	b, size, err := readVSPContents(path)
	if err != nil {
		return project.Document{}, fmt.Errorf("detect VSP version: %w", err)
	}
	version, err := vspVersion(b)
	if err != nil {
		return project.Document{}, fmt.Errorf("detect VSP version: %w", err)
	}
	switch version {
	case "25.00":
		return parseV25(path, size, b)
	case "6.01":
		return parseV6(path, size, b)
	case "9.00":
		return parseV9(path, size, b)
	default:
		return project.Document{}, fmt.Errorf("unsupported VSP version %q; supported versions: 25.00, 9.00, 6.01", version)
	}
}

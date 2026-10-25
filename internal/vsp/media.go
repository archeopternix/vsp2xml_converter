package vsp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/project"
)

// ResolveMedia keeps available original paths, otherwise recursively searches dir
// for a unique case-insensitive filename match, including the extension. It only
// relocates files; enhanced-media selection and metadata probing are not implemented.
// Missing or ambiguous matches warn only when a search directory was supplied.
func ResolveMedia(doc *project.Document, dir string) error {
	if dir != "" {
		info, err := os.Stat(dir)
		if err != nil {
			return fmt.Errorf("media directory %q: %w", dir, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("media directory %q is not a directory", dir)
		}
	}
	for i := range doc.Media {
		media := &doc.Media[i]
		if info, err := os.Stat(media.OriginalPath); err == nil && info.Mode().IsRegular() {
			media.ResolvedPath = media.OriginalPath
			continue
		}
		if dir == "" {
			continue
		}
		var matches []string
		err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !strings.EqualFold(entry.Name(), media.OriginalName) {
				return nil
			}
			if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
				matches = append(matches, path)
				if len(matches) > 1 {
					return filepath.SkipAll
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("search media directory %q: %w", dir, err)
		}
		switch len(matches) {
		case 0:
			doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_MEDIA_NOT_FOUND", Severity: "warning", Message: fmt.Sprintf("media file %q not found under %q", media.OriginalName, dir)})
		case 1:
			media.ResolvedPath = matches[0]
		default:
			doc.Warnings = append(doc.Warnings, project.Diagnostic{Code: "W_MEDIA_AMBIGUOUS", Severity: "warning", Message: fmt.Sprintf("multiple files named %q found under %q", media.OriginalName, dir)})
		}
	}
	return nil
}

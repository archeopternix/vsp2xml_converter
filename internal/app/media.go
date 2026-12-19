package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/export"
	"github.com/archeopternix/vsp2xml/internal/project"
)

// MediaPlan tracks the verified prefix of the export's unique media paths.
type MediaPlan struct {
	Addon, Extension string
	Verified         int
	Missing          string
	refs             []resource
	files            map[string]string
	dirs             map[string][]string
}

type resource struct {
	source, target string
	video          bool
	ids            []string
}

// PrepareMedia selects only sources used by exported clips.
func PrepareMedia(input string, doc *project.Document) (MediaPlan, error) {
	media, err := export.ReferencedMedia(*doc)
	if err != nil {
		return MediaPlan{}, err
	}
	p := MediaPlan{files: make(map[string]string), dirs: make(map[string][]string)}
	indices := make(map[string]int)
	for _, m := range media {
		path := m.ResolvedPath
		if path == "" {
			path = m.OriginalPath
		}
		if path == "" {
			path = m.OriginalName
		}
		if path == "" {
			return p, fmt.Errorf("media %s has no path", m.ID)
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(filepath.Dir(input), path)
		}
		path = filepath.Clean(path)
		i, ok := indices[path]
		if !ok {
			i = len(p.refs)
			indices[path] = i
			p.refs = append(p.refs, resource{source: path, target: path})
		}
		r := &p.refs[i]
		r.video = r.video || m.HasVideo
		r.ids = append(r.ids, m.ID)
	}
	return p, nil
}

// Target returns the expected path before checking alternate directories.
func (p MediaPlan) Target(source string, video bool) string {
	if path := p.files[source]; path != "" {
		return path
	}
	if !video {
		return source
	}
	ext := filepath.Ext(source)
	// VSP stills can also be marked as video on a picture track.
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg", ".png", ".bmp", ".gif", ".tiff", ".tif", ".webp", ".heic", ".avif", ".tga", ".psd", ".svg", ".ico", ".dng", ".heif", ".exr", ".jpe", ".jfif":
		return source
	}
	suffix := ext
	if p.Extension != "" {
		suffix = "." + strings.TrimPrefix(p.Extension, ".")
	}
	return strings.TrimSuffix(source, ext) + p.Addon + suffix
}

// Count returns the number of unique media sources.
func (p MediaPlan) Count() int { return len(p.refs) }

// MediaRow describes one source and its effective destination.
type MediaRow struct {
	Source, Output    string
	Verified, Missing bool
}

// Row previews the current filename rules without modifying verification or reading files.
func (p MediaPlan) Row(index int, addon, ext string) MediaRow {
	r := p.refs[index]
	changed := p.Addon != addon || p.Extension != ext
	p.Addon, p.Extension = addon, ext
	row := MediaRow{Source: r.source, Output: p.Target(r.source, r.video)}
	if !changed {
		if index < p.Verified {
			row.Output, row.Verified = r.target, true
		}
		if index == p.Verified && p.Missing != "" {
			row.Output, row.Missing = p.Missing, true
		}
	}
	return row
}

// Configure resets validation only when the filename rules change.
func (p *MediaPlan) Configure(addon, ext string) error {
	if strings.ContainsAny(addon+ext, `<>:"/\|?*`) || ext == "." {
		return fmt.Errorf("enter a filename addon and extension without path or reserved characters")
	}
	if addon != p.Addon || ext != p.Extension {
		p.Addon, p.Extension = addon, ext
		p.Verified, p.Missing = 0, ""
	}
	return nil
}

// Locate pins the exact selection and suggests its directory for siblings.
func (p *MediaPlan) Locate(path string) {
	source := p.refs[p.Verified].source
	p.files[source] = path
	dir := filepath.Dir(source)
	p.dirs[dir] = append(p.dirs[dir], filepath.Dir(path))
	p.Missing = ""
}

// Check resumes at the first unverified source and stops at the first miss.
func (p *MediaPlan) Check(ctx context.Context, log *slog.Logger) error {
	return p.CheckProgress(ctx, log, nil)
}

// CheckProgress reports each newly verified row on the checking goroutine.
func (p *MediaPlan) CheckProgress(ctx context.Context, log *slog.Logger, report func(int, MediaRow) error) error {
	for p.Verified < len(p.refs) {
		if err := ctx.Err(); err != nil {
			return err
		}
		r := &p.refs[p.Verified]
		target := p.Target(r.source, r.video)
		found := regular(target)
		if !found && p.files[r.source] == "" {
			dirs := p.dirs[filepath.Dir(r.source)]
			for i := len(dirs) - 1; i >= 0; i-- {
				candidate := filepath.Join(dirs[i], filepath.Base(target))
				if regular(candidate) {
					target = candidate
					found = true
					break
				}
			}
		}
		if !found {
			p.Missing = target
			log.Warn("Missing media", "path", target)
			return nil
		}
		r.target = target
		p.Missing = ""
		p.Verified++
		if report != nil {
			if err := report(p.Verified, p.Row(p.Verified-1, p.Addon, p.Extension)); err != nil {
				return fmt.Errorf("report media progress: %w", err)
			}
		}
		log.Info("Resolved media", "source", r.source, "target", target)
	}
	return nil
}

func regular(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// Apply sets only export paths on a copy, keeping retries independent.
func (p MediaPlan) Apply(doc project.Document, log *slog.Logger) project.Document {
	paths := make(map[string]string)
	for i, r := range p.refs {
		path := r.target
		if i >= p.Verified {
			path = p.Target(r.source, r.video)
			log.Warn("Exporting unverified media", "path", path)
		}
		for _, id := range r.ids {
			paths[id] = path
		}
	}
	doc.Media = slices.Clone(doc.Media)
	doc.Clips = slices.Clone(doc.Clips)
	doc.Warnings = slices.Clip(doc.Warnings)
	for i, m := range doc.Media {
		if path, ok := paths[m.ID]; ok {
			doc.Media[i].ResolvedPath = path
		}
	}
	return doc
}

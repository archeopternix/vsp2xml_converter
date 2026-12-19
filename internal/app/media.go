package app

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/export"
	"github.com/archeopternix/vsp2xml/internal/project"
)

// MediaPlan retains exact selections separately from directory hints.
type MediaPlan struct {
	Addon, Extension string
	Missing          []string
	Count            int
	Ready            bool
	files            map[string]string
	original         []byte
	refs             []resource
	checked          map[string]bool
	dirs             map[string][]string
}

// Locate pins a selected file and suggests its directory for missing siblings.
func (p *MediaPlan) Locate(path, target string) {
	if p.files == nil {
		p.files = make(map[string]string)
		p.dirs = make(map[string][]string)
	}
	p.Ready = false
	delete(p.checked, target)
	for _, r := range p.refs {
		if r.target != path {
			continue
		}
		source := r.source
		p.files[source] = target
		dir := filepath.Dir(source)
		p.dirs[dir] = append(p.dirs[dir], filepath.Dir(target))
	}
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

type resource struct {
	source, target string
	video          bool
	start, end     int
}

// PrepareMedia indexes only src values in the generated FCPXML resources.
// Byte offsets let us copy all other XML verbatim, including escaped names.
func PrepareMedia(input string, doc *project.Document) (MediaPlan, error) {
	for i := range doc.Media {
		m := &doc.Media[i]
		path := m.ResolvedPath
		if path == "" {
			path = m.OriginalPath
		}
		if path == "" {
			path = m.OriginalName
		}
		if path != "" && !filepath.IsAbs(path) {
			m.ResolvedPath = filepath.Join(filepath.Dir(input), path)
		}
	}
	data, err := Encode(doc, true, false, "")
	if err != nil {
		return MediaPlan{}, err
	}
	sources := make(map[string]bool)
	p := MediaPlan{original: data, checked: make(map[string]bool)}
	dec := xml.NewDecoder(bytes.NewReader(data))
	inside := false
	for {
		offset := int(dec.InputOffset())
		tok, err := dec.Token()
		if err != nil {
			return p, fmt.Errorf("read FCPXML resources: %w", err)
		}
		switch t := tok.(type) {
		case xml.EndElement:
			if t.Name.Local == "resources" {
				p.Count = len(sources)
				return p, nil
			}
		case xml.StartElement:
			if t.Name.Local == "resources" {
				inside = true
				continue
			}
			if !inside {
				continue
			}
			var src string
			var video bool
			for _, a := range t.Attr {
				switch a.Name.Local {
				case "src":
					src = a.Value
				case "hasVideo":
					video = a.Value == "1"
				}
			}
			if src == "" {
				continue
			}
			u, err := url.Parse(src)
			if err != nil {
				return p, fmt.Errorf("parse media URL: %w", err)
			}
			if u.Scheme != "file" {
				continue
			}
			path := u.Path
			if u.Host != "" {
				path = "//" + u.Host + path
			} else if len(path) > 2 && path[0] == '/' && path[2] == ':' {
				path = path[1:]
			}
			sources[path] = true
			tag := data[offset:dec.InputOffset()]
			const prefix = ` src="`
			pos := bytes.Index(tag, []byte(prefix))
			if pos < 0 {
				return p, fmt.Errorf("missing src value for %q", src)
			}
			start := pos + len(prefix)
			end := start + bytes.IndexByte(tag[start:], '"')
			p.refs = append(p.refs, resource{source: filepath.FromSlash(path), video: video, start: offset + start, end: offset + end})
		}
	}
}

func (p *MediaPlan) exists(path string) bool {
	if found, ok := p.checked[path]; ok {
		return found
	}
	info, err := os.Stat(path)
	found := err == nil && info.Mode().IsRegular()
	p.checked[path] = found
	return found
}

// Resolve checks each distinct path once until an explicit refresh.
func (p *MediaPlan) Resolve(ctx context.Context, addon, ext string, refresh bool, log *slog.Logger) error {
	if strings.ContainsAny(addon+ext, `<>:"/\|?*`) || ext == "." {
		return fmt.Errorf("enter a filename addon and extension without path or reserved characters")
	}
	if refresh {
		clear(p.checked)
	}
	unchanged := addon == p.Addon && ext == p.Extension
	p.Addon, p.Extension = addon, ext
	p.Missing = nil
	seen := make(map[string]bool)
	for i := range p.refs {
		if err := ctx.Err(); err != nil {
			return err
		}
		r := &p.refs[i]
		if unchanged && p.checked[r.target] {
			seen[r.target] = true
			continue
		}
		target := p.Target(r.source, r.video)
		if !p.exists(target) && p.files[r.source] == "" {
			dirs := p.dirs[filepath.Dir(r.source)]
			for j := len(dirs) - 1; j >= 0; j-- {
				candidate := filepath.Join(dirs[j], filepath.Base(target))
				if p.exists(candidate) {
					target = candidate
					break
				}
			}
		}
		if target != r.target && p.checked[target] {
			log.Info("Resolved media", "source", r.source, "target", target)
		}
		r.target = target
		if !seen[target] && !p.checked[target] {
			p.Missing = append(p.Missing, target)
		}
		seen[target] = true
	}
	p.Ready = true
	p.Count = len(seen)
	return nil
}

// XML applies the current resource paths without rechecking the filesystem.
func (p *MediaPlan) XML() ([]byte, error) {
	var out bytes.Buffer
	last := 0
	for _, r := range p.refs {
		if r.target == r.source {
			continue
		}
		src, err := export.FileURL(r.target)
		if err != nil {
			return nil, err
		}
		out.Write(p.original[last:r.start])
		if err := xml.EscapeText(&out, []byte(src)); err != nil {
			return nil, err
		}
		last = r.end
	}
	if last == 0 {
		return p.original, nil
	}
	out.Write(p.original[last:])
	return out.Bytes(), nil
}

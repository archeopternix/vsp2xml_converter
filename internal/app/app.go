package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/export"
	"github.com/archeopternix/vsp2xml/internal/prel"
	"github.com/archeopternix/vsp2xml/internal/project"
	"github.com/archeopternix/vsp2xml/internal/vsp"
)

// Load parses a project and prepares its camera audio.
func Load(ctx context.Context, input string) (project.Document, error) {
	var doc project.Document
	var err error
	switch strings.ToLower(filepath.Ext(input)) {
	case ".vsp":
		doc, err = vsp.ParseVersionedFile(input)
	case ".prel":
		doc, err = prel.ParseFile(ctx, input)
	case ".json":
		var data []byte
		data, err = os.ReadFile(input)
		if err == nil {
			err = json.Unmarshal(data, &doc)
		}
	default:
		return doc, fmt.Errorf("unsupported input extension; use .VSP, .prel or .json")
	}
	if err != nil {
		return doc, err
	}
	if doc.TimeScale == 0 {
		doc.SeparateCameraAudio()
	}

	return doc, ctx.Err()
}

// Encode prepares the complete output before any file is opened.
// A nonempty media directory forces all XML references into that directory.
func Encode(doc *project.Document, xml, strict bool, mediaDirectory string) ([]byte, error) {
	var err error
	// Complete validation and encoding before opening the output file.
	var data bytes.Buffer
	if xml {
		if mediaDirectory != "" {
			mediaPath, pathErr := filepath.Abs(mediaDirectory)
			if pathErr != nil {
				return nil, fmt.Errorf("resolve output directory: %w", pathErr)
			}
			for i := range doc.Media {
				m := &doc.Media[i]
				name := m.OriginalName
				if name == "" {
					name = m.OriginalPath
				}
				name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
				if name == "." || name == string(filepath.Separator) {
					return nil, fmt.Errorf("media %q: filename is empty", m.ID)
				}
				m.ResolvedPath = filepath.Join(mediaPath, name)
			}
		}
		err = export.FCPXML(&data, doc, strict)
	} else {
		err = export.JSON(&data, *doc)
	}

	return data.Bytes(), err
}

// Write saves encoded data while protecting the input project.
func Write(input, output string, data []byte) error {
	// Refuse to replace the input, including hard links and symlinks.
	inputPath, err := filepath.Abs(input)
	if err != nil {
		return err
	}
	outputPath, err := filepath.Abs(output)
	if err != nil {
		return err
	}
	inputInfo, err := os.Stat(input)
	if err != nil {
		return err
	}
	outputInfo, statErr := os.Stat(output)
	if inputPath == outputPath || statErr == nil && os.SameFile(inputInfo, outputInfo) {
		return fmt.Errorf("output must differ from input")
	}
	return os.WriteFile(output, data, 0644)
}

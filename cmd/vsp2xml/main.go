package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/export"
	"github.com/archeopternix/vsp2xml/internal/prel"
	"github.com/archeopternix/vsp2xml/internal/project"
	"github.com/archeopternix/vsp2xml/internal/vsp"
)

const version = "0.1.0"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Println(version)
		return
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("vsp2xml", flag.ContinueOnError)
	out := fs.String("o", "", "output filename or json/fcpxml shorthand; writes beside input")
	mediaDir := fs.String("media-dir", "", "search for media files under this directory")
	strict := fs.Bool("strict", false, "reject uncertain or unsupported XML clips")
	fs.Usage = usage
	input := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		input, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	want := 1
	if input != "" {
		want = 0
	}
	if fs.NArg() != want {
		fs.Usage()
		return fmt.Errorf("expected one input file")
	}
	if want == 1 {
		input = fs.Arg(0)
	}
	output := ""
	if *out != "" {
		name := filepath.Base(*out)
		switch strings.ToLower(*out) {
		case "json", "fcpxml":
			base := filepath.Base(input)
			name = strings.TrimSuffix(base, filepath.Ext(base)) + "." + strings.ToLower(*out)
		}
		output = filepath.Join(filepath.Dir(input), name)
	}
	outputExt := strings.ToLower(filepath.Ext(output))
	if output != "" && outputExt != ".json" && outputExt != ".xml" && outputExt != ".fcpxml" {
		return fmt.Errorf("unsupported output extension %q; use .json, .xml or .fcpxml", outputExt)
	}
	var doc project.Document
	var err error
	switch strings.ToLower(filepath.Ext(input)) {
	case ".vsp":
		doc, err = vsp.ParseVersionedFile(input)
	case ".prel":
		doc, err = prel.ParseFile(context.Background(), input)
	case ".json":
		var data []byte
		data, err = os.ReadFile(input)
		if err == nil {
			err = json.Unmarshal(data, &doc)
		}
	default:
		return fmt.Errorf("unsupported input extension; use .VSP, .prel or .json")
	}
	if err != nil {
		return err
	}
	if doc.TimeScale == 0 {
		doc.SeparateCameraAudio()
	}
	if err := vsp.ResolveMedia(&doc, *mediaDir); err != nil {
		return err
	}
	// Complete validation and encoding before opening the output file.
	var data bytes.Buffer
	if outputExt == ".xml" || outputExt == ".fcpxml" {
		mediaPath, pathErr := filepath.Abs(filepath.Dir(output))
		if pathErr != nil {
			return fmt.Errorf("resolve output directory: %w", pathErr)
		}
		for i := range doc.Media {
			m := &doc.Media[i]
			name := m.OriginalName
			if name == "" {
				name = m.OriginalPath
			}
			name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
			if name == "." || name == string(filepath.Separator) {
				return fmt.Errorf("media %q: filename is empty", m.ID)
			}
			m.ResolvedPath = filepath.Join(mediaPath, name)
		}
		err = export.FCPXML(&data, &doc, *strict)
	} else {
		err = export.JSON(&data, doc)
	}
	for _, warning := range doc.Warnings {
		fmt.Fprintf(os.Stderr, "%s: %s\n", warning.Code, warning.Message)
	}
	if err != nil {
		return err
	}
	if output == "" {
		_, err = io.Copy(os.Stdout, &data)
		return err
	}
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
	return os.WriteFile(output, data.Bytes(), 0644)
}

func usage() {
	fmt.Fprintln(os.Stderr, "vsp2xml", version)
	fmt.Fprintln(os.Stderr, "usage: vsp2xml input.VSP|input.prel|input.json [-o json|fcpxml|output.json|output.xml|output.fcpxml] [--media-dir DIR] [--strict]")
	fmt.Fprintln(os.Stderr, "Output files are written beside the input; output path directories are ignored.")
	fmt.Fprintln(os.Stderr, "Without -o, print JSON analysis to stdout.")
}

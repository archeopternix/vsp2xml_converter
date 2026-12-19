package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/app"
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
	doc, err := app.Load(context.Background(), input)
	if err != nil {
		return err
	}
	if err := vsp.ResolveMedia(&doc, *mediaDir); err != nil {
		return err
	}

	data, err := app.Encode(&doc, outputExt == ".xml" || outputExt == ".fcpxml", *strict, filepath.Dir(output))
	for _, warning := range doc.Warnings {
		fmt.Fprintf(os.Stderr, "%s: %s\n", warning.Code, warning.Message)
	}
	if err != nil {
		return err
	}
	if output == "" {
		_, err = os.Stdout.Write(data)
		return err
	}

	return app.Write(input, output, data)
}

func usage() {
	fmt.Fprintln(os.Stderr, "vsp2xml", version)
	fmt.Fprintln(os.Stderr, "usage: vsp2xml input.VSP|input.prel|input.json [-o json|fcpxml|output.json|output.xml|output.fcpxml] [--media-dir DIR] [--strict]")
	fmt.Fprintln(os.Stderr, "Output files are written beside the input; output path directories are ignored.")
	fmt.Fprintln(os.Stderr, "Without -o, print JSON analysis to stdout.")
}

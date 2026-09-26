package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/archeopternix/vsp2xml/internal/vsp"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "inspect":
		inspect(os.Args[2:])
	case "version":
		fmt.Println(version)
	default:
		usage()
		os.Exit(2)
	}
}

func inspect(args []string) {
	fs := flag.NewFlagSet("inspect", flag.ExitOnError)
	out := fs.String("o", "", "write JSON to file instead of stdout")
	mediaDir := fs.String("media-dir", "", "search for media files under this directory")
	fs.Usage = func() { fmt.Fprintln(os.Stderr, "usage: vsp2xml inspect input.VSP [-o report.json] [--media-dir DIR]") }
	input := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		input, args = args[0], args[1:]
	}
	fs.Parse(args)
	want := 1
	if input != "" {
		want = 0
	}
	if fs.NArg() != want {
		fs.Usage()
		os.Exit(2)
	}
	if want == 1 {
		input = fs.Arg(0)
	}
	doc, err := vsp.ParseFile(input)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if err := vsp.ResolveMedia(&doc, *mediaDir); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	var file *os.File
	var enc *json.Encoder
	if *out == "" {
		enc = json.NewEncoder(os.Stdout)
	} else {
		file, err = os.Create(*out)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		defer file.Close()
		enc = json.NewEncoder(file)
	}
	enc.SetIndent("", "  ")
	if err := doc.WriteJSON(enc); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	for _, warning := range doc.Warnings {
		fmt.Fprintf(os.Stderr, "%s: %s\n", warning.Code, warning.Message)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "vsp2xml", version)
	fmt.Fprintln(os.Stderr, "usage: vsp2xml inspect input.VSP [-o report.json] [--media-dir DIR]")
}

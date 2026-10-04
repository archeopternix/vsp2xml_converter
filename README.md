# vsp2xml

A small Go CLI for reading Corel VideoStudio 2023 `.VSP` projects and exporting generic JSON or FCPXML.

The parser reads the OLE/CFB `Contents` stream and produces a generic JSON document containing:

- VSP version and project duration,
- project frame rate, picture dimensions and internal project name,
- source media paths and available decoded audio metadata,
- source in, source out, and duration in frames,
- timeline positions,
- raw timing-field metadata,
- parser warnings.

The current parser targets the `V25.00` layout observed in the supplied Test1–Test4 projects. It includes separate audio records matching the Test4 layout, with candidate source and timeline timing, raw end/length values, and uncertainty warnings. Detected audio clips are assigned to `Audio 1`; original track assignments and audio/video links are not yet established. Media sources are detected separately from timeline clips: a source record alone does not establish a populated track, and pure audio sources do not create video clips. Unsupported timeline assignments remain unavailable or are marked as candidates. Enhanced-media replacement and additional VSP layouts are planned for later phases.

## Requirements

- Go 1.27 or newer

## Usage

```bash
go run ./cmd/vsp2xml ./test/Test1.VSP -o Test1.json
```

Or build a binary:

```bash
go build -o bin/vsp2xml ./cmd/vsp2xml
bin/vsp2xml ./test/Test1.VSP -o Test1.json
```

Without `-o`, inspect the input and print JSON to stdout:

```bash
go run ./cmd/vsp2xml ./test/Test1.VSP
```

If the media path saved in the VSP file is unavailable, search another directory by media file name:

```bash
go run ./cmd/vsp2xml ./test/Test1.VSP --media-dir /path/to/media -o Test1.json
```

The JSON keeps `originalPath` and adds `resolvedPath` when the file is found. Missing or ambiguous matches produce a warning.

`-o` is the only output option. Its extension selects the exporter, ignoring case: `.json` writes generic JSON; `.xml` and `.fcpxml` write FCPXML 1.7. Other extensions are rejected. Input may be `.VSP` or a previously exported `.json` document:

```bash
bin/vsp2xml ./test/Test3.VSP -o Test3.xml
bin/vsp2xml Test3.json -o Test3.fcpxml
```

XML preserves integer-frame edit points as rational seconds, uses resolved paths when available, and separates video and confirmed audio. Timeline gaps are retained; overlapping clips on the same track are unsupported. Unconfirmed or unsupported clips are omitted with warnings on stderr and in the XML sequence note. `--strict` rejects those clips before writing the output:

```bash
bin/vsp2xml ./test/Test4.VSP -o Test4.xml --strict
```

Test4 audio currently has candidate timing and is therefore omitted in normal XML export. JSON retains the complete parser data. Export status and notes are optional model fields populated by the XML exporter; ordinary JSON inspection does not add them.

Project frame rate is read exclusively from the `Contents` header as a rational value with denominator 1000 (for example, 59940/1000 fps). Header timecodes use the rounded nominal frame count. The internal `.VSP` path supplies the project name when available; `source.fileName` still identifies the input file. Audio packet rates never determine the project frame rate.

Audio descriptors are read relative to length-prefixed ASCII Windows source paths. Plausible descriptors supply sample rate, channels, bits per sample, block alignment and decoded `pcmByteRate`. The compressed source `bitRate` remains unknown (`null` in an available audio descriptor); no bitrate is guessed or queried with ffprobe. A source can contain both video and audio.

The XML structure follows Apple's [FCPXML 1.7 DTD](https://developer.apple.com/library/archive/documentation/Miscellaneous/Conceptual/LegacyDTDsFinalCutPro/FCPXMLDTDv1.7/FCPXMLDTDv1.7.html). Picture dimensions are read from the VSP header and can also be supplied as project `width` and `height` in JSON. Missing dimensions produce a warning. Audio descriptors are retained in JSON; the XML exporter does not add their channel/sample-rate attributes. Import compatibility must be checked in the target NLE with the actual source media. Effects, transitions, and audio/video links are not reconstructed.

## Layout

```text
cmd/vsp2xml/        CLI entry point
internal/cfb/       Minimal OLE/CFB reader
internal/project/   Versioned generic JSON model
internal/vsp/       VSP header, video and candidate audio parser
internal/export/    Generic JSON and FCPXML writers
.vscode/            VS Code launch configuration
```

The supplied VSP files are used for manual inspection. No automated test cases are included.

## License

MIT

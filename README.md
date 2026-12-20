# vsp2xml

Convert VideoStudio (`.vsp`) and Premiere Elements (`.prel`) projects to FCPXML for DaVinci Resolve. The Windows desktop app guides you through locating media and exporting a timeline. The CLI also exports generic JSON for inspection and reuse.

Both interfaces use the same conversion pipeline. A format-specific parser reads the project into a shared Go model (`project.Document`). The exporters use that model to write FCPXML or JSON. Loading a saved JSON document skips the original parser.

The converter writes edit decisions and media references. It leaves the original project and media untouched during conversion and does no transcoding.

## Windows downloads

Download and extract the Windows AMD64 ZIP you need from [GitHub Releases](https://github.com/archeopternix/vsp2xml_converter/releases).

- `vsp2xml-gui_<tag>_windows_amd64.zip` contains the desktop app (`vsp2xml-gui.exe`).
- `vsp2xml_<tag>_windows_amd64.zip` contains the command-line tool (`vsp2xml.exe`). Run `.\vsp2xml.exe version` to see the release tag.

Each release includes `checksums.txt` with SHA-256 hashes for both archives.

## Graphical user interface (GUI)

Launch `vsp2xml-gui.exe` and follow the four steps below. See [Requirements and dependencies](#requirements-and-dependencies) to build the app.

### 1. Select a project

Drop a `.vsp`, `.prel` or exported `.json` file onto the window, or select **Browse**. Check the clip and media counts. If warnings appear, select **Review** before choosing **Next**.

![Project selection with clip counts and a warning to review](img/FCL1.png)

### 2. Choose the output location

Keep the project directory or select **Choose another directory**. Edit the output filename if needed, then select **Next**.

![Output directory and FCPXML filename](img/FCL2.png)

### 3. Check media references

Leave both fields empty to keep the video filenames. To reference existing replacement videos, enter a suffix, a new extension or both. For example, `_enhanced` and `mp4` change the reference from `test.avi` to `test_enhanced.mp4`. Clip and asset names stay the same.

Review the first three paths or select **Show all**. Select **Check files** to verify the proposed references.

![Media preview showing the suffix, extension and verification status](img/FCL3.png)

When a file is missing, select its replacement. The app also checks that folder for other missing files. You can cancel and use **Locate** later.

![File picker for locating a missing replacement video](img/FCL4.png)

The app advances automatically when all files are verified. To skip the remaining checks, select **Next** and **Continue anyway**. Unverified media may appear offline in Resolve.

### 4. Export the timeline

Check the destination and file counts, then select **Write FCPXML**. The app asks before overwriting an existing file. It logs unverified paths beside the output or in the user cache under `vsp2xml/logs`.

![Export summary with one missing file and the Write FCPXML button](img/FCL5.png)

Import the FCPXML into Resolve and check the cuts, audio and media links against the original project. File verification checks availability only.

## Command-line interface (CLI)

Use `vsp2xml` to inspect a project, save an intermediate JSON document or automate FCPXML exports. Without an output option, the CLI prints JSON to standard output. See [CLI usage](#cli-usage) for commands and media path rules.

## Input formats

### VideoStudio (.vsp)

The reader opens the OLE/CFB `Contents` stream and selects a parser by the stored project version. Unsupported versions and ambiguous layouts produce errors. The parser never retries a failed project under another version.

| Stored version | Supported edits and known limits |
| --- | --- |
| `V25.00` | Main video, two overlay tracks, gaps, voice and music edits. Recognized titles, the observed DeShAkE effect and keyframe automation are omitted from XML. The supported BWOUT transition becomes a cut. |
| `9.00` | Video, voice and music cuts with Windows-1252 paths. Overlay images, titles and observed color adjustments are retained as raw data and omitted from XML. Transitions are unsupported. |
| `6.01` | Legacy video and audio cuts and observed BMP stills. Titles are omitted from XML. Recognized BOARD and PUSH transitions become cuts. Timing is inferred from stored ranges and adjacent edits. |

For supported transition overlaps, the converter trims half the overlap from the outgoing clip and the remainder from the incoming clip. JSON retains the adjusted cuts and original timing metadata. Review these cuts after import.

Support is based on the [sample projects](internal/vsp/testdata/) and [documented VSP layouts](docs/VSP_Documentation.md). Legacy camera clips assume source audio. Check duration warnings carefully. For example, the frame rate and edit positions in `2022 Ostern Ingolstadt.VSP` disagree, so its exported timing is unverified.

### Premiere Elements (.prel)

The parser reads plain UTF-8 `PremiereData` XML containing one sequence. It follows object references to recover video and audio edits, mute states, source timecodes, media formats and pixel aspect ratios. Compressed containers and multiple sequences are unsupported.

The [sample project](internal/vsp/testdata/Test.prel) uses these XML serialization versions. They are independent of Premiere Elements release numbers.

| XML object | Observed version |
| --- | --- |
| PremiereData | 3 |
| Project | 20 |
| Sequence | 9 |

Other recognized object versions trigger `W_PREL_VERSION`. The reader tries the common fields and fails if required structure is missing. Embedded titles and unsupported retimed clips leave gaps. Effects, motion, opacity, gain, automation, transitions and nested sequences are not reconstructed.

### Saved JSON

Both interfaces can reopen a project document exported by vsp2xml. This lets you inspect the parsed edits and generate FCPXML later without reading the original project again.

## Output formats

### FCPXML

Both `.fcpxml` and `.xml` produce FCPXML 1.7. The exporter uses rational seconds to preserve edit points and timeline gaps.

- **VSP** uses frame timing. The first video track forms the primary storyline. Overlays and soundtracks use connected lanes. Available video source audio is enabled once, regardless of `audioEnabled`. Separate camera-audio records are skipped to avoid duplication.
- **PREL** uses exact Adobe ticks, including subframe audio. Matching video and audio edits with the same media, ranges and mute state can share one clip. Stored links take priority. Independent edits remain separate. On the same lane, overlaps of up to five frames may shorten the earlier clip with a warning. Larger overlaps use separate lanes.

Review export warnings for omitted edits and check playback with the original media in Resolve. Track placement and playback have not been verified for every sample.

### JSON

The CLI exports the shared project model with project settings, media paths, track assignments, source ranges, timeline positions, raw parser data and warnings. JSON preserves details that FCPXML may omit.

VSP timings use frames. PREL documents also store a `timeScale` of 254,016,000,000 ticks per second. Exact tick fields take precedence over approximate frame fields during re-export.

## Requirements and dependencies

- Building from source requires Go 1.27.3 or newer.
- The CLI and conversion packages use the Go standard library. The compiled CLI runs without Go installed.
- The Windows GUI uses `github.com/archeopternix/goyui` v0.1.1 and the dependencies listed in [go.mod](go.mod).

Build from the repository root in PowerShell.

```powershell
go build -o bin/vsp2xml.exe ./cmd/vsp2xml
go build -ldflags "-H windowsgui" -o bin/vsp2xml-gui.exe ./cmd/vsp2xml-gui
.\bin\vsp2xml-gui.exe
```

The Windows AMD64 icon resource is included. After changing [the logo](img/vsp2xml_logo.png), run `go generate ./cmd/vsp2xml-gui` before rebuilding the GUI.

## Project layout

| Path | Purpose |
| --- | --- |
| `cmd/vsp2xml/` | CLI entry point and argument handling |
| `cmd/vsp2xml-gui/` | Desktop wizard and Windows resources |
| `internal/app/` | Shared project loading, media handling and output preparation |
| `internal/cfb/` | OLE/CFB container reader |
| `internal/vsp/` | Version-specific VideoStudio parsers and sample projects |
| `internal/prel/` | Premiere Elements XML parser |
| `internal/project/` | Shared project model and timing |
| `internal/export/` | FCPXML and JSON writers |
| `img/` | Application logo, toolbar icons and screenshots |
| `docs/` | [Application internals and test coverage](docs/Application.md) and [VSP binary format](docs/VSP_Documentation.md) |

## CLI usage

```text
vsp2xml version
vsp2xml INPUT [-o json|fcpxml|FILENAME] [--media-dir DIR] [--strict]
```

| Option | Behavior |
| --- | --- |
| No `-o` | Print JSON to standard output without creating a file. |
| `-o json` or `-o fcpxml` | Replace the input extension with the requested format. |
| `-o FILENAME` | Select the format by extension (`.json`, `.xml` or `.fcpxml`). |
| `--media-dir DIR` | Recursively search for missing media by filename and record matches in JSON. |
| `--strict` | Reject uncertain or unsupported XML clips and PREL version or fidelity warnings. Some known VSP omissions, including recognized titles and effects, still produce warnings. |

**Output location matters.** The CLI always writes beside the input and ignores directory components in `-o`. It refuses to overwrite the input itself. CLI FCPXML references media by filename in the output directory, even when JSON contains a different resolved path. Use the GUI to locate media elsewhere.

For JSON, an existing original path takes priority. Otherwise, `--media-dir` must find exactly one case-insensitive filename match including the extension. Missing or ambiguous matches produce warnings. JSON keeps `originalPath` and records successful matches in `resolvedPath`.

### Examples

Run these commands from the repository root after building the CLI.

```powershell
.\bin\vsp2xml.exe version

# Inspect a project without writing a file
.\bin\vsp2xml.exe .\internal\vsp\testdata\Test1.VSP

# Save Test3.json, then export its timeline as edit.fcpxml
.\bin\vsp2xml.exe .\internal\vsp\testdata\Test3.VSP -o json
.\bin\vsp2xml.exe .\internal\vsp\testdata\Test3.json -o edit.fcpxml

# Convert a Premiere Elements project directly
.\bin\vsp2xml.exe .\internal\vsp\testdata\Test.prel -o fcpxml

# Search a media folder when saving JSON
.\bin\vsp2xml.exe .\internal\vsp\testdata\Test.prel --media-dir 'X:\Video' -o media.json

# Reject uncertain clips before writing XML
.\bin\vsp2xml.exe .\internal\vsp\testdata\Test4.VSP -o Test4.xml --strict
```

## License

[MIT License](LICENSE)

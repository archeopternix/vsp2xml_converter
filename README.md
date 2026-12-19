# vsp2xml

Convert VideoStudio `.VSP` and Premiere Elements `.prel` projects to FCPXML for DaVinci Resolve with the desktop app or CLI. The CLI also exports generic JSON.

## Supported projects

The CLI detects the stored version before parsing tracks and selects the corresponding `V25.00`, `9.00`, or `6.01` parser. Unsupported versions are reported with their version number. A parser error is returned directly; another version is never attempted. `GetVSPVersion(path)` returns the header version without a leading `V`.

V6.01 support is based on `Italien2003.VSP`: 25 fps, 720 × 576, 45 video clips and two audio clips sharing 43 media sources. Its compact records use full uint32 frame slots, a source path at record offset `0x94`, and video/audio descriptor sizes of `0x20`/`0x2E` bytes after the path. Five counted groups begin at `0x545` and follow directly without V9's transition footers. Title records use a uint32 payload length at `0x94`, followed by the payload and a four-byte tail; they are preserved as raw data and omitted from XML with a warning. Windows-1252 media paths and audio descriptors are read using the shared legacy helpers. Camera clips assume source audio. Timing is inferred from stored ranges and contiguous edits; playback remains unverified. The sample's header duration is 6547 frames while its parsed media timeline ends at 6544, producing a duration warning without rescaling. The Canada2004 project additionally validates type-4 BMP stills with a `Windows Bitmap` descriptor; their cuts are retained without source audio. Its observed type-64 `BOARD.VFX` transition is retained as raw data and removed with `W_REMOVED_TRANSITION`, using the same overlap trimming as V25. FuerteHotel2005 additionally validates the same fixed-size transition layout for `PUSH.VFX`, which is removed using the same overlap trimming. Other V6 image descriptors, transition layouts and effects remain unsupported; the Italien2003 sample is retained in `internal/vsp/testdata/`.

V9 support is based on the previously analyzed `Marco_2006_BadKleinkirchheim.VSP`: 25 fps, 720 × 576, 9975 frames, 72 video clips and six audio clips across Video, Voice and Music tracks, sharing 75 media sources. It reads Windows-1252 paths, source ranges, timeline positions, audio descriptors and variable keyframe counts. Four observed `uvColAdj` prefixes are preserved as raw data; their effects are omitted from XML. Overlay images and titles are also preserved as opaque track data and omitted with warnings. Unknown effect layouts, transitions and ambiguous track boundaries are rejected. V9 video media assumes source audio is present, so XML includes one matching source-audio element per video clip. Camera-audio channels and sample rates remain unset because video source descriptors are not decoded. Keyframe automation is not reconstructed. Regenerate older V9 JSON from VSP to obtain the source-audio flag. Accurate playback and import still require checking against the original media. Other V9 layouts are not yet validated. The V9 sample is retained in `internal/vsp/testdata/`; its layout and implementation assumptions are described in [section 9 of the format specification](docs/VSP_Documentation.md#9-vsp-900-separates-versionslayout).

## Premiere Elements projects

PREL support uses a separate XML parser; VSP parsing and frame-based export behavior are unchanged. It reads plain UTF-8 `PremiereData` XML containing exactly one sequence, follows object references through tracks and subclips, and retains independent video/audio edits, mute states, source timecodes, media formats and pixel aspect ratios. Audio/video link membership is retained in JSON; XML combines matching video/audio pairs as described below and preserves other edits separately.

The observed layout in `internal/vsp/testdata/Test.prel` has `PremiereData` version 3, Project version 20 and Sequence version 9. These are serialization versions, not Premiere Elements release numbers. Other versions use the common structural reader with `W_PREL_VERSION`; missing required structure fails instead of guessing. Additional releases are not yet validated. Compressed containers and multiple sequences are unsupported.

PREL JSON adds `source.format`, `source.version`, `timeScale`, `project.durationTicks`, clip `timing`, and media `startTicks`/`durationTicks`. Timing uses integer Adobe ticks at 254016000000 ticks per second; the exporter writes exact rational seconds, including subframe audio. The existing frame fields are whole-frame approximations for PREL; exact tick fields take precedence during XML export and JSON round trips. Optional additions are omitted for VSP documents.

`Test.prel` produces 155 media entries, twelve tracks and 358 timeline items at 25 fps, 1440 × 1080 with 4:3 pixel aspect ratio. Its timeline ends at 20318 frames (812.72 seconds). Normal FCPXML export includes 169 combined video/audio pairs, two separate video edits and 15 separate audio edits; two embedded titles and one retimed video are omitted with warnings while their timeline space is retained. Effects, motion, opacity, gain, automation, transitions and nested sequences are not reconstructed. Component-chain omissions are reported conservatively, including chains that may contain default settings. `--strict` rejects PREL version and fidelity warnings as well as unsupported clips. Resolve import and playback with the original media remain unverified.

```powershell
bin/vsp2xml.exe internal/vsp/testdata/Test.prel -o fcpxml
bin/vsp2xml.exe internal/vsp/testdata/Test.prel -o json --media-dir X:\Video
```

## Parsed data and limitations

The parser reads the OLE/CFB `Contents` stream and produces a generic JSON document containing:

- VSP version and project duration,
- project frame rate, picture dimensions and internal project name,
- source media paths, stored video metadata and available decoded audio metadata,
- source in, source out, and duration in frames,
- timeline positions,
- raw timing-field metadata,
- parser warnings.

The parser targets the `V25.00` layout documented in [VSP_Documentation.md](docs/VSP_Documentation.md) using the original 34 supplied projects and the additional `2022 Ostern Ingolstadt.VSP` project. It follows the 61 stored track groups and their clip counts, including empty groups. Each counted video or audio record supplies its own source path, source range and absolute timeline position. Before camera-audio derivation, only occupied supported groups appear in JSON tracks, with their stored names and separate track indices; numeric VSP group and clip-track codes are retained in raw fields. Repeated source paths share a media entry. Empty projects have empty media, track and clip arrays.

The supported cuts include multiple clips on one track, gaps, two overlay tracks, language and Music1 audio, independently moved separated audio, and removal of a middle video clip. Video record lengths depend on path length; audio record lengths also depend on their stored 68-byte entry count. Record traversal retains only the counted records. Effects, speed changes and audio/video link reconstruction remain outside the supported scope. Supported transitions are removed as described below. Enhanced-media replacement and additional VSP layouts are planned for later phases.

The observed single `DeShAkE` prefix variant in the Ingolstadt project is supported for reading cuts; its full prefix is preserved as base64 in `clip.rawFields.effectPrefixRaw`. The effect is omitted from XML with `W_UNEXPORTED_EFFECT`, while the underlying media clip and its timing are retained. Populated title groups are preserved as opaque base64 data in `raw.unsupportedTrackGroups` when a unique matching footer and the following group can be identified. Their title contents are omitted from XML with `W_UNSUPPORTED_TRACK_GROUP`, without shifting later clips. These intentional effect and title omissions are allowed under `--strict`, including when exporting from JSON; warnings remain on stderr and in the XML sequence note. Missing or ambiguous boundaries remain errors. Other effect layouts are not covered by this variant.

The Ingolstadt project yields 14 video clips and four music clips, sharing ten media sources. Its header specifies 59.999 fps and timecode `00:01:20:10` (4810 nominal frames), but stored cut positions end at 2410. Their timebase is unresolved: JSON retains both values with `W_DURATION_MISMATCH`, and XML still uses the header rate. Consequently this project's XML timing is not yet validated; it must not be treated as a faithful timeline conversion.

V25 video records with two or three 68-byte keyframe entries are supported. Three-entry records retain their keyframe data in JSON and report `W_UNEXPORTED_KEYFRAMES`; XML preserves the cuts but omits keyframe automation. Other entry counts remain unsupported.

The observed V25 type-64 `BWOUT.VFX` transition layout is removed with `W_REMOVED_TRANSITION`. When its timing matches an overlap between adjacent videos, half the overlap is trimmed from the outgoing video's end and the remainder from the incoming video's start (the incoming video loses the extra frame for odd overlaps). Source ranges and generated camera audio follow these trims; independent audio, gaps, later clip positions and project duration are preserved. Transition payloads remain in `raw.removedTransitions`, and adjusted clips retain `rawFields.originalFramesBeforeTransitionRemoval`. Unknown transition layouts, mismatched overlaps and trims that would consume an entire clip are rejected. JSON stores the adjusted cuts, so subsequent XML conversion does not trim them again. These cuts are intended for manual adjustment and review.

In `2014 Halloween.VSP`, the 30-frame overlap becomes a cut at frame 568 after trimming 15 frames from each video. Normal XML export still omits clip 2 because its 196-frame source range exceeds its stored 195-frame media duration; `--strict` rejects that separate inconsistency.

## Requirements

- Go 1.27.3 or newer

## Desktop app (Windows)

This checkout uses the sibling `../goyui` module for the updated desktop controls.

```powershell
go build -ldflags "-H windowsgui" -o bin/vsp2xml-gui.exe ./cmd/vsp2xml-gui
.\bin\vsp2xml-gui.exe
```

1. Browse for or drop a `.vsp`, `.prel` or `.json` project. Select **Review** to inspect project warnings.
2. Keep the project directory or choose another output directory and edit the FCPXML filename.
3. Optionally enter a video filename suffix and extension. The preview shows the first three paths. Use **Show all** for the full list. For example, `_addon` and `mov` turn `test.avi` into `test_addon.mov`. Choose **Check files** to verify paths in export order. At the first missing file, choose its replacement or cancel and use **Locate** later. The app keeps the exact selection, tries its directory for missing siblings and resumes checking. File dialogs start in the selected output directory.
4. When all files are verified, the app advances to Export automatically. To skip remaining checks, choose **Next** and **Continue anyway**. Unverified paths may appear offline in Resolve.
5. Select **Write FCPXML** to generate the file. The app asks before replacing an existing file and logs unverified paths beside the output or under the user cache in `vsp2xml/logs`. Choose **Exit** after a successful export.

The app uses the parsed project to identify unique media paths that will appear in FCPXML resource `src` attributes. Filename changes affect only those references. Asset and clip names stay unchanged. The app does not transcode media or verify playback compatibility.

## CLI usage

```bash
go run ./cmd/vsp2xml ./internal/vsp/testdata/Test1.VSP -o Test1.json
```

Or build a binary:

```bash
go build -o bin/vsp2xml ./cmd/vsp2xml
bin/vsp2xml ./internal/vsp/testdata/Test1.VSP -o Test1.json
```

In VS Code, press **Ctrl+Shift+B** to run the default **Build Windows EXE** task.
It creates `bin/vsp2xml.exe`. On Windows, you can also build and run it in PowerShell:

```powershell
go build -o bin/vsp2xml.exe ./cmd/vsp2xml
.\bin\vsp2xml.exe version
```

## Deployment (Windows)

Run the PowerShell script to build a stripped executable into `bin`, or specify a destination folder:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\deploy.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\deploy.ps1 -Destination 'C:\Tools\vsp2xml'
```

The script requires Go 1.27.3 or newer and works from any working directory. Relative destinations are resolved from the current working directory. An existing `vsp2xml.exe` in the destination is replaced. Copy the executable to another Windows machine to run it without installing Go.

## GitHub releases

Push a version tag in the form `vX.Y.Z` from the commit you want to release.

```powershell
git tag v1.0.0
git push origin v1.0.0
```

The [Go release workflow](https://github.com/archeopternix/go-build-workflows) runs `go vet` and the existing tests, then builds the Windows AMD64 CLI and publishes a GitHub Release with a ZIP containing `vsp2xml.exe` and a separate SHA-256 `checksums.txt` file.

## Conversion options

Without `-o`, inspect the input and print JSON to stdout:

```bash
go run ./cmd/vsp2xml ./internal/vsp/testdata/Test1.VSP
```

If the media path saved in the VSP file is unavailable, search another directory by media file name:

```bash
go run ./cmd/vsp2xml ./internal/vsp/testdata/Test1.VSP --media-dir /path/to/media -o Test1.json
```

The JSON keeps `originalPath` and adds `resolvedPath` when the file is found. When `--media-dir` is supplied, missing or ambiguous matches produce a warning. An existing original path takes precedence; otherwise the directory is searched recursively for exactly one case-insensitive full filename match, including its extension. Without `--media-dir`, unavailable original paths remain unchanged without a missing-file warning. These resolved locations are retained for JSON output; XML output uses the directory rule below.

`-o` accepts a filename or the shorthand `json` / `fcpxml`, ignoring case. Shorthand replaces the input's final extension (for example, `holiday.VSP -o fcpxml` produces `holiday.fcpxml`). A supplied filename is used as given; its extension selects the exporter: `.json` writes generic JSON; `.xml` and `.fcpxml` write FCPXML 1.7. Other extensions are rejected.

Output files are always written in the input file's directory, even when the current working directory differs. Directory components in an output path are ignored; only its filename is used. Without `-o`, JSON analysis is printed to stdout and no output file is created. Input may be `.VSP`, `.prel` or a previously exported `.json` document. Replacing the input itself, including through a hard link or symlink, is rejected:

CLI XML exports reference all media directly in the absolute output directory, using each media filename and extension. This overrides stored directories and `--media-dir` search results for XML references. Files are not moved, copied or checked for existence there. Original paths remain unchanged in JSON output. File URLs retain URL encoding, including `%20` for spaces.

```bash
bin/vsp2xml ./internal/vsp/testdata/Test3.VSP -o json       # writes ./internal/vsp/testdata/Test3.json
bin/vsp2xml ./internal/vsp/testdata/Test3.json -o fcpxml   # writes ./internal/vsp/testdata/Test3.fcpxml
bin/vsp2xml ./internal/vsp/testdata/Test3.VSP -o edit.xml  # writes ./internal/vsp/testdata/edit.xml
```

For VSP inputs, XML exports video clips with source audio enabled and separate soundtracks, preserves integer-frame edit points as rational seconds, and uses resolved paths when available. Separate camera-audio records are intentionally omitted, including under `--strict`, because video source audio is already included. Timeline gaps are retained; overlapping clips on the same track are unsupported. Unconfirmed or unsupported clips are omitted with warnings on stderr and in the XML sequence note. `--strict` rejects those clips before writing the output:

```bash
bin/vsp2xml ./internal/vsp/testdata/Test4.VSP -o Test4.xml --strict
```

## JSON model and timing

JSON retains the complete parser data, including audio timing and track assignments. Export status and notes are optional model fields populated by the XML exporter; ordinary JSON inspection does not add them.

The current model is defined in [internal/project/model.go](internal/project/model.go). Its top-level fields are `schemaVersion` (currently `"1.0"`), `source`, `project`, `media`, `tracks`, `clips`, and optional `raw`, `warnings`, and `errors`. Diagnostics are top-level arrays of `{code, message, severity}`; there is no nested `diagnostics` or `tool` object. Media and clip IDs connect records; track indices connect clips to tracks. Empty media, track and clip collections are arrays.

Each clip stores its timing in `frames`: `duration`, `sourceIn`, `sourceOut`, `timelineIn`, and `timelineOut`, all in the project's frame timebase. This replaces the former flat clip timing fields (`durationFrames`, `sourceInFrames`, `sourceOutFrames`, `timelineInFrames`, `timelineOutFrames`). Regenerate older JSON from VSP before converting it to FCPXML; the flat clip fields are no longer read. Project `durationFrames` and media `originalDurationFrames` remain unchanged. Out points are exclusive: `sourceOut = sourceIn + duration` and `timelineOut = timelineIn + duration`.

For V25, video source audio channels, sample rate and sample size are read from the video descriptor at path-end offsets `0x21C`, `0x220` and `0x21E`; their interpretation is strongly inferred from the supplied AVI/MP4 records. The JSON audio descriptor reports the corresponding decoded PCM block alignment and byte rate, not a compressed bitrate. Videos with enabled source audio receive derived audio clips on a dedicated audio track per video track. Each derived clip uses the video's media, source range and timeline position; `derivedFromClipId` identifies its originating video. Each camera-audio track follows its video track, with sequential track indices and matching clip references. Each derived audio clip immediately follows its video clip; existing clip IDs are preserved. Ingolstadt uses `Video` index `1`, `Video Audio` index `2`, and `Musik1` index `3`. Muted videos and clips with matching detached audio do not generate additional audio clips. Older JSON input is expanded in the same way when converted through the CLI.

The separated-audio samples `Test0901`–`Test0903` infer `clip.audioEnabled: false` for a video in stored mode 9 only when exactly one video and one audio clip share its media and source range. The detached audio keeps its own timeline position, including the move to frame 48 in `Test0902`/`Test0903`. Mode 9 alone does not disable audio on overlays or other clips. Separation after independently trimming either source range, ambiguous pairings, and separation with the audio record deleted remain unresolved. Regenerate older JSON exports from VSP to obtain the new source audio metadata and clip state.

Project frame rate is read exclusively from the `Contents` header as a rational value with denominator 1000 (for example, 59940/1000 fps). Header timecodes accept both `HH:MM:SS:FF` and `HH:MM:SS.FF` and use the rounded nominal frame count. The saved header duration is retained separately from `raw.timelineEndFrames`; discrepancies produce a warning. The internal `.VSP` path supplies the project name when available; `source.fileName` still identifies the input file. Audio packet rates never determine the project frame rate. For example, `AudioM4A.VSP` and `AudioMP3.VSP` both store 29.970 project fps; audio packet rates near 43.066 and 38.281 are independent of that value. `AudioMP3.VSP` retains its internal project name `AudioMP4.VSP`.

For V25, stored video metadata is available as optional `media.video`: `frameRate`, `width`, `height` and descriptor `frameCount`. Their source interpretation is strongly inferred in the format specification. This descriptor count remains separate from `originalDurationFrames`, which uses the clip-head length in the cut timebase. Source FPS never replaces project FPS. A universal conversion between native source counts, cut timing and header duration is unresolved; the exporter continues to use the project rate.

Audio descriptors are read relative to length-prefixed Windows source paths (ASCII in the V25 corpus, Windows-1252 for V9 media paths). Plausible descriptors supply sample rate, channels, bits per sample, block alignment and decoded `pcmByteRate`. The compressed source `bitRate` remains unknown (`null` in an available audio descriptor); no bitrate is inferred from a filename, a PCM rate or an unidentified numeric field, and ffprobe is not invoked. Codec IDs and audio packet rates are not exposed as decoded model fields. A source can contain both video and audio.

## FCPXML export

PREL export combines matching video and audio edits into one `asset-clip` with `srcEnable="all"`, including source audio once. Pairs must use the same media, exact source and timeline ranges, and effective mute state. Stored links take precedence; when neither edit has links, a unique matching pair is inferred. Moved, differently trimmed, ambiguously matched or differently muted edits remain separate. Combined audio keeps its role and is marked exported in the model, with an export note identifying its video clip. Resolve linking and playback still require an import check with the actual media.

PREL export uses a sequence-length gap as a shared timeline anchor. Video clips connect directly to it on positive lanes, preserving video track order and combined camera audio. Each soundtrack edit from audio-only media connects directly to the same anchor as an individual `asset-clip` with `srcEnable="audio"`, using a consistent lane per source audio track. Timeline offsets preserve gaps between edits, source trims, roles and mute states. Music is never nested inside individual video clips or grouped into connected storylines: the observed Resolve round trip retained only the first music edit of each grouped storyline. Independent camera-audio edits connect directly to the shared anchor on separate audio lanes. Resolve track placement and retention of all music edits still require an import check.

PREL overlap correction shortens the earlier clip's end only for overlaps of at most five project frames on the same output lane. Source-out and timeline-out are adjusted together, and `W_TRIMMED_OVERLAP` reports each trim. An overlap that would consume an entire clip is preserved instead. Larger overlaps retain their full durations on separate lanes. Music and camera audio are assigned distinct lanes when they share a source track; music also avoids the implicit camera-audio lane. These adjustments affect XML export only; JSON retains the original timing. Resolve import must still be checked with the original media.

VSP FCPXML exports each video clip as a `clip` containing a `video` element and, when available, one source `audio` element with `lane="-1"`. This keeps consecutive source audio clips on the same lane without also including implicit asset-clip audio. The first video track occupies the primary storyline, with gaps between clips and through the project end. Overlay tracks use positive lanes connected to the primary clips or gaps, preserving their timeline positions. Soundtracks from audio-only media are exported as standalone named clips in connected storylines, starting at `lane="-2"` (Audio 2), with additional soundtrack tracks on `-3`, `-4`, and so on. Their source ranges and timeline positions are preserved, including audio that continues beyond the video. Source audio is enabled regardless of the JSON `audioEnabled` value. Separate camera-audio records are omitted to avoid duplicating the video source audio. Actual Resolve track placement and playback still require an import check.

JSON retains `clip.audioEnabled` and `clip.audioRole` for audio state and role information. The XML exporter ignores these fields, enables available video source audio, and assigns soundtracks the music role. Automatic VSP mute detection remains unresolved because no muted sample is supplied.

The XML structure follows Apple's [FCPXML 1.7 DTD](https://developer.apple.com/library/archive/documentation/Miscellaneous/Conceptual/LegacyDTDsFinalCutPro/FCPXMLDTDv1.7/FCPXMLDTDv1.7.html). Picture dimensions are read from the VSP header and can also be supplied as project `width` and `height` in JSON. Missing dimensions produce a warning. Available audio descriptors supply asset channel and sample-rate attributes. Import compatibility must be checked in the target NLE with the actual source media. Effects and transitions are not reconstructed; general link groups beyond matching PREL video/audio pairs are not reconstructed.

## Architecture and validation

The pipeline uses only the Go standard library:

```text
VSP -> OLE/CFB Contents -> version-specific parser -> project.Document -> JSON / FCPXML
JSON -------------------------------------------> project.Document -> FCPXML
```

`version.go` detects the version and dispatches using one loaded Contents stream. Each supported layout lives in `parser_v6.go`, `parser_v9.go`, or `parser_v25.go`; these files retain their header validation, counted record traversal, track boundaries, and timeline interpretation. Media references, tracks, and cuts are collected during record traversal. `parser.go` shares file loading, document and media construction, frame ranges, duration warnings, and legacy text/audio decoding. `ParseFile` remains the V25-only entry point. V25 derives camera audio before returning; V6/V9 leave that step to the caller, and the CLI applies it idempotently.

Generic JSON is the inspection and interchange boundary between parsing and export. Direct VSP-to-XML conversion uses the same in-memory model without writing an intermediate JSON file. The XML exporter consumes model fields and never reads binary VSP offsets. JSON preserves decoded values and selected raw fields or opaque payloads; it is not a lossless copy of the entire VSP. CMX3600 EDL output is outside the project scope.

The parsers validate the supported record layouts and boundaries before returning a document. V25 keeps both 24-bit timing values and full 32-bit slots; a nonzero upper byte produces `W_UNKNOWN_TIMING_WIDTH` and candidate confidence. V9 reads full 32-bit values with a strongly inferred timing interpretation. A header/timeline mismatch produces `W_DURATION_MISMATCH` without automatic rescaling.

The XML exporter requires schema `1.0`, no document errors, a positive project rate and duration, valid unique media IDs and track indices, and representable frame ranges. Exported clips must have verified confidence, matching media streams and tracks, and consistent source/timeline bounds. VSP rejects overlaps on the same track; PREL handles them using the five-frame rule above. Unsupported clips produce `W_UNEXPORTED_CLIP`; `--strict` makes these failures fatal. Intentional camera-audio omissions, preserved effects/titles, media-search warnings and header-duration warnings do not themselves fail strict mode. Strict mode does not certify timing or NLE compatibility.

Warnings are printed on stderr; JSON stores them in `warnings`, and FCPXML includes them in a sequence note. XML export also populates the in-memory clip fields `exported` and `exportNotes`. The CLI writes only the selected format, so obtaining an export-status JSON report in addition to XML is not currently supported. Encoding and validation finish before an output file is opened.

## Planned enhanced-media replacement

Enhanced-media replacement is available in the GUI only. `--media-dir` only relocates the same filename; it does not select an enhanced `.mov`, inspect media, or verify compatibility. There are no `inspect`, `convert`, `export`, or `verify` subcommands, mapping-file options, preferred-extension options, FPS-verification options, or duration-tolerance options.

The retained design goals for a future replacement feature are:

- Resolve explicit mappings first, then conservative base-name matches with preferred `.mov` candidates; report ambiguities and every replacement decision in JSON.
- Probe actual source and replacement metadata, potentially with ffprobe. Compare rational frame rates, temporal origin and required source coverage before reusing frame positions; equal FPS alone does not establish equivalent timing.
- Keep source in/out, duration and timeline in/out unchanged for compatible replacements. Record duration differences and coverage separately, with a configurable tolerance proposed at five frames; the exact treatment of unavailable source frames still needs to be specified.
- Report probe failures and unavailable metadata, and account for variable frame rate, timecode/start offsets and dropped frames before claiming a faithful relink.

Further work includes additional VSP layouts, explicit audio/video links, mute detection, unresolved timebases and import checks with original media. The former implementation concept and audio/FPS delta document have been consolidated here, in the format specification and in comments beside the implementation. Historical model sketches, CLI proposals and test instructions are superseded by the current code and this README.

## Layout

```text
cmd/vsp2xml/        CLI entry point
internal/cfb/       Minimal OLE/CFB reader
internal/project/   Versioned generic JSON model
internal/vsp/       VSP header, track-group and clip parser
internal/prel/      Premiere Elements XML object-graph parser
internal/export/    Generic JSON and FCPXML writers
.vscode/            VS Code launch configuration
```

## Verification status

Run `go test ./...` for parser unit tests and named regression cases covering all 39 projects in `internal/vsp/testdata/`: two V6, one V9, and 36 V25 files. The named real-project cases include `V6/Italien2003`, `V6/Canada2004Images`, `V9/Marco2006BadKleinkirchheim`, `V25/2022OsternIngolstadt`, and `V25/2014Halloween`. Keep the original binary fixtures separate; a shared Go case table supplies expectations without combining or encoding the files.

The test-only factory in `internal/vsp/factory_test.go` builds version-specific Contents streams from project settings, track groups, media paths, and clip ranges. Add named scenarios in `parser_test.go`; use `layout_test.go` for version-specific boundaries and malformed records. Generated scenarios exercise exact timing, media deduplication, audio metadata, effects/keyframes, dispatch, and camera-audio derivation. Real projects additionally cover opaque titles/overlays and transition removal. Assertions pin supported behavior and selected observed regression values; generated bytes are not independent evidence of VideoStudio compatibility. Exporter validation, actual playback timing, and Resolve import remain separate work requiring the original media.

## License

MIT

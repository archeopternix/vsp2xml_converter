# vsp2xml

A small Go CLI for reading VideoStudio `.VSP` projects and exporting generic JSON or FCPXML.

The CLI detects the stored version before parsing tracks and selects either the existing `V25.00` parser or a separate `9.00` parser. Unsupported versions are reported with their version number. A parser error is returned directly; another version is never attempted. `GetVSPVersion(path)` returns the header version without a leading `V`.

V9 support is based on `Marco_2006_BadKleinkirchheim.VSP`: 25 fps, 720 × 576, 9975 frames, 72 video clips and six audio clips across Video, Voice and Music tracks, sharing 75 media sources. It reads Windows-1252 paths, source ranges, timeline positions, audio descriptors and variable keyframe counts. Four observed `uvColAdj` prefixes are preserved as raw data; their effects are omitted from XML. Overlay images and titles are also preserved as opaque track data and omitted with warnings. Unknown effect layouts, transitions and ambiguous track boundaries are rejected. V9 video media assumes source audio is present, so XML includes one matching source-audio element per video clip. Camera-audio channels and sample rates remain unset because video source descriptors are not decoded. Keyframe automation is not reconstructed. Regenerate older V9 JSON from VSP to obtain the source-audio flag. Accurate playback and import still require checking against the original media. Other V9 layouts are not yet validated.

The parser reads the OLE/CFB `Contents` stream and produces a generic JSON document containing:

- VSP version and project duration,
- project frame rate, picture dimensions and internal project name,
- source media paths, stored video metadata and available decoded audio metadata,
- source in, source out, and duration in frames,
- timeline positions,
- raw timing-field metadata,
- parser warnings.

The parser targets the `V25.00` layout documented in [VSP_Documentation.md](docs/VSP_Documentation.md) using the original 34 supplied projects and the additional `2022 Ostern Ingolstadt.VSP` project. It follows the 61 stored track groups and their clip counts, including empty groups. Each counted video or audio record supplies its own source path, source range and absolute timeline position. Only occupied supported groups appear in JSON tracks, with their stored names and separate track indices; numeric VSP group and clip-track codes are retained in raw fields. Repeated source paths share a media entry. Empty projects have empty media, track and clip arrays.

The supported cuts include multiple clips on one track, gaps, two overlay tracks, language and Music1 audio, independently moved separated audio, and removal of a middle video clip. Video record lengths depend on path length; audio record lengths also depend on their stored 68-byte entry count. Record traversal retains only the counted records. Effects, speed changes and audio/video link reconstruction remain outside the supported scope. Supported transitions are removed as described below. Enhanced-media replacement and additional VSP layouts are planned for later phases.

The observed single `DeShAkE` prefix variant in the Ingolstadt project is supported for reading cuts; its full prefix is preserved as base64 in `clip.rawFields.effectPrefixRaw`. The effect is omitted from XML with `W_UNEXPORTED_EFFECT`, while the underlying media clip and its timing are retained. Populated title groups are preserved as opaque base64 data in `raw.unsupportedTrackGroups` when a unique matching footer and the following group can be identified. Their title contents are omitted from XML with `W_UNSUPPORTED_TRACK_GROUP`, without shifting later clips. These intentional effect and title omissions are allowed under `--strict`, including when exporting from JSON; warnings remain on stderr and in the XML sequence note. Missing or ambiguous boundaries remain errors. Other effect layouts are not covered by this variant.

The Ingolstadt project yields 14 video clips and four music clips, sharing ten media sources. Its header specifies 59.999 fps and timecode `00:01:20:10` (4810 nominal frames), but stored cut positions end at 2410. Their timebase is unresolved: JSON retains both values with `W_DURATION_MISMATCH`, and XML still uses the header rate. Consequently this project's XML timing is not yet validated; it must not be treated as a faithful timeline conversion.

V25 video records with two or three 68-byte keyframe entries are supported. Three-entry records retain their keyframe data in JSON and report `W_UNEXPORTED_KEYFRAMES`; XML preserves the cuts but omits keyframe automation. Other entry counts remain unsupported.

The observed V25 type-64 `BWOUT.VFX` transition layout is removed with `W_REMOVED_TRANSITION`. When its timing matches an overlap between adjacent videos, half the overlap is trimmed from the outgoing video's end and the remainder from the incoming video's start (the incoming video loses the extra frame for odd overlaps). Source ranges and generated camera audio follow these trims; independent audio, gaps, later clip positions and project duration are preserved. Transition payloads remain in `raw.removedTransitions`, and adjusted clips retain `rawFields.originalFramesBeforeTransitionRemoval`. Unknown transition layouts, mismatched overlaps and trims that would consume an entire clip are rejected. JSON stores the adjusted cuts, so subsequent XML conversion does not trim them again. These cuts are intended for manual adjustment and review.

In `2014 Halloween.VSP`, the 30-frame overlap becomes a cut at frame 568 after trimming 15 frames from each video. Normal XML export still omits clip 2 because its 196-frame source range exceeds its stored 195-frame media duration; `--strict` rejects that separate inconsistency.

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

The script requires Go 1.27 or newer and works from any working directory. Relative destinations are resolved from the current working directory. An existing `vsp2xml.exe` in the destination is replaced. Copy the executable to another Windows machine to run it without installing Go.

## Conversion options

Without `-o`, inspect the input and print JSON to stdout:

```bash
go run ./cmd/vsp2xml ./test/Test1.VSP
```

If the media path saved in the VSP file is unavailable, search another directory by media file name:

```bash
go run ./cmd/vsp2xml ./test/Test1.VSP --media-dir /path/to/media -o Test1.json
```

The JSON keeps `originalPath` and adds `resolvedPath` when the file is found. Missing or ambiguous matches produce a warning.

`-o` accepts a filename or the shorthand `json` / `fcpxml`, ignoring case. Shorthand replaces the input's final extension (for example, `holiday.VSP -o fcpxml` produces `holiday.fcpxml`). A supplied filename is used as given; its extension selects the exporter: `.json` writes generic JSON; `.xml` and `.fcpxml` write FCPXML 1.7. Other extensions are rejected.

Output files are always written in the input file's directory, even when the current working directory differs. Directory components in an output path are ignored; only its filename is used. Without `-o`, JSON analysis is printed to stdout and no output file is created. Input may be `.VSP` or a previously exported `.json` document. Replacing the input itself, including through a hard link or symlink, is rejected:

```bash
bin/vsp2xml ./test/Test3.VSP -o json       # writes ./test/Test3.json
bin/vsp2xml ./test/Test3.json -o fcpxml   # writes ./test/Test3.fcpxml
bin/vsp2xml ./test/Test3.VSP -o edit.xml  # writes ./test/edit.xml
```

XML exports video clips with source audio enabled and separate soundtracks, preserves integer-frame edit points as rational seconds, and uses resolved paths when available. Separate camera-audio records are intentionally omitted, including under `--strict`, because video source audio is already included. Timeline gaps are retained; overlapping clips on the same track are unsupported. Unconfirmed or unsupported clips are omitted with warnings on stderr and in the XML sequence note. `--strict` rejects those clips before writing the output:

```bash
bin/vsp2xml ./test/Test4.VSP -o Test4.xml --strict
```

JSON retains the complete parser data, including audio timing and track assignments. Export status and notes are optional model fields populated by the XML exporter; ordinary JSON inspection does not add them.

Each clip stores its timing in `frames`: `duration`, `sourceIn`, `sourceOut`, `timelineIn`, and `timelineOut`, all in the project's frame timebase. This replaces the former flat clip timing fields (`durationFrames`, `sourceInFrames`, `sourceOutFrames`, `timelineInFrames`, `timelineOutFrames`). Regenerate older JSON from VSP before converting it to FCPXML; the flat clip fields are no longer read. Project `durationFrames` and media `originalDurationFrames` remain unchanged.

Video source audio channels, sample rate and sample size are read from the video descriptor at path-end offsets `0x21C`, `0x220` and `0x21E`; their interpretation is strongly inferred from the supplied AVI/MP4 records. The JSON audio descriptor reports the corresponding decoded PCM block alignment and byte rate, not a compressed bitrate. Videos with enabled source audio receive derived audio clips on a dedicated audio track per video track. Each derived clip uses the video's media, source range and timeline position; `derivedFromClipId` identifies its originating video. Each camera-audio track follows its video track, with sequential track indices and matching clip references. Each derived audio clip immediately follows its video clip; existing clip IDs are preserved. Ingolstadt uses `Video` index `1`, `Video Audio` index `2`, and `Musik1` index `3`. Muted videos and clips with matching detached audio do not generate additional audio clips. Older JSON input is expanded in the same way when converted through the CLI.

FCPXML exports each video clip as a `clip` containing a `video` element and, when available, one source `audio` element with `lane="-1"`. This keeps consecutive source audio clips on the same lane without also including implicit asset-clip audio. The first video track occupies the primary storyline, with gaps between clips and through the project end. Overlay tracks use positive lanes connected to the primary clips or gaps, preserving their timeline positions. Soundtracks from audio-only media are exported as standalone named clips in connected storylines, starting at `lane="-2"` (Audio 2), with additional soundtrack tracks on `-3`, `-4`, and so on. Their source ranges and timeline positions are preserved, including audio that continues beyond the video. Source audio is enabled regardless of the JSON `audioEnabled` value. Separate camera-audio records are omitted to avoid duplicating the video source audio. Actual Resolve track placement and playback still require an import check.

The separated-audio samples `Test0901`–`Test0903` infer `clip.audioEnabled: false` for a video in stored mode 9 only when exactly one video and one audio clip share its media and source range. The detached audio keeps its own timeline position, including the move to frame 48 in `Test0902`/`Test0903`. Mode 9 alone does not disable audio on overlays or other clips. Separation after independently trimming either source range, ambiguous pairings, and separation with the audio record deleted remain unresolved. Regenerate older JSON exports from VSP to obtain the new source audio metadata and clip state.

JSON retains `clip.audioEnabled` and `clip.audioRole` for audio state and role information. The XML exporter ignores these fields, enables available video source audio, and assigns soundtracks the music role. Automatic VSP mute detection remains unresolved because no muted sample is supplied.

Project frame rate is read exclusively from the `Contents` header as a rational value with denominator 1000 (for example, 59940/1000 fps). Header timecodes accept both `HH:MM:SS:FF` and `HH:MM:SS.FF` and use the rounded nominal frame count. The saved header duration is retained separately from `raw.timelineEndFrames`; discrepancies produce a warning. The internal `.VSP` path supplies the project name when available; `source.fileName` still identifies the input file. Audio packet rates never determine the project frame rate.

Stored video metadata is available as optional `media.video`: `frameRate`, `width`, `height` and descriptor `frameCount`. Their source interpretation is strongly inferred in the format specification. This descriptor count remains separate from `originalDurationFrames`, which uses the clip-head length in the cut timebase. Source FPS never replaces project FPS. A universal conversion between native source counts, cut timing and header duration is unresolved; the exporter continues to use the project rate.

Audio descriptors are read relative to length-prefixed ASCII Windows source paths. Plausible descriptors supply sample rate, channels, bits per sample, block alignment and decoded `pcmByteRate`. The compressed source `bitRate` remains unknown (`null` in an available audio descriptor); no bitrate is guessed or queried with ffprobe. A source can contain both video and audio.

The XML structure follows Apple's [FCPXML 1.7 DTD](https://developer.apple.com/library/archive/documentation/Miscellaneous/Conceptual/LegacyDTDsFinalCutPro/FCPXMLDTDv1.7/FCPXMLDTDv1.7.html). Picture dimensions are read from the VSP header and can also be supplied as project `width` and `height` in JSON. Missing dimensions produce a warning. Available audio descriptors supply asset channel and sample-rate attributes. Import compatibility must be checked in the target NLE with the actual source media. Effects, transitions, and explicit audio/video links are not reconstructed.

## Layout

```text
cmd/vsp2xml/        CLI entry point
internal/cfb/       Minimal OLE/CFB reader
internal/project/   Versioned generic JSON model
internal/vsp/       VSP header, track-group and clip parser
internal/export/    Generic JSON and FCPXML writers
.vscode/            VS Code launch configuration
```

Run `go test ./...` for regression tests covering all 35 supplied projects, the extended prefix and following clip positions, raw title preservation, rejection of damaged or ambiguous layouts, and XML omissions/strict mode. XML tests check structure and media/clip counts; they do not establish correct playback timing or Resolve import compatibility.

## License

MIT

# Implementation Concept: `vsp2xml` – Corel VideoStudio VSP to Generic JSON and XML

## 1. Objective

The goal is to build a cross-platform Go CLI that analyzes **Corel VideoStudio 2023 `.VSP` projects** and converts their edit decisions into a generic intermediate representation and, subsequently, into an XML target format suitable for DaVinci Resolve or another NLE.

The converter must preserve the information that matters for conforming the edit:

- source in-points,
- source out-points,
- clip duration,
- timeline positions,
- video and audio tracks,
- media paths and clip names,
- linked audio/video relationships,
- project and media metadata,
- parser diagnostics and unsupported data.

The first functional scope deliberately excludes the recreation of:

- effects,
- transitions,
- titles,
- fades,
- color corrections,
- motion and transform keyframes,
- audio plug-ins.

Those items may still be retained in the generic JSON as raw or unsupported information for debugging and future development, but they are not emitted into the first XML target format.

## 2. Updated Architecture Decision

The converter must use a **generic JSON representation as the canonical intermediate format**.

The pipeline is:

```text
Corel VSP
  -> OLE/CFB reader
  -> VSP parser
  -> normalized project model
  -> generic JSON document
  -> XML exporter
  -> target XML file
```

The JSON document is not merely a debug report. It is the complete, versioned representation of the parsed project and must contain all information available to the parser, including information that the current XML exporter does not use.

### 2.1 Why a generic JSON intermediate format is required

The JSON layer provides:

- a stable boundary between reverse engineering and export,
- reproducible parser tests,
- a debuggable representation of every parsed value,
- the possibility to add additional XML exporters later,
- preservation of unsupported VSP data,
- the ability to inspect media replacement decisions before XML generation.

The XML exporter must consume JSON or the equivalent in-memory model. It must not read VSP binary offsets directly.

### 2.2 Recommended project name

The original working name `vsp2edl` is no longer ideal because CMX3600 EDL output is explicitly out of scope. The recommended CLI name is:

```text
vsp2xml
```

An alias named `vsp2edl` may be retained temporarily for compatibility, but it should not produce CMX3600 EDL output.

## 3. Output Scope

### 3.1 Canonical output: generic JSON

The converter must be able to write the complete intermediate document:

```bash
vsp2xml inspect project.VSP \
  --json-out project.json
```

The JSON output must include:

- project metadata,
- frame rate,
- project duration,
- tracks,
- media assets,
- all clips,
- source and timeline timing,
- original and resolved media paths,
- enhanced-media matching results,
- raw parser fields,
- confidence levels,
- warnings and errors,
- unsupported or unexported project data.

### 3.2 XML output

The first target exporter is XML, preferably an XML dialect that can be imported into DaVinci Resolve, such as FCPXML where the target Resolve version supports it.

```bash
vsp2xml convert project.VSP \
  --format fcpxml \
  --output project.fcpxml
```

The XML output must contain only the subset required by the target format. Information that is not representable in the target XML remains available in the generic JSON.

### 3.3 Explicitly excluded output

No CMX3600 EDL exporter is planned for this implementation. The generic JSON is the replacement for a lossy EDL intermediate and is the authoritative debugging and interchange representation.

## 4. Time Model

All timing values must be stored internally as integer frame numbers.

```text
FrameNumber = signed 64-bit integer
FrameRate   = rational number { numerator, denominator }
```

The observed test projects use a 60 fps time base, but the parser must not hard-code 60 fps. The frame rate must be read from the VSP project metadata and stored in the JSON.

### 4.1 Why frames are the primary unit

- no rounding errors at edit points,
- exact mapping of the observed VSP fields,
- reliable calculation of source out-points,
- straightforward validation,
- direct preservation when original and enhanced media use the same frame rate.

Timecode strings and XML time values are generated only at export time.

### 4.2 Source and timeline calculations

For every clip:

```text
SourceOut   = SourceIn + Duration
TimelineOut = TimelineIn + Duration
```

The parser must preserve both the calculated values and, where available, the raw values found in the VSP record.

### 4.3 Frame-rate rule

If the original and enhanced media use the same frame rate and the same temporal basis, the edit points can be copied without conversion:

```text
same frame number = same temporal edit point
```

If the frame rates differ, a conversion would be required:

```text
targetFrame = round(sourceFrame * targetFPS / sourceFPS)
```

This can move edit points. Therefore, enhanced-media replacement must reject a frame-rate mismatch by default.

## 5. VSP Parsing

### 5.1 Container format

A `.VSP` file is an OLE/CFB compound document. The parser must read the `Contents` stream without modifying the original file.

```text
VSP file
  -> OLE/CFB directory
  -> Contents stream
  -> VSP header
  -> track and clip records
```

The OLE/CFB reader should use only the Go standard library in the first implementation unless a third-party dependency is justified later.

### 5.2 Parser layers

```text
internal/cfb
  Container reader and stream extraction

internal/vsp
  Header parsing, record detection, timing fields, track classification

internal/project
  Normalized project model and validation

internal/media
  Media probing, matching, replacement, and compatibility checks

internal/export
  Generic JSON writer and XML writer
```

### 5.3 Supported VSP version

The first implementation targets the VSP structure observed in the supplied test files:

```text
V25.00
```

The parser must detect the version and must not silently interpret unknown versions using the V25.00 layout.

Example:

```text
unsupported VSP version: V26.00
```

A future `--best-effort` mode may parse unknown versions with an explicit warning, but the default behavior should be safe and strict.

## 6. Video Cut-Point Detection

The controlled test projects identify the following fields in the relevant video record:

```text
record + 0x0AF3 = SourceIn
record + 0x0AF7 = original media/clip length
record + 0x0AFB = used clip duration
```

These values are 3-byte little-endian frame values.

```text
SourceIn  = readUInt24LE(record, 0x0AF3)
Duration  = readUInt24LE(record, 0x0AFB)
SourceOut = SourceIn + Duration
```

The VSP record also stores equivalent timing information at another location. The parser must compare duplicate values and record discrepancies as diagnostics.

### 6.1 Verified test values

| Project | Source In | Duration | Source Out |
|---|---:|---:|---:|
| Test1 – full video | 0 | 1111 | 1111 |
| Test2 – beginning trimmed | 638 | 473 | 1111 |
| Test3 – beginning and end trimmed | 638 | 300 | 938 |

At 60 fps:

```text
1111 frames = 00:00:18:31
473 frames  = 00:00:07:53
300 frames  = 00:00:05:00
```

These values must be represented in the generic JSON as frame values. Human-readable timecodes may be included as derived fields but must never replace the integer frame values.

## 7. Audio Cut-Point Detection

Test4 contains a separate audio item. An analogous audio record has been observed with the following candidate fields:

```text
audio record + 0x0B0B = SourceIn candidate
audio record + 0x0B0F = raw end/length candidate
audio record + 0x0B13 = Duration candidate
```

The exact meaning of the middle field must be confirmed with additional controlled audio projects. Until confirmed, the parser must preserve all raw candidates and expose the semantic confidence in JSON.

```go
type AudioTiming struct {
    SourceIn       Frame
    Duration       Frame
    SourceOut      Frame
    RawEndOrLength Frame
    EndMeaning     EndMeaning
    Confidence     Confidence
}
```

Possible semantic states:

```go
type EndMeaning string

const (
    EndUnknown       EndMeaning = "unknown"
    EndIsSourceOut   EndMeaning = "source_out"
    EndIsMediaLength EndMeaning = "media_length"
    EndIsClipLength  EndMeaning = "clip_duration"
)
```

In strict mode, unknown audio timing semantics must produce an error if the exporter cannot safely generate the required XML. In normal mode, the clip may be retained in JSON with a warning and omitted from XML if necessary.

## 8. Generic JSON Data Model

The JSON schema should be versioned independently from the XML exporter.

Recommended top-level structure:

```json
{
  "schemaVersion": "1.0",
  "tool": {
    "name": "vsp2xml",
    "version": "0.1.0"
  },
  "source": {},
  "project": {},
  "media": [],
  "tracks": [],
  "clips": [],
  "raw": {},
  "diagnostics": {
    "warnings": [],
    "errors": []
  }
}
```

### 8.1 Go model

```go
package project

type Frame int64

type Rational struct {
    Numerator   int64 `json:"numerator"`
    Denominator int64 `json:"denominator"`
}

type SourceInfo struct {
    FilePath      string `json:"filePath"`
    FileName      string `json:"fileName"`
    FileSizeBytes int64  `json:"fileSizeBytes"`
    VSPVersion    string `json:"vspVersion"`
}

type ProjectInfo struct {
    FrameRate       Rational `json:"frameRate"`
    DurationFrames  Frame    `json:"durationFrames"`
    DurationTimecode string   `json:"durationTimecode,omitempty"`
    Width           int      `json:"width,omitempty"`
    Height          int      `json:"height,omitempty"`
}

type Media struct {
    ID                    string   `json:"id"`
    OriginalPath          string   `json:"originalPath"`
    ResolvedPath          string   `json:"resolvedPath,omitempty"`
    OriginalName          string   `json:"originalName"`
    ResolvedName          string   `json:"resolvedName,omitempty"`
    OriginalExtension     string   `json:"originalExtension"`
    ResolvedExtension     string   `json:"resolvedExtension,omitempty"`
    OriginalDuration      Frame    `json:"originalDurationFrames,omitempty"`
    ResolvedDuration      Frame    `json:"resolvedDurationFrames,omitempty"`
    HasVideo              bool     `json:"hasVideo"`
    HasAudio              bool     `json:"hasAudio"`
    Replacement          ReplacementInfo `json:"replacement"`
    Probe                 ProbeInfo `json:"probe,omitempty"`
}

type ReplacementInfo struct {
    Attempted             bool     `json:"attempted"`
    Replaced              bool     `json:"replaced"`
    MatchMethod           string   `json:"matchMethod,omitempty"`
    CandidatePaths        []string `json:"candidatePaths,omitempty"`
    SelectedPath          string   `json:"selectedPath,omitempty"`
    DurationDeltaFrames   int64    `json:"durationDeltaFrames,omitempty"`
    AllowedToleranceFrames int64   `json:"allowedToleranceFrames"`
    Warning               string   `json:"warning,omitempty"`
    RejectionReason       string   `json:"rejectionReason,omitempty"`
}

type ProbeInfo struct {
    Available       bool     `json:"available"`
    FrameRate       Rational `json:"frameRate,omitempty"`
    DurationFrames  Frame    `json:"durationFrames,omitempty"`
    VariableFrameRate bool   `json:"variableFrameRate,omitempty"`
    Width           int      `json:"width,omitempty"`
    Height          int      `json:"height,omitempty"`
    VideoCodec      string   `json:"videoCodec,omitempty"`
    AudioCodec      string   `json:"audioCodec,omitempty"`
}

type Track struct {
    Index int    `json:"index"`
    Name  string `json:"name"`
    Kind  string `json:"kind"`
}

type Clip struct {
    ID                  string   `json:"id"`
    MediaID             string   `json:"mediaId"`
    Kind                string   `json:"kind"`
    TrackIndex          int      `json:"trackIndex"`
    TrackName           string   `json:"trackName"`
    SourceInFrames      Frame    `json:"sourceInFrames"`
    SourceOutFrames     Frame    `json:"sourceOutFrames"`
    DurationFrames      Frame    `json:"durationFrames"`
    TimelineInFrames    Frame    `json:"timelineInFrames"`
    TimelineOutFrames   Frame    `json:"timelineOutFrames"`
    LinkedClipID        string   `json:"linkedClipId,omitempty"`
    Confidence          string   `json:"confidence"`
    ParserRecordOffset  int64    `json:"parserRecordOffset"`
    RawFields           map[string]any `json:"rawFields,omitempty"`
    Exported            bool     `json:"exported"`
    ExportNotes         []string `json:"exportNotes,omitempty"`
}

type Diagnostics struct {
    Warnings []Diagnostic `json:"warnings"`
    Errors   []Diagnostic `json:"errors"`
}

type Diagnostic struct {
    Code     string `json:"code"`
    Message  string `json:"message"`
    Severity string `json:"severity"`
    ObjectID string `json:"objectId,omitempty"`
}

type Document struct {
    SchemaVersion string      `json:"schemaVersion"`
    Tool          ToolInfo    `json:"tool"`
    Source        SourceInfo  `json:"source"`
    Project       ProjectInfo `json:"project"`
    Media         []Media     `json:"media"`
    Tracks        []Track     `json:"tracks"`
    Clips         []Clip      `json:"clips"`
    Raw           any         `json:"raw,omitempty"`
    Diagnostics   Diagnostics `json:"diagnostics"`
}
```

The exact schema may evolve, but the following principles are mandatory:

1. all parser information remains available in JSON;
2. derived fields are distinguishable from raw fields;
3. warnings and rejected replacements are retained;
4. XML export does not destroy information;
5. schema versioning is explicit.

## 9. Validation

Validation must run before XML export and before enhanced-media replacement is finalized.

### 9.1 Timing validation

```text
SourceIn >= 0
SourceOut >= SourceIn
Duration = SourceOut - SourceIn
TimelineIn >= 0
TimelineOut = TimelineIn + Duration
```

### 9.2 Track validation

- track kind must be `video` or `audio`;
- track indexes must be stable;
- linked clips must refer to existing clips;
- clips must not receive negative timeline positions;
- accidental overlaps must be reported;
- unknown audio timing must be marked as uncertain.

### 9.3 Project-duration validation

The sum and arrangement of timeline clips should be compared with the project duration stored in the VSP header.

Example warning:

```text
project duration mismatch: header=1111 frames, parsed=1110 frames
```

### 9.4 Duplicate-field validation

When Corel stores a timing value more than once, the parser must compare the copies.

Example:

```text
clip 3: duplicated SourceIn fields differ
```

In strict mode, a discrepancy is an error. In normal mode, the clip remains in JSON with reduced confidence and a warning.

## 10. Enhanced-Media Replacement

### 10.1 Objective

An original media reference may be replaced with an Enhanced file located in another directory when:

- the candidate has the same base name,
- `.mov` is preferred,
- the frame rate is compatible,
- the candidate is long enough for all required source out-points,
- any duration mismatch is within the configured tolerance.

Example:

```text
Original:
D:\VideoEdit\_ToDo\2019 Mai\P1000168.MP4

Enhanced:
E:\Enhanced\2019 Mai\P1000168.mov
```

The following edit values must remain unchanged after replacement:

```text
SourceIn
SourceOut
Duration
TimelineIn
TimelineOut
```

Only the media reference and media metadata change.

### 10.2 Deterministic candidate resolution

Recommended resolution order:

1. explicit mapping file,
2. configured root directory plus identical base name and `.mov`,
3. configured root directory plus identical base name and other allowed extensions,
4. recursive search only when explicitly enabled,
5. reject ambiguous matches unless a deterministic priority resolves them.

Example candidate order:

```text
P1000168.MP4
  -> P1000168.mov
  -> P1000168.MOV
  -> P1000168.mxf
  -> P1000168.avi
```

`.mov` must be preferred, but case-insensitive extension matching should be supported.

### 10.3 Name matching

Default comparison:

```text
lowercase(baseName(original)) == lowercase(baseName(candidate))
```

The extension is removed before comparison. Optional normalization may unify spaces, hyphens, and underscores, but conservative matching should remain the default to avoid selecting the wrong media.

### 10.4 Media probing

The frame rate and duration must not be inferred from the file name. The implementation should use an external media inspector, preferably `ffprobe` in the first version.

Example:

```text
ffprobe -v error -select_streams v:0 \
  -show_entries stream=r_frame_rate,avg_frame_rate,duration \
  -of json enhanced.mov
```

The probe result must be copied into the generic JSON, including failures and unavailable metadata.

### 10.5 Frame-rate compatibility

The minimum compatibility check is:

```text
original project FPS == enhanced video FPS
```

Example:

```text
Original: 60/1 fps
Enhanced: 60/1 fps
Result: compatible
```

Mismatch example:

```text
Original: 60/1 fps
Enhanced: 60000/1001 fps
Result: rejected in strict mode
```

The comparison must use rational numbers rather than rounded decimal values.

### 10.6 Configurable duration tolerance

The duration does not have to match exactly. The default tolerance is **5 frames**, configurable by the user.

```text
--duration-tolerance-frames 5
```

The duration delta is calculated as:

```text
delta = enhancedDuration - originalDuration
absoluteDelta = abs(delta)
```

Decision logic:

```text
absoluteDelta == 0
  -> accept without duration warning

0 < absoluteDelta <= tolerance
  -> accept and emit a warning

absoluteDelta > tolerance
  -> reject replacement
```

Example warning:

```text
enhanced media duration differs by 3 frames; accepted within tolerance of 5 frames
```

Example rejection:

```text
enhanced media duration differs by 8 frames; tolerance is 5 frames
```

The warning must be stored in the JSON document, not only printed to the console.

### 10.7 Required source range check

The enhanced file must also cover the largest source out-point used by the project:

```text
max(SourceOutFrames for all clips using media) <= enhancedDuration + tolerance
```

If the enhanced file is shorter than required by no more than the configured tolerance, it may be accepted with a warning. If it is shorter by more than the tolerance, replacement must be rejected.

This separates two cases:

1. the complete media duration differs slightly;
2. a specific edit would address a frame that does not exist in the Enhanced file.

Both cases must be recorded independently in the JSON replacement result.

### 10.8 Same frame rate does not guarantee identical timing

Equal frame rates are necessary but not always sufficient. The implementation should optionally check:

- constant versus variable frame rate,
- start time or embedded timecode,
- duration coverage,
- image dimensions and pixel aspect ratio,
- whether frames were dropped during enhancement.

The first release must at least check frame rate and duration coverage. If timecode metadata is available, it should be preserved in the JSON and compared when possible.

## 11. CLI Design

### 11.1 Inspect and write generic JSON

```bash
vsp2xml inspect project.VSP \
  --json-out project.json
```

The command parses the VSP, performs validation, and writes the complete generic JSON document.

### 11.2 Convert through JSON to XML

Direct conversion is a convenience command and must internally perform both stages:

```bash
vsp2xml convert project.VSP \
  --format fcpxml \
  --output project.fcpxml
```

Equivalent explicit two-step workflow:

```bash
vsp2xml inspect project.VSP --json-out project.json
vsp2xml export project.json --format fcpxml --output project.fcpxml
```

### 11.3 Enhanced replacement

```bash
vsp2xml convert project.VSP \
  --format fcpxml \
  --media-root "E:\\Enhanced" \
  --prefer-ext .mov \
  --verify-fps \
  --duration-tolerance-frames 5 \
  --json-out project-enhanced.json \
  --output project-enhanced.fcpxml
```

### 11.4 Explicit mapping

```bash
vsp2xml convert project.VSP \
  --map media-map.csv \
  --verify-fps \
  --duration-tolerance-frames 5 \
  --json-out project-enhanced.json \
  --output project-enhanced.fcpxml
```

Example mapping file:

```csv
original,replacement
D:\VideoEdit\_ToDo\2019 Mai\P1000168.MP4,E:\Enhanced\2019 Mai\P1000168.mov
```

### 11.5 Verification without XML output

```bash
vsp2xml verify project.VSP \
  --media-root "E:\\Enhanced" \
  --verify-fps \
  --duration-tolerance-frames 5 \
  --json-out verification.json
```

### 11.6 Strict mode

```bash
vsp2xml convert project.VSP \
  --format fcpxml \
  --strict \
  --duration-tolerance-frames 5 \
  --output project.fcpxml
```

Strict mode must fail on:

- unsupported VSP versions,
- unresolved timing ambiguity,
- contradictory duplicate fields,
- frame-rate mismatch,
- ambiguous media matches,
- duration mismatch beyond the configured tolerance,
- insufficient Enhanced-media coverage.

A duration mismatch within the configured tolerance is accepted but still produces a warning.

## 12. XML Exporter

### 12.1 Export contract

The XML exporter receives the generic document or its equivalent in-memory representation. It must not access VSP record offsets.

The exporter maps:

```text
JSON media assets  -> XML resources
JSON video clips   -> XML video elements
JSON audio clips   -> XML audio elements
JSON timing fields -> XML source and timeline timing
JSON resolved path -> XML media reference
```

### 12.2 FCPXML example

Conceptual output for a clip with `SourceIn=638` and `Duration=473` at 60 fps:

```xml
<asset-clip
    ref="r2"
    name="P1000168.MP4"
    offset="0/60s"
    start="638/60s"
    duration="473/60s"/>
```

This represents:

```text
Timeline In = 0 frames
Source In   = 638 frames
Duration    = 473 frames
Source Out  = 1111 frames
```

For an Enhanced replacement, the media resource path changes to the selected `.mov` file. All edit timing remains unchanged.

### 12.3 Separate audio and video

If VSP contains separate audio, the XML exporter must create separate audio elements or tracks. A shortened audio clip must not change the video clip duration.

The exporter should preserve linked relationships through stable IDs where the target XML dialect supports them. If the target dialect cannot represent the relationship, the relationship remains in JSON and an export warning is generated.

### 12.4 Information not emitted to XML

The following data may be present in JSON but not emitted by the first XML exporter:

- raw VSP fields,
- parser record offsets,
- confidence values,
- unsupported effects,
- unsupported transitions,
- media-probe details not supported by the target dialect,
- replacement candidate lists,
- diagnostic history.

The exporter must mark clips or project elements as exported or omitted in JSON so that omissions are visible and traceable.

## 13. Package Layout

```text
cmd/vsp2xml/main.go

internal/cfb/
    reader.go
    directory.go
    stream.go

internal/vsp/
    header.go
    records.go
    video.go
    audio.go
    parser.go

internal/project/
    model.go
    json.go
    frames.go
    validate.go

internal/media/
    resolver.go
    ffprobe.go
    mapping.go
    compatibility.go

internal/export/
    genericjson.go
    fcpxml.go

internal/diagnostics/
    diagnostics.go
    report.go

tests/fixtures/
    Test1.VSP
    Test2.VSP
    Test3.VSP
    Test4.VSP
```

## 14. Resolver Interfaces

```go
type Resolver interface {
    Resolve(original Media, project Project) (ReplacementInfo, error)
}

type DirectoryResolver struct {
    Root                  string
    PreferredExtensions   []string
    AllowedExtensions     []string
    Recursive             bool
    DurationTolerance     Frame
    VerifyFrameRate       bool
}

type MappingResolver struct {
    Entries map[string]string
}
```

The resolver chain should be deterministic:

```text
explicit mapping
  -> directory search
  -> original media fallback
```

Every decision must be written to `Media.Replacement` in JSON.

## 15. Diagnostics and Logging

The CLI must distinguish between:

- informational messages,
- warnings,
- errors,
- strict-mode failures.

Example warning codes:

```text
W_DURATION_TOLERANCE
W_UNCERTAIN_AUDIO_TIMING
W_UNEXPORTED_FEATURE
W_DUPLICATE_FIELD_MISMATCH
W_TIMEBASE_METADATA_MISSING
```

Example error codes:

```text
E_UNSUPPORTED_VSP_VERSION
E_FRAME_RATE_MISMATCH
E_DURATION_OUTSIDE_TOLERANCE
E_MEDIA_NOT_FOUND
E_AMBIGUOUS_MEDIA_MATCH
E_INSUFFICIENT_MEDIA_COVERAGE
```

Diagnostics must be available in both human-readable CLI output and the generic JSON document.

## 16. Test Strategy

### 16.1 Golden parser tests

The four controlled VSP files form the initial test matrix:

| Test | Expected result |
|---|---|
| Test1 | SourceIn 0, SourceOut 1111 |
| Test2 | SourceIn 638, SourceOut 1111 |
| Test3 | SourceIn 638, SourceOut 938 |
| Test4 | Test3 video timing plus a separate audio clip |

Each fixture should be parsed into an expected JSON fragment. Raw offsets and diagnostics should be tested separately so that harmless layout changes do not invalidate all semantic tests.

### 16.2 Resolver tests

- `.mov` is preferred over `.mp4` when both exist;
- extension matching is case-insensitive;
- identical base names are matched;
- multiple candidates generate a warning or fail in strict mode;
- exact duration match is accepted without a duration warning;
- duration difference of 1 to 5 frames is accepted with `W_DURATION_TOLERANCE`;
- duration difference of 6 frames or more is rejected with the default tolerance;
- a configurable tolerance of 10 frames changes the decision accordingly;
- frame-rate mismatch is rejected;
- insufficient source-range coverage is rejected unless within tolerance;
- all replacement decisions appear in JSON.

### 16.3 Export tests

- generic JSON is valid and schema-versioned;
- XML is well-formed;
- source in-point and duration are written correctly;
- source out-point is represented correctly by the target XML model;
- audio and video remain separate;
- original and Enhanced XML differ only in the intended media reference and metadata;
- warnings are retained in the JSON sidecar;
- unsupported features are not silently presented as exported.

## 17. Implementation Phases

### Phase 1 – Stable parser and generic JSON

- OLE/CFB reader,
- VSP header and frame rate,
- video records,
- SourceIn, Duration, SourceOut,
- Test1 to Test3,
- complete generic JSON output.

### Phase 2 – Audio support

- separate audio records,
- audio source and timeline timing,
- Test4,
- linked clip identification,
- uncertainty reporting for unconfirmed semantics.

### Phase 3 – XML exporter

- media resources,
- video and audio tracks,
- source in-points and durations,
- target XML validation,
- Resolve import tests.

### Phase 4 – Enhanced resolver

- directory search,
- preferred `.mov` extension,
- explicit mapping file,
- `ffprobe` integration,
- rational frame-rate validation,
- configurable duration tolerance with warnings,
- JSON replacement report.

### Phase 5 – Additional VSP layouts

- multiple video tracks,
- additional audio arrangements,
- more VSP versions,
- alternative record structures,
- pattern-based record detection instead of fixed offsets where possible.

## 18. Version 1.0 Acceptance Criteria

Version 1.0 is complete when this workflow works reliably:

```bash
vsp2xml convert Test3.VSP \
  --format fcpxml \
  --media-root "E:\\Enhanced" \
  --prefer-ext .mov \
  --verify-fps \
  --duration-tolerance-frames 5 \
  --strict \
  --json-out Test3-enhanced.json \
  --output Test3-enhanced.fcpxml
```

The result must:

- preserve the correct video SourceIn and SourceOut;
- preserve the correct timeline positions;
- preserve separate audio timing where supported;
- use an Enhanced file only after compatibility checks;
- accept a duration mismatch of up to the configured tolerance with a warning;
- reject a duration mismatch beyond the configured tolerance;
- retain all parsed and diagnostic information in generic JSON;
- emit only the supported subset to XML;
- omit effects and transitions without pretending that they were converted;
- produce deterministic, auditable output.

## 19. Key Answer to the Frame-Rate Question

Yes: if the Enhanced file uses the same frame rate and the same temporal origin as the original media, the VSP cut points can be reused unchanged.

The replacement is then a relink operation:

```text
SourceIn    unchanged
SourceOut   unchanged
Duration    unchanged
TimelineIn  unchanged
TimelineOut unchanged
```

Equal frame rate is necessary but not always sufficient. The implementation must additionally check duration coverage and should compare timecode or start-time metadata when available. A duration mismatch of up to the configured tolerance, defaulting to 5 frames, is accepted with a warning and recorded in the JSON document.

# Application internals

The [README](../README.md) covers the desktop workflow, supported formats and CLI options. The [VSP format reference](VSP_Documentation.md) describes the binary records. This document explains how the application turns those records and other project data into an export.

## Application architecture

The [application package](../internal/app/app.go) separates conversion into three operations.

| Operation | Result | Responsibility |
| --- | --- | --- |
| `Load` | `project.Document` | Dispatch by input extension, decode the project and derive camera audio for frame-based documents. |
| `Encode` | Complete output in memory | Apply the selected media directory policy and serialize the document. XML validation runs before the destination is opened. |
| `Write` | Output file | Compare absolute paths and file identities to protect the input, including hard links and symbolic links. |

The [document model](../internal/project/model.go) separates media identity from edit identity. A clip refers to a media ID and a track index. Multiple cuts can therefore share one source while retaining independent source ranges, timeline positions and export decisions.

The CLI passes the output directory to the XML encoder, which rebuilds each path from that directory and the original filename. The desktop app passes an empty directory after applying its media plan. This preserves individual file selections across different folders.

## Desktop application design

The [wizard](../cmd/vsp2xml-gui/window.go) owns the loaded document, output fields, media plan and navigation state. It rebuilds the view from that state when the active step changes. Returning to an earlier step retains the current values. A successful project load replaces the document and plan and clears the previous filename adjustments and confirmation.

### Visual hierarchy and navigation

The window follows the system appearance through goyui. Shared styles define field labels, focus borders, progress indicators and status colors. The step indicator shows workflow position. Text labels and counts distinguish verification states independently of color.

The [action bar](../cmd/vsp2xml-gui/actions.go) reserves separate positions for navigation and verification. Back appears on the left, verification in the center and the primary action on the right. An unavailable action is disabled. After a successful write, the export summary remains visible and Exit becomes the only action.

### Background work

Loading, verification and export run on a worker goroutine. While it owns the project data, the wizard blocks concurrent actions, window drops and close requests. The worker posts progress snapshots and completion callbacks to the UI thread through `App.Post`. The [verification view](../cmd/vsp2xml-gui/media.go) renders the snapshots without reading files or inspecting the worker's changing state.

## Media management

The desktop app builds a [media plan](../internal/app/media.go) from [ReferencedMedia](../internal/export/fcpxml.go). This operation runs the exporter's clip selection logic and collects accepted media IDs in export order without writing XML. A source used only by omitted clips does not trigger a file search.

### Source and target paths

For each media ID, the plan takes the first available value from `ResolvedPath`, `OriginalPath` and `OriginalName`. It resolves relative paths against the input directory and cleans the result. Identical paths share one verification row, even when several media IDs refer to them. This is why the row count can differ from the project's media count.

An explicit file selection takes priority over filename rules. Otherwise the plan inserts the suffix before the video extension and optionally replaces that extension. Audio-only files and recognized still images keep their names, including stills on video tracks.

### Verification and retries

Verification proceeds in export order. The plan records how many consecutive rows passed and stops at the first path that cannot be confirmed as a regular file.

| State | Path shown | Path used for export |
| --- | --- | --- |
| Verified | File found during the check | Resolved file |
| Missing | First failed target | Expected target if the user continues |
| Unchecked | Preview of the current rules | Expected target if the user continues |

Selecting a replacement pins that exact file to the source. For other files from the same original folder, the checker tries the expected path first, then searches previously selected folders from newest to oldest using the expected filename. A pinned selection bypasses this fallback.

Changing the filename rules resets verification and the permission to proceed with unchecked files. Explicit selections remain in the plan. A new check resumes at the first unverified row. The preview calculates paths without changing verification state.

At export, `MediaPlan.Apply` copies the media and clip lists, limits the warning slice capacity and updates every associated media ID. Unverified targets receive log entries. A retry starts from the loaded document, so earlier export decisions do not accumulate.

## Conversion processing

The XML exporter selects tick processing when the document has a nonzero `TimeScale` or its source format is `prel`. Other documents use frame processing. The same selection applies to saved JSON.

### Frame-based edits and camera audio

`SeparateCameraAudio` groups derived audio by the originating video track. It skips clips without source audio, clips with audio explicitly disabled and clips that already have a derived record. An independent audio edit with the same media ID and source range also suppresses derivation, even if its timeline position differs. These checks prevent duplicate records when a saved document is loaded again.

The [frame exporter](../internal/export/fcpxml.go) treats camera audio separately from independent soundtracks. It emits available source audio inside the video clip and skips separate camera-audio records. Consequently, the number of audio records in the model can exceed the number of independent audio edits in XML.

The first video track establishes the primary storyline. Gaps preserve absolute positions and the sequence end. Overlay clips connect to primary clips or gaps. Independent soundtracks occupy negative lanes below the source audio lane.

### Tick-based edits and pairing

The [tick exporter](../internal/export/fcpxml_ticks.go) uses integer source and timeline ranges to compare edits before converting them to rational seconds. This preserves audio boundaries that fall between video frames.

Pairing considers stored links first. A pair needs matching media, source and timeline ranges, and effective mute state. Without stored links, only an unambiguous match qualifies. A combined clip accounts for both edits, so the exporter does not emit the audio a second time.

A sequence-length gap anchors the edits. Independent audio connects directly to that gap, allowing a soundtrack to span multiple video cuts. Music receives a separate lane when it would collide with camera audio. For small overlaps on one lane, the exporter shortens the earlier source and timeline ranges together. If trimming would consume the edit or the overlap exceeds five project frames, the edits retain their durations on separate lanes.

## Error handling and diagnostics

The application distinguishes structural errors, incomplete media checks and losses of editing detail. Their effects differ.

| Condition | Result |
| --- | --- |
| Invalid input structure or an unusable media reference | Loading or media planning stops and returns an error. |
| Missing file during desktop verification | Verification pauses. The user can locate the file or explicitly accept unverified paths. |
| Unsupported clip | Normal XML export records `W_UNEXPORTED_CLIP` and omits the edit. Strict export rejects it before writing. |
| PREL diagnostic with a `W_PREL_` code | Strict tick export rejects the document. Existing VSP parser warnings alone do not trigger this rule. |
| Correctable tick overlap | `W_TRIMMED_OVERLAP` records the export adjustment. The original project timing remains available. |
| Encoding failure | The destination stays untouched. The subsequent file write is a direct write and can fail independently. |

The [desktop export handler](../cmd/vsp2xml-gui/export.go) records media decisions, warning codes and the conversion result in a timestamped log. If writing beside the output fails, it tries the user cache. A failed export returns to the export screen for retry. A successful write with unverified media, conversion warnings or a log error produces a completion warning. The conversion warning count excludes file verification and log failures.

## Quality assurance

The automated tests focus on VSP parsing and the resulting project model. They exercise three levels of input.

| Input | What the tests examine |
| --- | --- |
| [Synthetic records](../internal/vsp/factory_test.go) | Controlled V25 and V9 records isolate parser behavior from container handling. Tests alter individual fields in the encoded bytes to exercise error paths. |
| [Container and layout cases](../internal/vsp/layout_test.go) | Minimal CFB containers exercise stream access and failure handling. Layout cases cover project settings, timing field widths, variable audio entries and boundaries around opaque data. |
| [Project fixtures](../internal/vsp/fixtures_test.go) | Stored VSP files provide expected project and clip values across versions. Additional checks cover legacy stills and ambiguous boundaries in V9 and V25 records. |

The [parser scenarios](../internal/vsp/parser_test.go) cover version dispatch, valid edits, damaged records and camera-audio derivation. Separate assertions for parsed and derived clips distinguish errors in reading a source range from errors in generating an audio track.

These checks establish expectations for the represented layouts. They do not measure GUI behavior, PREL conversion, XML import or playback in an editing application.

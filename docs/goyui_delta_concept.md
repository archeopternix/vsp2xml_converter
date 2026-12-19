# goyui design delta

**Decision.** Use goyui for the proposed design. Extend its existing controls and add a few reusable presentation components. Keep the wizard state in the application. A close layout is possible today, but the complete design currently requires custom painting in the application.

Reviewed [the design spec](codex_design_spec.md) and [the visual proposal](design_proposal_mockup.png) against [goyui 43f749b](https://github.com/archeopternix/goyui/tree/43f749b69935d7bff2cc3dafbedfaa129a219efc), the revision pinned in go.mod. Names below for new APIs are proposals. Keep existing APIs and appearance defaults compatible. Use logical pixels.

## What already works

| Requirement | Existing goyui support | Application work |
|---|---|---|
| Native window, header and fixed footer | Window, Column, Expanded, Scroll, Row, Box, Separator | Use 16 px margins, a fixed header and footer, and a scrolling middle. Reserve three equal footer slots, including empty slots. |
| Cards, responsive rows and headings | Box with border, radius and padding, Flex, Text with Size and Bold | Compose project and export summaries, headings and status rows. Wrap the status row on narrow windows. |
| File dialogs and drag and drop | FilePicker, DirectoryPicker, PathPicker.Choose and AcceptWindowDrops | Retain current dialog defaults, selection handlers and window-wide drop acceptance. |
| Live preview and warning review | TextField.Bind, TextFunc, Observe, ShowDialog, Scroll | Use existing values and filename rules. Display existing diagnostics in a scrollable dialog. |
| Progress without overlapping text | ProgressBarWithLabel(value, false), TextFunc | Put percentage text to the right of the chips. Only the exact bar geometry and colors need styling support. |
| Minimum size and appearance | NewDesktop supports minimum size. AppearanceOptions supports accent, mode and density. AppearanceSnapshot exposes high contrast and reduced motion. | Measure the minimum usable layout. A WindowBuilder.MinSize convenience method is optional and must work when a picker has already initialized the host. |

The existing Wizard in settings.go owns navigation and supplies Back, Next or Finish, and Cancel. Its fixed actions do not cover the converter's asynchronous checks, confirmation and automatic advance. Expose a standalone step indicator so any app can keep its own navigation. A new wizard engine, footer widget, summary card widget and verification workflow are unnecessary.

## Toolkit changes in implementation order

### 1. Appearance and typography

Extend AppearanceOptions with optional semantic style overrides resolved once into the existing appearance system. Expose paired foreground and background colors for action states, status tones, tinted surfaces, focus and field borders. Include control metrics, typography and progress geometry. Keep the design's hex values in an application theme. Preserve system high contrast and reduced motion.

Extend Text and control typography with family, weight, size and tracking. Support Inter regular, medium, semibold and bold across labels, controls and table headers. Allow a supplied font family with a system fallback. Verify the GoGPU text backend can load the faces, measure them and apply tracking at the requested DPI. If support is missing, implement it once in the backend. The converter should never measure glyphs or paint text.

### 2. Buttons, icons and keyboard actions

Extend ButtonBuilder in buttons.go with an optional image, icon placement (leading or above), size, gap and a named style. Reuse Primary, Secondary, disabled bindings, focus behavior and OnClick. Share a monochrome alpha-mask icon renderer with standalone icons. Use the resolved foreground color, preserve transparency and cache scaled images per size and DPI. Keep full-color images available without tint.

| Style supplied by the app | Height | Icon | Label |
|---|---|---|---|
| Footer | 72 | 28 above | 15 semibold, baseline 16 from bottom |
| Inline | 48 | 22 leading | 10 gap, vertically centered |
| Drop illustration | Standalone | 64 | Decorative when the text already names the action |

Implement hover, pressed, disabled and a 2 px focus ring with 2 px clearance in the shared painter. Keep one focus target for icon and label. Provide accessible names and tooltips for icon-only controls. Add a scoped default action for Enter when the focused control has not handled it. A modal takes precedence. Enter on a focused button must trigger only that button. Disabled actions never run.

This replaces the converter's [iconPainter](../cmd/vsp2xml-gui/actions.go). The six icons remain application assets. The app chooses the primary action and supplies callbacks.

### 3. Reusable presentation components

| Proposed capability | Contract and reuse |
|---|---|
| Stepper | Read-only labels and current index. Render completed checkmarks, current number and upcoming outlines. Use 24 px circles and 3 px connectors. Measure all labels before allocating connector space, keep lines clear of labels and use a stacked layout at narrow widths. Announce current step and total. No routing or validation. |
| StatusChip | Neutral, success, warning and error tones. Bind text and tone. Use a 28 px pill with 13 px medium text. An optional action adds button semantics and keyboard focus. Passive chips stay out of Tab order. Existing Chip is selectable and Badge is numeric. |
| Text overflow and tooltip | Add measured middle ellipsis, full-text tooltip on truncation and an optional activation callback. Keep the full accessible value. Preserve the final filename where possible. Reuse for paths, IDs and table cells. |
| Box border | Add dashed stroke, width and color to BoxStyle. Compose the drop area with a tinted Box, icon, text and Browse button. Keep file access in the existing picker. |
| TextField | Add a trailing hint outside editable text and expose label and field styles. Reserve space for the hint, caret and selection. Use 40 px input height, radius 8 and 14 px semibold labels. Empty optional values stay empty. |
| ProgressBar | Allow a style override for height, radius and track color. The Windows 11 painter currently forces 4 px height and radius 2. Support 8 px and radius 4 while retaining the existing label switch. |

### 4. Verification table

Current DataTable accepts string cells. For the three-row preview, compose aligned rows from existing containers and StatusChip. For a reusable full table, add an opt-in component cell renderer alongside the existing string API. Preserve column widths, alignment, keyboard navigation and accessible text. Render visible rows only. A status column should use the same StatusChip as the summary.

If the full list only needs read-only rows, a virtualized row list with shared column sizing is sufficient. Keep Show all, the preview row limit and file-specific columns in the application. Avoid a special media table in goyui.

## Converter integration and behavior

- Keep [MediaPlan](../internal/app/media.go) in the converter. Expose a read-only row accessor over its private references with source, effective output and status. Verified rows use the resolved target. The first failed row is missing. Unvisited rows are unchecked. Compute previews with the existing filename rules and pinned selections. Never stat files or generate XML from a render callback.
- The current worker temporarily replaces the view. To show live progress, post immutable progress snapshots to the UI thread during the existing check. Do not read mutable worker state while rendering. Keep the first-miss pause, continuation, confirmation and automatic transition. The mockup's 100% Media view can be transient or visible after Back. Do not add a wait at 100%.
- Keep the existing Next and Check files actions. Next is the primary action on steps 1–3, disabled until allowed. Write FCPXML is primary on step 4. After success keep the single centered Exit action. The spec places the primary action on the right, while the current export action is centered. Use the right slot for Write FCPXML if adopting the new spec.
- Treat the red numbered callouts and component gallery as design annotations. The example suffix and extension are illustrative. With both entered, the live preview must show test_enhanced.mov. Do not prefill values or change conversion defaults.

## Design decisions to settle before visual sign-off

- The specified muted color #6B7280 on white gives 4.83 to 1 contrast. On the tinted drop area it gives 3.95 to 1. Use a darker helper color such as #526174 there (5.17 to 1). The specified disabled foreground on #F9FAFB gives 2.43 to 1. Darken it if the spec's 4.5 to 1 target applies to disabled text too.
- The image shows a light palette. Use the supplied colors for light mode and preserve system theme behavior with equivalent dark and high-contrast roles. Confirm the Inter font source and fallback before promising pixel-level typography.

## Acceptance and rollout

1. Demonstrate the controls in the goyui showcase with generic labels, long paths, passive and actionable chips, missing values and all button states. Check resizing, minimum width, 100–200% scaling, keyboard-only navigation, modal Enter handling, reduced motion and high contrast.
2. Adopt the toolkit revision in the converter. Remove the local icon painter and direct GoGPU widget imports. Keep application code limited to layout composition, data binding, assets and handlers.
3. Compare Project and Media with the mockup, then verify Output, Export and completion. Confirm the footer stays fixed, Export remains visible, and the same project produces the same file references and warning decisions.

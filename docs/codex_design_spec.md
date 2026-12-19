# VSP2XML - Design change spec for Codex

Scope: visual and layout changes only. No changes to application logic, file handling, validation, or the state transitions of the wizard. Reference image: design_proposal_mockup.png (Project and Media steps, plus component states).

## 1. Global

1. **Icon + label buttons.** Use the six icons (Next, Back, Exit, Settings, Run, Open) from the button icon set.
   - Footer buttons (height 72 px): icon 28 px centered above the label, label 15 px SemiBold, label baseline 16 px from the bottom edge.
   - Inline buttons (height about 48 px, e.g. "Browse..."): icon 22 px left of the label, vertically centered, 10 px gap.
   - Icon color follows the button text color (white on primary, Ink #1F2937 on secondary, grey #9CA3AF on disabled).
2. **Button hierarchy.** Exactly one primary action per screen, styled as filled accent (#1D5FA8, white text). All other actions are secondary (fill #F3F4F6, Ink text). Disabled: fill #F9FAFB, border #E5E7EB, text and icon #9CA3AF.
   - Current app: the Next button is grey on step 1 and light blue on steps 2-3. Use the same primary style on every step where Next is enabled, and the disabled style where it is not.
3. **Fixed footer.** Every step has a footer separated by a 1 px line (#E5E7EB) at the same vertical position. Back sits left, secondary actions in the centre, Next/primary right. If a step has no Back (step 1), leave the left slot empty.
4. **Stepper.** Four steps with numbered circles (24 px diameter) and labels:
   - Upcoming: outlined circle, grey number and label.
   - Current: filled accent circle, white number, bold Ink label.
   - Completed: filled accent circle with a white checkmark, Ink label.
   - Connector line 3 px: grey for remaining, accent for completed. Labels sit on a white background so the line does not run through them.
   - Labels must stay inside the window at the minimum width. Keep the stepper columns evenly distributed and reserve space for "Export".
5. **Headings.** Use "Step N of 4: <title>" at 24 px Bold, so the user always knows their position.
6. **Typography.** Use Inter throughout. Sizes: heading 24, body 15, helper text 13 (Muted #6B7280), small labels 11-12 uppercase with letter-spacing for table headers.
7. **Color roles.** Accent #1D5FA8, Ink #1F2937, Muted #6B7280, Border #E5E7EB, Surface #F3F4F6, OK #DCFCE7 / text #166534, Warning #FEF3C7 / text #92400E, Error #FEE2E2 / text #991B1B.
8. **Window chrome.** Keep the native title bar text "VSP2XML | DaVinci Resolve". Use a consistent 16 px inner margin.

## 2. Step 1 - Project

1. **Drop zone.** Keep the dashed drop area with a light accent tint (#DCEAF7, dashed border #93C5FD, radius 16). Put the folder icon (accent colored, 64 px) above the title. Keep the title and the supported-formats hint.
2. **Browse button.** Replace the separate "Open project" button with an inline secondary button "Browse..." with the Open icon, centered under the hint.
3. **Project summary card.** Show the selected file path in bold on its own line with the helper text "Project file (click to change)". Below it, show status chips:
   - Neutral chips (grey): "124 clips", "55 media sources".
   - Warning chip (amber): "3 warnings > Review". This chip is clickable and opens the list of warnings. Only the presentation changes; the warning logic is unchanged.
4. Keep the path readable: truncate the middle of long paths with an ellipsis and show the full path as a tooltip.

## 3. Step 3 - Media (filename adjustment)

1. **Form fields.** Label above each field, 14 px SemiBold. Inputs are white with a 1 px border (#E5E7EB), radius 8, height 40 px.
   - Optional fields show a right-aligned "(optional)" hint. Use real text for the value, not a grey placeholder that looks disabled.
   - Labels: "Filename suffix" and "New extension".
2. **Live preview.** Show one line under the fields: "Preview: test.avi -> test.mov". Update it on every keystroke. This is display only.
3. **Status row.** Three chips in a row: "55 verified" (OK green), "0 missing" (neutral grey, turns red when > 0), "0 unchecked" (neutral grey). Right-align the progress text ("Verifying 100%") on the same row as the chips.
4. **Progress bar.** 8 px high, rounded, accent fill on a light track (#DCEAF7). Remove the centred percentage label that currently overlaps the bar.
5. **Verification table (new).** Show the first rows with columns SOURCE, OUTPUT, STATUS. Use one row per file and a status chip per row. Include a "Show all" link if there are more than the visible rows. Table rows should be generated from the same data the app already uses.
6. **Footer.** Back (secondary, left), "Check files" (secondary, centre, Settings icon), Next (primary, right).

## 4. Steps 2 and 4 (apply the same system)

- **Step 2 - Output:** directory picker as a secondary button with the Open icon. Filename field uses the same input style as step 3. Keep the path shown above the picker.
- **Step 4 - Export:** show a summary card with "Ready to export" heading, source project path, output path, and the same status chips as step 3. Primary button "Write FCPXML" with the Run icon. Back on the left.

## 5. Component states (implement once, reuse everywhere)

| Component | Default | Hover | Pressed | Disabled | Focus |
|---|---|---|---|---|---|
| Primary button | #1D5FA8 | #184F8C | #143F70 | fill #F9FAFB, text #9CA3AF | 2 px outline #1D5FA8 offset 2 px |
| Secondary button | #F3F4F6 | #E5E7EB | #D1D5DB | as above | same outline |
| Input | border #E5E7EB | border #9CA3AF | - | fill #F9FAFB | border #1D5FA8 |

Status chips: pill, height 28 px, radius 14, 13 px Medium text. Colors: verified (OK), warning (amber), missing (red), unchecked/neutral (grey).

## 6. Accessibility and behavior notes

- Every icon-only control needs a tooltip and an accessible name (e.g. "Settings", "Open"). The labels are shown in the footer and must stay visible.
- Keyboard: Tab order follows the visual order; Enter activates the primary button; focus ring is always visible.
- Minimum window size: content must reflow without clipping the stepper or footer buttons. Prefer a fixed footer and a scrollable content area.
- Contrast: all text meets WCAG AA (4.5:1). Muted text (#6B7280) on white is the lowest allowed text color.
- Reduced motion: progress animations should respect the OS "reduce motion" setting.

## 7. Acceptance checklist for Codex

- [ ] Six icon buttons used with the specified sizes and placement.
- [ ] Exactly one primary button per step; disabled state applied when the step cannot continue.
- [ ] Stepper shows completed, current and upcoming states; "Export" is fully visible.
- [ ] Step 1: drop zone, Browse button, project card with clickable warning chip.
- [ ] Step 3: fields with real values, live preview, chips, progress bar without overlapping label, verification table.
- [ ] Footers aligned at the same position on all steps.
- [ ] No changes to wizard logic, validation, or file operations.

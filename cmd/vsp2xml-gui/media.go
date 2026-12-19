package main

import (
	"fmt"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/vsp2xml/internal/app"
)

// A fixed array makes worker-to-UI snapshots independent of the mutable plan.
type verification struct {
	total, verified, missing int
	rows                     [3]app.MediaRow
}

func (w *wizard) snapshot() verification {
	v := verification{total: w.plan.Count()}
	if !w.changed() {
		v.verified = w.plan.Verified
		if w.plan.Missing != "" {
			v.missing = 1
		}
	}
	for i := range min(len(v.rows), v.total) {
		v.rows[i] = w.plan.Row(i, w.addon.Get(), w.ext.Get())
	}
	return v
}

func chips(children ...yui.Component) yui.Component {
	items := make([]yui.FlexItem, len(children))
	for i, c := range children {
		items[i].Content = c
	}
	return yui.Flex(8, true, yui.Center, items...)
}

func (v verification) counts() yui.Component {
	missing := yui.StatusNeutral
	if v.missing > 0 {
		missing = yui.StatusError
	}
	return chips(yui.StatusChip(fmt.Sprintf("%d verified", v.verified), yui.StatusSuccess, nil),
		yui.StatusChip(fmt.Sprintf("%d missing", v.missing), missing, nil),
		yui.StatusChip(fmt.Sprintf("%d unchecked", v.total-v.verified-v.missing), yui.StatusNeutral, nil))
}

func (w *wizard) mediaView(progress *yui.Region) yui.Component {
	checking := progress != nil
	if !checking {
		progress = yui.NewRegion(w.verification(w.snapshot(), false))
	}
	field := func(label string, value yui.Value[string]) yui.Component {
		b := yui.TextField(label).Bind(value).TrailingHint("(optional)").DisabledWhen(func() bool { return checking })
		if !checking {
			b.OnChange(func(string) { w.ui.ShowError("Preview", progress.Replace(w.verification(w.snapshot(), false))) })
		}
		return b
	}
	return w.page(field("Filename suffix", w.addon), field("New extension", w.ext),
		yui.TextFunc(func() string {
			p := app.MediaPlan{Addon: w.addon.Get(), Extension: w.ext.Get()}
			return "Preview: test.avi → " + p.Target("test.avi", true)
		}, yui.Observe(w.addon), yui.Observe(w.ext)).MiddleEllipsis(), progress)
}

func (w *wizard) verification(v verification, checking bool) yui.Component {
	fraction := float64(v.verified) / float64(max(1, v.total))
	body := []yui.Component{
		yui.Row().Align(yui.Center).Gap(8).Children(yui.Expanded(v.counts()), yui.Text(fmt.Sprintf("Verifying %.0f%%", fraction*100)).Size(13).Muted()),
		yui.ProgressBarWithLabel(yui.NewValue(fraction), false)}
	if !checking && w.changed() {
		body = append(body, yui.Text("Settings changed. Check files to validate the new paths."))
	}
	if !checking && v.missing > 0 {
		body = append(body, yui.Text("File not found").Bold(), yui.Text(w.plan.Missing).MiddleEllipsis(), w.action("open", "Locate...", w.locate))
	}
	if v.total > 0 {
		rows := []yui.Component{mediaHeader()}
		for i := range min(v.total, len(v.rows)) {
			if i > 0 {
				rows = append(rows, yui.Separator())
			}
			rows = append(rows, mediaRow(v.rows[i]))
		}
		body = append(body, yui.Box(yui.BoxStyle{Border: true, Radius: 10, PaddingX: 10, PaddingY: 10, Gap: 4, Align: yui.Stretch}, rows...))
	}
	if !checking && v.total > len(v.rows) {
		body = append(body, yui.Button("Show all").TextOnly().OnClick(w.showAll))
	}
	return yui.Column().Align(yui.Stretch).Gap(8).Children(body...)
}

func mediaColumns(source, output, status yui.Component) yui.Component {
	return yui.Row().Gap(10).Align(yui.Center).Children(yui.Expanded(source), yui.Expanded(output), yui.Box(yui.BoxStyle{Width: 108}, status))
}
func mediaHeader() yui.Component {
	header := func(s string) yui.Component { return yui.Text(s).Size(12).Bold().Muted() }
	return mediaColumns(header("SOURCE"), header("OUTPUT"), header("STATUS"))
}
func mediaRow(row app.MediaRow) yui.Component {
	label, tone := "Unchecked", yui.StatusNeutral
	if row.Verified {
		label, tone = "Verified", yui.StatusSuccess
	} else if row.Missing {
		label, tone = "Missing", yui.StatusError
	}
	return mediaColumns(yui.Text(row.Source).Size(13).MiddleEllipsis(), yui.Text(row.Output).Size(13).MiddleEllipsis(), yui.StatusChip(label, tone, nil))
}
func (w *wizard) showAll() {
	plan, addon, ext := w.plan, w.addon.Get(), w.ext.Get()
	list := yui.VirtualRows("Media files", plan.Count(), 36, func(i int) yui.Component { return mediaRow(plan.Row(i, addon, ext)) })
	content := yui.Box(yui.BoxStyle{Height: 280, Align: yui.Stretch, Gap: 8}, mediaHeader(), yui.Expanded(list))
	w.ui.ShowError("Media files", w.ui.ShowDialogWithOptions("Media files", content, yui.DialogOptions{Scrollable: true}, nil, yui.DialogAction{Label: "Close", Default: true}))
}

package main

import yui "github.com/archeopternix/goyui"

func (w *wizard) action(icon, label string, click func()) yui.Component {
	b := yui.Button(label).Icon(w.icons[icon]).Disabled(click == nil || w.busy).OnClick(click)
	if icon == "open" {
		return b.Secondary().Style(yui.ButtonStyle{Height: 48, MinWidth: 220, IconSize: 22, Gap: 10, LabelSize: 15, Bold: true})
	}
	b.Style(yui.ButtonStyle{Height: 72, MinWidth: 160, IconSize: 28, Above: true, Gap: 4, LabelSize: 15, Bold: true, BaselineInset: 16})
	if icon == "next" || icon == "run" || icon == "exit" {
		return b.Primary()
	}
	return b.Secondary()
}

func (w *wizard) bar() yui.Component {
	var left, center, right yui.Component
	if w.step > 0 && w.step < 4 {
		left = w.action("back", "Back", func() { w.show(w.step - 1) })
	}
	switch w.step {
	case 0:
		var next func()
		if w.input != "" {
			next = func() { w.show(1) }
		}
		right = w.action("next", "Next", next)
	case 1:
		right = w.action("next", "Next", w.outputNext)
	case 2:
		center = w.action("settings", "Check files", w.check)
		right = w.action("next", "Next", w.advance)
	case 3:
		right = w.action("run", "Write FCPXML", w.confirm)
	case 4:
		center = w.action("exit", "Exit", w.ui.Close)
	}
	slot := func(align yui.Alignment, action yui.Component) yui.Component {
		if action == nil {
			action = yui.Text("")
		}
		return yui.Expanded(yui.Box(yui.BoxStyle{Align: align}, action))
	}
	return yui.Row().Children(slot(yui.Start, left), slot(yui.Center, center), slot(yui.End, right))
}

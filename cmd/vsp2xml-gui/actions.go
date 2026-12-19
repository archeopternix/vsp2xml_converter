package main

import (
	"image"

	yui "github.com/archeopternix/goyui"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// Keep native button input, focus and keyboard handling across the whole tile.
type iconPainter struct {
	button.DefaultPainter
	theme yui.AppearanceContext
	icon  image.Image
}

func (iconPainter) ButtonHeight(button.Size) float32 { return 100 }

func (p iconPainter) PaintButton(c widget.Canvas, s button.PaintState) {
	t := p.theme.Snapshot()
	b := s.Bounds
	bg, fg := t.Surface, t.Text
	if s.Hovered {
		bg = t.Selection
	}
	if s.Pressed {
		bg, fg = t.Accent, t.OnAccent
	}
	if s.Disabled {
		fg = t.MutedText
	}
	c.DrawRoundRect(b, bg, 8)
	if s.Focused {
		c.StrokeRoundRect(b, t.FocusRing, 8, 2)
	}
	c.DrawImage(p.icon, geometry.Point{X: b.Min.X + (b.Width()-64)/2, Y: b.Min.Y + 5})
	if s.Disabled {
		c.DrawRoundRect(b, t.Surface.WithAlpha(.65), 8)
	}
	c.DrawText(s.Text, geometry.NewRect(b.Min.X, b.Min.Y+70, b.Width(), 24), 14, fg, true, widget.TextAlignCenter)
}

func (w *wizard) action(icon, label string, click func()) yui.Component {
	return yui.NativeWithAppearance(func(theme yui.AppearanceContext) widget.Widget {
		return button.New(button.Text(label), button.Disabled(click == nil), button.OnClick(click), button.PainterOpt(iconPainter{theme: theme, icon: w.icons[icon]})).MinWidth(144)
	})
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
		center = w.action("run", "Write FCPXML", w.confirm)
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

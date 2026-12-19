package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"log"
	"log/slog"
	"path/filepath"
	"strings"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/vsp2xml/img"
	"github.com/archeopternix/vsp2xml/internal/app"
	"github.com/archeopternix/vsp2xml/internal/project"
)

type wizard struct {
	ui                    *yui.App
	icons                 map[string]image.Image
	result                string
	dir, name, addon, ext yui.Value[string]
	input                 string
	doc                   project.Document
	plan                  app.MediaPlan
	confirmed             bool
	step                  int
	busy                  bool
	history               bytes.Buffer
	logger                *slog.Logger
}

func run(ui *yui.App) error {
	w := &wizard{ui: ui, dir: yui.NewValue(""), name: yui.NewValue(""), addon: yui.NewValue(""), ext: yui.NewValue("")}
	w.logger = slog.New(slog.NewTextHandler(&w.history, nil))
	w.icons = make(map[string]image.Image)
	for _, key := range []string{"back", "next", "settings", "run", "open", "exit"} {
		icon, err := img.Icon(key)
		if err != nil {
			return fmt.Errorf("load %s icon: %w", key, err)
		}
		w.icons[key] = icon
	}
	input := yui.NewValue("")
	picker := yui.FilePicker(ui, "Open project...", input, ".vsp", ".prel", ".json")
	defer picker.AcceptWindowDrops(func() bool { return !w.busy })()
	defer input.SubscribeForever(func(path string) {
		if path == "" || w.busy {
			return
		}
		input.Set("")
		w.open(path)
	})()
	if err := ui.Post(context.Background(), setWindowIcon); err != nil {
		return fmt.Errorf("queue window icon: %w", err)
	}
	return ui.RunWindow(yui.Window("VSP2XML | DaVinci Resolve").
		Appearance(appearance()).
		Size(860, 720).MinSize(560, 480).OnClose(func() bool { return !w.busy }).Children(w.view()))
}

func (w *wizard) show(step int) {
	w.step = step
	w.ui.ShowError("Display workflow", w.ui.SetContent(w.view()))
}

func (w *wizard) work(label string, fn func(context.Context) error, done func(error)) {
	progress := yui.Row().Padding(32).Gap(12).Children(
		yui.Indicator(28, yui.NewValue(0.0), true), yui.Text(label).Size(20).Bold())
	w.runWorker(label, func() yui.Component { return progress }, fn, done)
}

// The worker owns project data until completion. Busy views render UI snapshots only.
func (w *wizard) runWorker(label string, progress func() yui.Component, fn func(context.Context) error, done func(error)) {
	if w.busy {
		return
	}
	w.busy = true
	if err := w.ui.SetContent(progress()); err != nil {
		w.busy = false
		w.ui.ShowError(label, err)
		return
	}
	go func() {
		ctx := context.Background()
		err := fn(ctx)
		if e := w.ui.Post(ctx, func() { w.busy = false; done(err) }); e != nil {
			log.Print(e)
		}
	}()
}

func (w *wizard) open(path string) {
	var doc project.Document
	var plan app.MediaPlan
	w.work("Reading project...", func(ctx context.Context) error {
		var err error
		doc, err = app.Load(ctx, path)
		if err == nil {
			plan, err = app.PrepareMedia(path, &doc)
		}
		if err != nil {
			data := fmt.Appendf(nil, "Cannot open project %q: %v\n", path, err)
			logPath, logErr := saveLog(path, data)
			if logErr != nil {
				return fmt.Errorf("%w\nCould not save log: %v", err, logErr)
			}
			return fmt.Errorf("%w\nLog: %s", err, logPath)
		}
		return nil
	}, func(err error) {
		if err != nil {
			w.show(w.step)
			w.ui.ShowError("Cannot open project", err)
			return
		}
		w.history.Reset()
		w.doc, w.input, w.plan, w.confirmed = doc, path, plan, false
		w.logger.Info("Opened project", "input", path, "clips", len(doc.Clips), "media", len(doc.Media))
		w.dir.Set(filepath.Dir(path))
		w.name.Set(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)) + ".fcpxml")
		w.addon.Set("")
		w.ext.Set("")
		w.show(0)
	})
}

func appearance() yui.AppearanceOptions {
	rgb := yui.RGB
	pair := func(fg, bg uint32) yui.ColorPair { return yui.ColorPair{Foreground: rgb(fg), Background: rgb(bg)} }
	return yui.AppearanceOptions{Profile: yui.System, Mode: yui.SystemMode, Styles: yui.StyleOverrides{
		Metrics: yui.StyleMetrics{BodySize: 15, ProgressHeight: 8, ProgressRadius: 4, Field: yui.FieldStyle{Height: 40, Radius: 8, LabelSize: 14, BoldLabel: true}},
		Light: yui.StyleColors{
			Background: rgb(0xffffff), Text: rgb(0x1f2937), Muted: rgb(0x6b7280), Helper: rgb(0x526174), Border: rgb(0xe5e7eb), Focus: rgb(0x1d5fa8), FieldHover: rgb(0x9ca3af),
			Tint: rgb(0xdceaf7), TintBorder: rgb(0x93c5fd), ProgressTrack: rgb(0xdceaf7),
			Primary: pair(0xffffff, 0x1d5fa8), PrimaryHover: pair(0xffffff, 0x184f8c), PrimaryPressed: pair(0xffffff, 0x143f70),
			Secondary: pair(0x1f2937, 0xf3f4f6), SecondaryHover: pair(0x1f2937, 0xe5e7eb), SecondaryPressed: pair(0x1f2937, 0xd1d5db), Disabled: pair(0x606b7a, 0xf9fafb),
			Neutral: pair(0x1f2937, 0xf3f4f6), Success: pair(0x166534, 0xdcfce7), Warning: pair(0x92400e, 0xfef3c7), Error: pair(0x991b1b, 0xfee2e2),
		},
	}}
}

func (w *wizard) view() yui.Component {
	var body []yui.Component
	switch w.step {
	case 0:
		browse := func() {
			if path := w.choose("Open project", ".vsp", ".prel", ".json"); path != "" {
				w.open(path)
			}
		}
		body = append(body, yui.Box(yui.BoxStyle{Align: yui.Center, Surface: yui.AccentTint, Dashed: true, BorderWidth: 2, Radius: 16, PaddingY: 34, Gap: 12},
			yui.Icon(w.icons["open"], "", 64, false), yui.Text("Drop a project file here").Size(22).Bold(), yui.Text("VideoStudio (.vsp), Premiere Elements (.prel) or JSON").Size(13).Helper(),
			w.action("open", "Browse...", browse)))
		if w.input != "" {
			var review func()
			warnings := fmt.Sprintf("%d warnings", len(w.doc.Warnings))
			tone := yui.StatusNeutral
			if len(w.doc.Warnings) > 0 {
				review = w.review
				warnings += " > Review"
				tone = yui.StatusWarning
			}
			body = append(body, summary(yui.Text(w.input).Bold().MiddleEllipsis().OnActivate(browse), yui.Text("Project file (click to change)").Size(13).Muted(),
				chips(yui.StatusChip(fmt.Sprintf("%d clips", len(w.doc.Clips)), yui.StatusNeutral, nil), yui.StatusChip(fmt.Sprintf("%d media sources", w.plan.Count()), yui.StatusNeutral, nil), yui.StatusChip(warnings, tone, review))))
		}
	case 1:
		picker := yui.DirectoryPicker(w.ui, "Choose another directory...", w.dir)
		body = []yui.Component{yui.TextFunc(w.dir.Get, yui.Observe(w.dir)).MiddleEllipsis(), w.action("open", "Choose another directory...", func() { w.ui.ShowError("Output directory", picker.Choose()) }), yui.TextField("Output filename").Bind(w.name)}
	case 2:
		return w.mediaView(nil)
	case 3:
		body = []yui.Component{summary(yui.Text("Project").Bold(), yui.Text(w.input).MiddleEllipsis(), yui.Text("Save as").Bold(), yui.Text(w.output()).MiddleEllipsis(), w.snapshot().counts())}
		if w.plan.Verified < w.plan.Count() {
			body = append(body, yui.Text("Unverified files may appear offline in Resolve."))
		}
	case 4:
		body = []yui.Component{yui.Text(w.result)}
	}
	return w.page(body...)
}

func summary(children ...yui.Component) yui.Component {
	return yui.Box(yui.BoxStyle{Border: true, Radius: 8, PaddingX: 16, PaddingY: 12, Gap: 8, Align: yui.Stretch}, children...)
}

func (w *wizard) page(body ...yui.Component) yui.Component {
	titles := []string{"Step 1 of 4: Select project", "Step 2 of 4: Choose the output location", "Step 3 of 4: Adjust video filenames", "Step 4 of 4: Ready to export", "Conversion complete"}
	header := yui.Stepper([]string{"Project", "Output", "Media", "Export"}, yui.NewValue(min(w.step, 3)))
	middle := yui.Scroll().Gap(12).Children(append([]yui.Component{yui.Text(titles[w.step]).Size(24).Bold()}, body...)...)
	return yui.Column().Align(yui.Stretch).Padding(16).Gap(12).Children(header, yui.Separator(), yui.Expanded(middle), yui.Separator(), w.bar())
}

func (w *wizard) review() {
	var lines []yui.Component
	for _, d := range w.doc.Warnings {
		lines = append(lines, yui.Text(d.Code).Bold(), yui.Text(d.Message).MiddleEllipsis())
	}
	w.ui.ShowError("Review warnings", w.ui.ShowDialogWithOptions("Project warnings", yui.Box(yui.BoxStyle{Height: 260, Align: yui.Stretch}, yui.Scroll().Gap(8).Children(lines...)), yui.DialogOptions{Scrollable: true}, nil, yui.DialogAction{Label: "Close", Default: true}))
}

func (w *wizard) status() string {
	missing := 0
	if w.plan.Missing != "" {
		missing = 1
	}
	return fmt.Sprintf("%d media sources     %d verified     %d missing     %d unchecked", w.plan.Count(), w.plan.Verified, missing, w.plan.Count()-w.plan.Verified-missing)
}

// FilePicker derives its initial directory from the parent of the bound filename.
func (w *wizard) choose(title string, extensions ...string) string {
	seed := ""
	if dir := w.dir.Get(); dir != "" {
		seed = filepath.Join(dir, "*")
	}
	value := yui.NewValue(seed)
	if err := yui.FilePicker(w.ui, title, value, extensions...).Choose(); err != nil {
		w.ui.ShowError(title, err)
		return ""
	}
	if value.Get() == seed {
		return ""
	}
	return value.Get()
}

func (w *wizard) outputNext() {
	name := w.name.Get()
	if !filepath.IsLocal(name) || strings.ContainsAny(name, `<>:"/\|?*`) || !strings.EqualFold(filepath.Ext(name), ".fcpxml") || len(name) <= len(".fcpxml") {
		w.ui.Alert("Invalid filename", "Enter a filename ending in .fcpxml without a directory.")
		return
	}
	w.show(2)
}

func (w *wizard) changed() bool {
	return w.plan.Addon != w.addon.Get() || w.plan.Extension != w.ext.Get()
}

func (w *wizard) configure() bool {
	if w.changed() {
		w.confirmed = false
	}
	if err := w.plan.Configure(w.addon.Get(), w.ext.Get()); err != nil {
		w.ui.ShowError("Media settings", err)
		return false
	}
	return true
}

func (w *wizard) locate() {
	if w.changed() {
		w.check()
		return
	}
	source := w.plan.Missing
	path := w.choose("Locate " + filepath.Base(source))
	if path == "" {
		return
	}
	w.logger.Info("Selected replacement", "source", source, "target", path)
	w.plan.Locate(path)
	w.check()
}

func (w *wizard) check() {
	if !w.configure() {
		return
	}
	w.confirmed = false
	initial := w.snapshot()
	region := yui.NewRegion(w.verification(initial, true))
	w.runWorker("Checking media files...", func() yui.Component { return w.mediaView(region) }, func(ctx context.Context) error {
		progress := initial
		progress.missing = 0
		return w.plan.CheckProgress(ctx, w.logger, func(n int, row app.MediaRow) error {
			previous := progress.verified
			progress.verified = n
			if n <= len(progress.rows) {
				progress.rows[n-1] = row
			} else if n*100/progress.total == previous*100/progress.total {
				return nil
			}
			snapshot := progress
			return w.ui.Post(ctx, func() { w.ui.ShowError("Media progress", region.Replace(w.verification(snapshot, true))) })
		})
	}, func(err error) {
		if err != nil {
			w.show(2)
			w.ui.ShowError("Check media", err)
			return
		}
		if w.plan.Missing == "" {
			w.show(3)
			return
		}
		w.show(2)
		w.locate()
	})
}

func (w *wizard) advance() {
	if !w.configure() {
		return
	}
	if w.plan.Verified == w.plan.Count() || w.confirmed {
		w.show(3)
		return
	}
	w.show(2)
	msg := w.status() + "\nContinue with the current paths? Unverified files may appear offline in Resolve."
	w.ui.ShowError("Confirm missing media", w.ui.ShowDialog("Media validation incomplete", yui.Text(msg), nil,
		yui.DialogAction{Label: "Go back", Default: true},
		yui.DialogAction{Label: "Continue anyway", Action: func() { w.confirmed = true; w.show(3) }}))
}

func (w *wizard) output() string { return filepath.Join(w.dir.Get(), w.name.Get()) }

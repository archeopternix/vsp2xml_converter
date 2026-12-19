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
	return ui.RunWindow(yui.Window("VSP2XML   |   DaVinci Resolve").
		Appearance(yui.AppearanceOptions{Profile: yui.System, Mode: yui.SystemMode, SystemAccent: true}).
		Size(860, 640).OnClose(func() bool { return !w.busy }).Children(w.view()))
}

func (w *wizard) show(step int) {
	w.step = step
	w.ui.ShowError("Display workflow", w.ui.SetContent(w.view()))
}

// The busy view owns no editable fields. Only the worker touches project data until Post.
func (w *wizard) work(label string, fn func(context.Context) error, done func(error)) {
	if w.busy {
		return
	}
	w.busy = true
	progress := yui.Row().Padding(32).Gap(12).Children(
		yui.Indicator(28, yui.NewValue(0.0), true), yui.Text(label).Size(20).Bold())
	if err := w.ui.SetContent(progress); err != nil {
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

func (w *wizard) view() yui.Component {
	var titles []yui.Component
	for i, title := range []string{"Project", "Output", "Media", "Export"} {
		t := yui.Text(fmt.Sprintf("%d   %s", i+1, title)).Size(16)
		if i == min(w.step, 3) {
			t.Bold()
		}
		titles = append(titles, t)
	}
	parts := []yui.Component{yui.Row().Gap(24).Children(titles...), yui.Separator()}
	var body []yui.Component
	switch w.step {
	case 0:
		space := func() yui.Component { return yui.Expanded(yui.Box(yui.BoxStyle{})) }
		center := func(child yui.Component) yui.Component {
			return yui.Row().Children(space(), child, space())
		}
		drop := yui.Box(yui.BoxStyle{Align: yui.Center, Surface: yui.AccentTint, Border: true, Radius: 10, Gap: 10},
			space(), center(yui.Text("Drop a project file here").Size(22).Bold()), center(yui.Text("VideoStudio (.vsp), Premiere Elements (.prel) or JSON")),
			center(w.action("open", "Open project", func() {
				if path := w.choose("Open project", ".vsp", ".prel", ".json"); path != "" {
					w.open(path)
				}
			})), space())
		parts = append(parts, yui.Expanded(drop))
		if w.input != "" {
			parts = append(parts, yui.Box(yui.BoxStyle{Border: true, Radius: 8, PaddingX: 16, PaddingY: 12, Gap: 6},
				yui.Text(w.input).Bold(), yui.Text(fmt.Sprintf("%d clips     %d media sources     %d warnings", len(w.doc.Clips), w.plan.Count(), len(w.doc.Warnings)))))
		}
	case 1:
		body = []yui.Component{yui.Text("Choose the output location").Size(24).Bold(),
			yui.BoundLabel(w.dir), yui.DirectoryPicker(w.ui, "Choose another directory...", w.dir).Button(),
			yui.TextField("Output filename").Bind(w.name)}
	case 2:
		body = []yui.Component{yui.Text("Adjust video filenames").Size(24).Bold(),
			yui.TextField("Filename addon").Bind(w.addon).Placeholder("_enhanced"),
			yui.TextField("New extension").Bind(w.ext).Placeholder(".mov"),
			yui.TextFunc(func() string {
				p := app.MediaPlan{Addon: w.addon.Get(), Extension: w.ext.Get()}
				return "Example:   test.avi   →   " + p.Target("test.avi", true)
			}, yui.Observe(w.addon), yui.Observe(w.ext)), yui.Separator(),
			yui.TextFunc(func() string {
				if w.changed() {
					return "Settings changed. Check files to validate the new paths."
				}
				return w.status()
			}, yui.Observe(w.addon), yui.Observe(w.ext)),
			yui.ProgressBar(yui.NewValue(float64(w.plan.Verified) / float64(max(1, w.plan.Count()))))}
		if w.plan.Missing != "" {
			body = append(body, yui.Text("File not found").Bold(), yui.Text(w.plan.Missing), yui.Button("Locate...").OnClick(w.locate))
		}
	case 3:
		body = []yui.Component{yui.Text("Ready to export").Size(24).Bold(), yui.Text(w.input), yui.Text("Save as").Bold(), yui.Text(w.output()), yui.Text(w.status())}
		if w.plan.Verified < w.plan.Count() {
			body = append(body, yui.Text("Unverified files may appear offline in Resolve."))
		}
	case 4:
		body = []yui.Component{yui.Text("Conversion complete").Size(24).Bold(), yui.Text(w.result)}
	}
	if len(body) > 0 {
		parts = append(parts, yui.Expanded(yui.Scroll().Gap(14).Children(body...)))
	}
	parts = append(parts, yui.Separator(), w.bar())
	return yui.Column().Align(yui.Stretch).Padding(20).Gap(12).Children(parts...)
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
	w.work("Checking media files...", func(ctx context.Context) error { return w.plan.Check(ctx, w.logger) }, func(err error) {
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

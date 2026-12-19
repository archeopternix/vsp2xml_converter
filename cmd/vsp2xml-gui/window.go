package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"

	yui "github.com/archeopternix/goyui"
	"github.com/archeopternix/vsp2xml/internal/app"
	"github.com/archeopternix/vsp2xml/internal/project"
)

type wizard struct {
	ui                    *yui.App
	picker                *yui.PathPicker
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
	input := yui.NewValue("")
	w.picker = yui.FilePicker(ui, "Open project...", input, ".vsp", ".prel", ".json")
	defer w.picker.AcceptWindowDrops(func() bool { return !w.busy })()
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
	steps := []string{"Project", "Output", "Media", "Export"}
	header := yui.Row().Gap(24)
	var titles []yui.Component
	for i, title := range steps {
		t := yui.Text(fmt.Sprintf("%d   %s", i+1, title)).Size(16)
		if i == w.step {
			t.Bold()
		}
		titles = append(titles, t)
	}
	parts := []yui.Component{header.Children(titles...), yui.Separator()}
	var nav []yui.Component
	if w.step > 0 {
		nav = append(nav, yui.Button("Back").OnClick(func() { w.show(w.step - 1) }))
	}
	next := func(label string, fn func()) { nav = append(nav, yui.Button(label).Primary().OnClick(fn)) }
	summary := fmt.Sprintf("%d clips     %d media sources     %d warnings", len(w.doc.Clips), w.plan.Count, len(w.doc.Warnings))
	switch w.step {
	case 0:
		parts = append(parts, yui.Text("Open a project").Size(24).Bold(), yui.Panel().Padding(22).Gap(14).Children(
			yui.Text("Drop a VideoStudio, Premiere Elements or JSON project here."), w.picker.Button()))
		if w.input != "" {
			parts = append(parts, yui.Text(w.input), yui.Text(summary))
			next("Next", func() { w.show(1) })
		}
	case 1:
		parts = append(parts, yui.Text("Choose the output location").Size(24).Bold(),
			yui.BoundLabel(w.dir), yui.DirectoryPicker(w.ui, "Choose another directory...", w.dir).Button(),
			yui.TextField("Output filename").Bind(w.name))
		next("Next", func() {
			name := w.name.Get()
			if !filepath.IsLocal(name) || strings.ContainsAny(name, `<>:"/\|?*`) || !strings.EqualFold(filepath.Ext(name), ".fcpxml") || len(name) <= len(".fcpxml") {
				w.ui.Alert("Invalid filename", "Enter a filename ending in .fcpxml without a directory.")
				return
			}
			w.check(false, false)
		})
	case 2:
		parts = append(parts, yui.Text("Adjust video filenames").Size(24).Bold(),
			yui.TextField("Filename addon").Bind(w.addon).Placeholder("_enhanced"),
			yui.TextField("New extension").Bind(w.ext).Placeholder(".mov"),
			yui.TextFunc(func() string {
				p := app.MediaPlan{Addon: w.addon.Get(), Extension: w.ext.Get()}
				return "Example:   test.avi   →   " + p.Target("test.avi", true)
			}, yui.Observe(w.addon), yui.Observe(w.ext)))
		nav = append(nav, yui.Button("Check files").OnClick(func() { w.check(false, true) }))
		next("Next", func() { w.check(true, false) })
	case 3:
		parts = append(parts, yui.Text("Ready to export").Size(24).Bold(), yui.Text(w.input), yui.Text("Save as").Bold(),
			yui.Text(w.output()), yui.Text(summary), yui.Text(fmt.Sprintf("%d found     %d missing", w.plan.Count-len(w.plan.Missing), len(w.plan.Missing))))
		if len(w.plan.Missing) > 0 {
			parts = append(parts, yui.Text("Missing references will keep their current paths and may appear offline in Resolve."))
		}
		next("Write FCPXML", w.confirm)
	}
	parts = append(parts, yui.Row().Gap(12).Children(nav...))
	if w.step == 2 {
		parts = append(parts, yui.Separator(), yui.TextFunc(func() string {
			if w.plan.Addon != w.addon.Get() || w.plan.Extension != w.ext.Get() {
				return "Settings changed. Check files to update the list."
			}
			if len(w.plan.Missing) == 0 {
				return "All media files found."
			}
			return fmt.Sprintf("%d missing files", len(w.plan.Missing))
		}, yui.Observe(w.addon), yui.Observe(w.ext)).Bold())
		for _, path := range w.plan.Missing {
			parts = append(parts, yui.Panel().Padding(10).Gap(6).Children(yui.Text(path), yui.Button("Locate...").OnClick(func() { w.locate(path) })))
		}
	}
	return yui.Scroll().Padding(26).Gap(18).Children(parts...)
}

func (w *wizard) locate(source string) {
	path := yui.NewValue("")
	if err := yui.FilePicker(w.ui, "Locate "+filepath.Base(source), path).Choose(); err != nil {
		w.ui.ShowError("Locate media", err)
		return
	}
	if path.Get() == "" {
		return
	}
	w.confirmed = false
	w.plan.Locate(source, path.Get())
	w.logger.Info("Selected replacement", "source", source, "target", path.Get())
	w.check(false, false)
}

func (w *wizard) check(advance, refresh bool) {
	addon, ext := w.addon.Get(), w.ext.Get()
	if addon != w.plan.Addon || ext != w.plan.Extension {
		w.confirmed = false
	} else if advance && w.plan.Ready {
		w.advance()
		return
	}
	previous := w.plan.Missing
	w.work("Checking media files...", func(ctx context.Context) error {
		return w.plan.Resolve(ctx, addon, ext, refresh, w.logger)
	}, func(err error) {
		if !slices.Equal(previous, w.plan.Missing) {
			w.confirmed = false
		}
		if err != nil || !advance {
			w.show(2)
			w.ui.ShowError("Check media", err)
			return
		}
		if len(w.plan.Missing) > 0 && !w.confirmed {
			w.show(2)
		}
		w.advance()
	})
}

func (w *wizard) advance() {
	if len(w.plan.Missing) == 0 || w.confirmed {
		w.show(3)
		return
	}
	msg := fmt.Sprintf("%d of %d files could not be found.\nTheir current paths will be exported. These files may appear offline in Resolve.", len(w.plan.Missing), w.plan.Count)
	w.ui.ShowError("Confirm missing media", w.ui.ShowDialog("Missing media files", yui.Text(msg), nil,
		yui.DialogAction{Label: "Go back", Default: true, Action: func() {}},
		yui.DialogAction{Label: "Continue anyway", Action: func() { w.confirmed = true; w.show(3) }}))
}

func (w *wizard) output() string { return filepath.Join(w.dir.Get(), w.name.Get()) }

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/archeopternix/vsp2xml/internal/app"
)

func (w *wizard) confirm() {
	output := w.output()
	_, err := os.Lstat(output)
	switch {
	case os.IsNotExist(err):
		w.export(output)
	case err != nil:
		w.ui.ShowError("Cannot check output", err)
	default:
		w.ui.ShowError("Confirm overwrite", w.ui.Confirm("Replace existing file?", output, func(ok bool) {
			if ok {
				w.export(output)
			}
		}))
	}
}

func (w *wizard) export(output string) {
	var logPath string
	var logErr error
	var warnings int
	w.work("Writing FCPXML...", func(ctx context.Context) error {
		w.logger.Info("Export", "output", output, "addon", w.plan.Addon, "extension", w.plan.Extension)
		doc := w.plan.Apply(w.doc, w.logger)
		data, err := app.Encode(&doc, true, false, "")
		warnings = len(doc.Warnings)
		if err == nil {
			err = app.Write(w.input, output, data)
		}
		for _, warning := range doc.Warnings {
			w.logger.Warn(warning.Message, "code", warning.Code)
		}
		if err != nil {
			w.logger.Error("Export failed", "error", err)
		} else {
			w.logger.Info("Conversion complete")
		}
		logPath, logErr = saveLog(output, w.history.Bytes())
		return err
	}, func(err error) {
		message := "\nLog: " + logPath
		if logErr != nil {
			message = "\nCould not save log: " + logErr.Error()
		}
		if err != nil {
			w.show(3)
			w.ui.Alert("Export failed", err.Error()+message)
			return
		}
		title := "Conversion successful"
		if warnings > 0 || w.plan.Verified < w.plan.Count() || logErr != nil {
			title = "Conversion completed with warnings"
		}
		w.result = fmt.Sprintf("%s\n%d conversion warnings\n%s%s", output, warnings, w.status(), message)
		w.show(4)
		w.ui.Alert(title, w.result)
	})
}

func saveLog(output string, data []byte) (string, error) {
	name := strings.TrimSuffix(filepath.Base(output), filepath.Ext(output)) + time.Now().Format("_20060102_150405.000000000.log")
	path := filepath.Join(filepath.Dir(output), name)
	err := os.WriteFile(path, data, 0600)
	if err == nil {
		return path, nil
	}
	dir, e := os.UserCacheDir()
	if e != nil {
		return "", errors.Join(err, e)
	}
	dir = filepath.Join(dir, "vsp2xml", "logs")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return "", errors.Join(err, e)
	}
	path = filepath.Join(dir, name)
	return path, os.WriteFile(path, data, 0600)
}

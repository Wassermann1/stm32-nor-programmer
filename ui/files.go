package ui

import (
	"io"
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
)

// dataProvider - wrap interface to save binding data
type dataProvider interface {
	Get() ([]byte, error)
}
type stringProvider struct {
	b binding.String
}

func (p stringProvider) Get() ([]byte, error) {
	s, err := p.b.Get()
	return []byte(s), err
}

/* File operations */

func (view *window) openFile(a fyne.App) {
	w := a.NewWindow("Open File")
	w.CenterOnScreen()
	w.Resize(fyne.NewSize(800, 600))
	w.Show()
	fileOpen := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		defer w.Close()
		if err != nil {
			slog.Error("ERROR opening file:", "err", err)
			return
		}
		if reader == nil {
			return
		}
		defer func() {
			if cerr := reader.Close(); cerr != nil {
				slog.Error("ERROR closing file:", "err", cerr)
				dialog.ShowError(cerr, w)
			}
		}()

		data, err := io.ReadAll(reader)
		if err != nil {
			slog.Error("ERROR reading from file:", "err", err)
			dialog.ShowError(err, w)
			return
		}
		if err = view.tableData.Set(data); err != nil {
			slog.Error("ERROR setting dump data:", "err", err)
			dialog.ShowError(err, w)
			return
		}
		flash, err := view.currentFlash.Get()
		if err == nil && flash != nil {
			view.writeDumpButton.Enable()
		}
	}, w)
	fileOpen.Resize(fyne.NewSize(800, 600))
	fileOpen.Show()
}

func (view *window) saveAs(a fyne.App, data dataProvider) {
	w := a.NewWindow("Save File")
	w.CenterOnScreen()
	w.Resize(fyne.NewSize(800, 600))
	w.Show()
	fileSave := dialog.NewFileSave(
		func(writer fyne.URIWriteCloser, err error) {
			defer w.Close()
			if err != nil {
				slog.Error("ERROR saving file:", "err", err)
				return
			}
			if writer == nil {
				return
			}

			defer func() {
				if cerr := writer.Close(); cerr != nil {
					slog.Error("ERROR closing file:", "err", cerr)
					dialog.ShowError(cerr, w)
				}
			}()

			bytes, err := data.Get()
			if err != nil {
				slog.Error("ERROR getting data:", "err", err)
				dialog.ShowError(err, w)
				return
			}

			_, err = writer.Write(bytes)
			if err != nil {
				slog.Error("ERROR writing to file:", "err", err)
				dialog.ShowError(err, w)
				return
			}

			slog.Info("File saved", "path", writer.URI().Path(), "bytes", len(bytes))
		}, w,
	)

	fileSave.Resize(fyne.NewSize(800, 600))
	fileSave.Show()
}

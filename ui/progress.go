package ui

import (
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"app/flash_ops"
)

func runTransfer(w fyne.Window, title, icon, initial string, work func(func(flashops.Progress)) error, done func()) {
	bar := widget.NewProgressBar()
	label := widget.NewLabel(initial)
	label.TextStyle.Monospace = true
	progressDialog := dialog.NewCustomWithoutButtons(title, container.NewVBox(label, bar), w)
	progressDialog.Resize(fyne.NewSize(460, 150))
	progressDialog.Show()
	go func() {
		err := work(func(u flashops.Progress) {
			fyne.Do(func() {
				bar.SetValue(u.Fraction)
				label.SetText(icon + " " + u.Status)
			})
		})
		fyne.Do(func() {
			progressDialog.Dismiss()
			if err != nil {
				slog.Error(title, "err", err)
				dialog.ShowError(err, w)
				return
			}
			done()
		})
	}()
}

package ui

import (
	"fmt"
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"app/flash_ops"
)

func (view *window) chipErase(w fyne.Window) {
	slog.Info("Erasing chip...")
	flash, err := view.currentFlash.Get()
	if err != nil || flash == nil || view.port == nil {
		dialog.ShowError(fmt.Errorf("connect and identify the NOR first"), w)
		return
	}
	label := widget.NewLabel("Erasing chip...")
	status := widget.NewLabel("📥 " + flashops.ReadProgress(0, flash.Capacity, 0).Status)
	status.TextStyle.Monospace = true
	bar := widget.NewProgressBar()
	check := container.NewVBox(status, bar)
	check.Hide()
	progress := dialog.NewCustomWithoutButtons("Chip Erase", container.NewVBox(label, check), w)
	progress.Resize(fyne.NewSize(460, 180))
	progress.Show()

	device := flashops.New(view.port)
	go func() {
		err := device.Erase()
		eraseFailed := err != nil
		if err == nil {
			fyne.Do(func() {
				label.SetText("Checking the entire chip for 0xFF...")
				check.Show()
			})
			slog.Info("Checking erase", "bytes", flash.Capacity)
			err = device.VerifyErase(flash.Capacity, func(update flashops.Progress) {
				fyne.Do(func() {
					status.SetText("📥 " + update.Status)
					bar.SetValue(update.Fraction)
				})
			})
		}
		fyne.Do(func() {
			progress.Dismiss()
			if err != nil {
				slog.Error("ERROR erasing chip", "err", err)
				if eraseFailed {
					view.closeDevice(w)
					view.getPorts()
					err = fmt.Errorf("%w\nReconnect and read the chip before retrying.", err)
				}
				dialog.ShowError(err, w)
			} else {
				info := "✅ Chip erased and verified!"
				slog.Info(info)
				dialog.ShowInformation("Success", info, w)
			}
		})
	}()
}

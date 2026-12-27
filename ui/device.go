package ui

import (
	"fmt"
	"log/slog"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"app/flash_ops"
)

func (view *window) deviceInfo(w fyne.Window) {
	flash, err := view.currentFlash.Get()
	if err != nil {
		slog.Error("ERROR getting current flash:", "err", err)
		dialog.ShowError(err, w)
		return
	}

	if flash == nil {
		return
	}
	form := widget.NewForm(
		widget.NewFormItem("Flash name", widget.NewLabel(flash.Name)),
		widget.NewFormItem("Capacity", widget.NewLabel(strconv.Itoa(flash.Capacity)+" bytes")),
		widget.NewFormItem("DeviceID 1", widget.NewLabel(flash.DeviceID)),
		widget.NewFormItem("DeviceID 2", widget.NewLabel(flash.DeviceID2)),
		widget.NewFormItem("DeviceID 3", widget.NewLabel(flash.DeviceID3)),
	)

	// Показываем диалог
	content := container.NewPadded(form)
	d := dialog.NewCustom("Device Info", "Close", content, w)
	d.Resize(fyne.NewSize(350, 200))
	d.Show()
}

func (view *window) readID(w fyne.Window) {
	if view.port == nil {
		dialog.ShowError(fmt.Errorf("port not open"), w)
		return
	}
	device := flashops.New(view.port)
	flash, err := device.Identify()
	if err != nil {
		slog.Error("ERROR reading ID", "err", err)
		dialog.ShowError(err, w)
		return
	}
	info, err := device.Configure(flash)
	if err != nil {
		slog.Error("ERROR setting timings", "err", err)
		dialog.ShowError(err, w)
		return
	}
	if err = view.currentFlash.Set(flash); err != nil {
		slog.Error("ERROR setting current flash", "err", err)
		dialog.ShowError(err, w)
		return
	}

	fyne.Do(func() {
		view.deviceInfoMenu.Disabled = false
		view.readDumpButton.Enable()
		view.eraseChipButton.Enable()
	})
	data, err := view.tableData.Get()
	if err == nil && data != nil {
		view.writeDumpButton.Enable()
	}

	slog.Info("FSMC timings applied successfully")
	slog.Info(info)
	info1 := fmt.Sprintf("✔ Detected %s", flash.Name)
	info2 := fmt.Sprintf("Total size: %d Kbytes", (flash.Capacity / 1024))
	slog.Info(info1)
	slog.Info(info2)
	dialog.ShowInformation("Info", info1+"\n"+info2, w)
}

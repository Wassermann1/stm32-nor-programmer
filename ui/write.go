package ui

import (
	"fmt"
	"log/slog"

	"fyne.io/fyne/v2"

	"fyne.io/fyne/v2/dialog"

	"app/flash_ops"
)

func (view *window) writeFirmware(w fyne.Window) {
	if view.port == nil {
		dialog.ShowError(fmt.Errorf("port not open"), w)
		return
	}

	data, err := view.tableData.Get()
	if err != nil {
		dialog.ShowError(fmt.Errorf("error getting dump data: %w", err), w)
		return
	}

	flash, err := view.currentFlash.Get()
	if err != nil || flash == nil {
		dialog.ShowError(fmt.Errorf("no supported NOR connected"), w)
		return
	}

	if len(data)%2 != 0 {
		dialog.ShowError(fmt.Errorf("16-bit NOR requires an even number of bytes"), w)
		return
	}
	if len(data) > flash.Capacity {
		dialog.ShowError(fmt.Errorf("firmware size (%d) exceeds NOR capacity (%d)", len(data), flash.Capacity), w)
		return
	}

	device := flashops.New(view.port)
	initial := "📤 " + flashops.WriteProgress(0, len(data), 0, 0).Status
	runTransfer(w, "Writing Firmware", "📤", initial, func(report func(flashops.Progress)) error {
		return device.Write(data, flash, report)
	}, func() {
		slog.Info("Firmware write completed!")
		dialog.ShowInformation("Success", "✅ Firmware written successfully!", w)
		view.verifyDumpButton.Enable()
	})
}

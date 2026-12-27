package ui

import (
	"fmt"
	"log/slog"

	"fyne.io/fyne/v2"

	"fyne.io/fyne/v2/dialog"

	"app/flash_ops"
)

func (view *window) readDumpBinary(w fyne.Window) {
	flash, err := view.currentFlash.Get()
	if err != nil || flash == nil || view.port == nil {
		dialog.ShowError(fmt.Errorf("connect supported NOR first"), w)
		return
	}
	device := flashops.New(view.port)
	var data []byte
	runTransfer(w, "Reading Dump", "📥", "📥 Preparing to read...", func(report func(flashops.Progress)) error {
		var err error
		data, err = device.Read(flash.Capacity, report)
		return err
	}, func() {
		if err := view.tableData.Set(data); err != nil {
			dialog.ShowError(err, w)
			return
		}
		slog.Info("Binary dump complete!", "bytes", len(data), "allFF", flashops.FirstNonFF(data) == -1)
		dialog.ShowInformation("Read finished", fmt.Sprintf("✅ Binary dump complete!\nRead %d bytes", len(data)), w)
	})
}

func (view *window) verifyDump(w fyne.Window) {
	if view.port == nil {
		slog.Error("ERROR verifying dump: port not open")
		dialog.ShowError(fmt.Errorf("port not open"), w)
		return
	}

	original, err := view.tableData.Get()
	if err != nil || len(original) == 0 {
		slog.Error("ERROR verifying dump: no firmware data in memory")
		dialog.ShowError(fmt.Errorf("no firmware data in memory"), w)
		return
	}

	flash, err := view.currentFlash.Get()
	if err != nil || flash == nil {
		slog.Error("ERROR verifying dump: connect supported NOR first")
		dialog.ShowError(fmt.Errorf("connect supported NOR first"), w)
		return
	}

	if len(original) > flash.Capacity {
		slog.Error("ERROR verifying dump: firmware size exceeds flash capacity")
		dialog.ShowError(fmt.Errorf("firmware size (%d) exceeds flash capacity (%d)",
			len(original), flash.Capacity), w)
		return
	}

	device := flashops.New(view.port)
	runTransfer(w, "Verifying Dump", "🔍", "🔍 Preparing verification...", func(report func(flashops.Progress)) error {
		return device.Verify(original, report)
	}, func() {
		slog.Info("Verification successful!", "bytes", len(original))
		dialog.ShowInformation("Success", fmt.Sprintf("✅ Verification successful!\n%d bytes matched", len(original)), w)
	})
}

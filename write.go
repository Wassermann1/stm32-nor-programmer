package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

const (
	chunkSize    = 512
	writeTimeout = 100 * time.Second
	readTimeout  = 3 * time.Second
)

// WriteFirmware - write currently load binary to NOR
func WriteFirmware(w fyne.Window) {
	if Port == nil {
		dialog.ShowError(fmt.Errorf("port not open"), w)
		return
	}

	data, err := TableData.Get()
	if err != nil {
		dialog.ShowError(fmt.Errorf("error getting dump data: %w", err), w)
		return
	}

	flash, err := CurrentFlash.Get()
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

	progBar := widget.NewProgressBar()
	progBar.Min = 0
	progBar.Max = 1
	progBar.Value = 0

	statusLabel := widget.NewLabel(writeProgress(0, len(data), 0, 0).status)
	statusLabel.TextStyle.Monospace = true

	progressContent := container.NewVBox(
		statusLabel,
		progBar,
	)

	progressDialog := dialog.NewCustomWithoutButtons("Writing Firmware", progressContent, w)
	progressDialog.Resize(fyne.NewSize(460, 150))
	progressDialog.Show()

	go func() {
		err := doWriteFirmware(data, flash, func(update progressUpdate) {
			fyne.Do(func() {
				statusLabel.SetText(update.status)
				progBar.SetValue(update.progress)
			})
		})

		fyne.Do(func() {
			progressDialog.Dismiss()

			if err != nil {
				slog.Error("ERROR writing firmware", "err", err)
				dialog.ShowError(err, w)
			} else {
				slog.Info("Firmware write completed!")
				dialog.ShowInformation("Success", "✅ Firmware written successfully!", w)
				VerifyDumpButton.Enable()
			}
		})
	}()
}

func writeProgress(written, total, delta int, elapsed time.Duration) progressUpdate {
	var speed, fraction float64
	if elapsed > 0 {
		speed = float64(delta) / elapsed.Seconds() / 1024
	}
	if total > 0 {
		fraction = float64(written) / float64(total)
	}
	return progressUpdate{
		progress: fraction,
		status:   fmt.Sprintf("📤 %.1f KB/s • %d / %d bytes", speed, written, total),
	}
}

func doWriteFirmware(data []byte, flash *NOR_Flash, report func(progressUpdate)) error {
	if Port == nil {
		return fmt.Errorf("port not open")
	}

	totalChunks := (len(data) + chunkSize - 1) / chunkSize
	info := fmt.Sprintf("Starting firmware write: %d bytes in %d chunk(s)", len(data), totalChunks)
	slog.Info(info)

	if len(data) == 0 || len(data)%2 != 0 || flash == nil || len(data) > flash.Capacity {
		return fmt.Errorf("invalid firmware size")
	}
	checked, err := checkedCDC(Port)
	if err != nil {
		return err
	}

	lastReport, lastWritten := time.Now(), 0
	for addr := 0; addr < len(data); addr += chunkSize {
		end := addr + chunkSize
		if end > len(data) {
			end = len(data)
		}
		if err := programBlock(Port, addr, data[addr:end], checked); err != nil {
			return fmt.Errorf("write at 0x%x: %w", addr, err)
		}

		// Count only acknowledged bytes, including a short final block.
		now := time.Now()
		if report != nil && (now.Sub(lastReport) >= 500*time.Millisecond || end == len(data)) {
			report(writeProgress(end, len(data), end-lastWritten, now.Sub(lastReport)))
			lastReport, lastWritten = now, end
		}
	}

	slog.Info("Resetting flash to read mode... ")
	if err := writeAll(Port, []byte("RESET_FLASH\r\n")); err != nil {
		return err
	}
	if err := expectLine(bufio.NewReader(idleReader{Port, readTimeout}), "OK"); err != nil {
		return err
	}
	slog.Info("Write done")
	return nil
}

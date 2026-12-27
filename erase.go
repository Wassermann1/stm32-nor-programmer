package main

import (
	"bufio"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func ChipErase(w fyne.Window) {
	slog.Info("Erasing chip...")
	flash, err := CurrentFlash.Get()
	if err != nil || flash == nil || Port == nil {
		dialog.ShowError(fmt.Errorf("connect and identify the NOR first"), w)
		return
	}
	label := widget.NewLabel("Erasing chip...")
	status := widget.NewLabel(readProgress(0, flash.Capacity, 0).status)
	status.TextStyle.Monospace = true
	bar := widget.NewProgressBar()
	check := container.NewVBox(status, bar)
	check.Hide()
	progress := dialog.NewCustomWithoutButtons("Chip Erase", container.NewVBox(label, check), w)
	progress.Resize(fyne.NewSize(460, 180))
	progress.Show()

	go func() {
		err := doChipErase()
		if err == nil {
			fyne.Do(func() {
				label.SetText("Checking the entire chip for 0xFF...")
				check.Show()
			})
			slog.Info("Checking erase", "bytes", flash.Capacity)
			err = verifyErase(flash.Capacity, func(update progressUpdate) {
				fyne.Do(func() {
					status.SetText(update.status)
					bar.SetValue(update.progress)
				})
			})
		}
		fyne.Do(func() {
			progress.Dismiss()
			if err != nil {
				slog.Error("ERROR erasing chip", "err", err)
				dialog.ShowError(err, w)
			} else {
				info := "✅ Chip erased and verified!"
				slog.Info(info)
				dialog.ShowInformation("Success", info, w)
			}
		})
	}()
}

func verifyErase(capacity int, report func(progressUpdate)) error {
	dump, err := readDumpWithProgress(capacity, report)
	if err != nil {
		return fmt.Errorf("erase not verified: %w", err)
	}
	if i := firstNonFF(dump); i >= 0 {
		return fmt.Errorf("erase check failed at 0x%08X: got 0x%02X, expected 0xFF", i, dump[i])
	}
	return nil
}

func doChipErase() error {
	if Port == nil {
		return fmt.Errorf("port not open")
	}

	if err := writeAll(Port, []byte("CHIP_ERASE\r\n")); err != nil {
		return fmt.Errorf("send command: %w", err)
	}

	reader := bufio.NewReader(Port)
	deadline := time.Now().Add(300 * time.Second)

	for time.Now().Before(deadline) {
		line, err := reader.ReadString('\n')
		if err != nil {
			if strings.Contains(err.Error(), "no data") ||
				strings.Contains(err.Error(), "timeout") ||
				err == io.EOF {
				time.Sleep(100 * time.Millisecond)
				continue
			}
			return fmt.Errorf("read error: %w", err)
		}

		line = strings.TrimSpace(line)

		if line == "ChipErase SUCCESS" {
			return nil
		}
		if strings.Contains(line, "ERROR") {
			return fmt.Errorf("chip erase failed: device returned ERROR")
		}
	}

	return fmt.Errorf("timeout after 300 seconds")
}

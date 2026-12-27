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

// ReadDumpBinary - reading n bytes from NOR memory. n = currently selected flash capacity
func ReadDumpBinary(w fyne.Window) {
	if Port == nil {
		slog.Error("ERROR reading dump: port not open")
		dialog.ShowError(fmt.Errorf("port not open"), w)
		return
	}
	flash, err := CurrentFlash.Get()
	if err != nil || flash == nil {
		slog.Error("ERROR reading dump: no flash info", "err", err)
		dialog.ShowError(fmt.Errorf("connect supported NOR first"), w)
		return
	}

	progBar := widget.NewProgressBar()
	progBar.Min = 0
	progBar.Max = 1
	progBar.Value = 0
	statusLabel := widget.NewLabel("📥 Preparing to read...")
	statusLabel.TextStyle.Monospace = true

	progressContent := container.NewVBox(
		statusLabel,
		progBar,
	)

	progressDialog := dialog.NewCustomWithoutButtons("Reading Dump", progressContent, w)
	progressDialog.Resize(fyne.NewSize(400, 150))
	progressDialog.Show()

	progChan := make(chan progressUpdate, 10)
	resultChan := make(chan readResult, 1)

	go func() {
		dump, err := doReadDumpBinary(flash.Capacity, progChan)
		resultChan <- readResult{data: dump, err: err}
		close(progChan)
	}()

	go func() {
		for {
			select {
			case upd, ok := <-progChan:
				if !ok {
					return
				}
				fyne.Do(func() {
					progBar.SetValue(upd.progress)
					if upd.status != "" {
						statusLabel.SetText(upd.status)
					}
				})
			case <-time.After(10 * time.Minute):
				fyne.Do(func() {
					progressDialog.Dismiss()
					slog.Error("ERROR reading dump: operation timeout")
					dialog.ShowError(fmt.Errorf("read operation timeout"), w)
				})
				return
			}
		}
	}()

	go func() {
		result := <-resultChan

		fyne.Do(func() {
			progressDialog.Dismiss()

			if result.err != nil {
				slog.Error("ERROR reading dump", "err", result.err)
				dialog.ShowError(result.err, w)
			} else {
				if err := TableData.Set(result.data); err != nil {
					slog.Error("ERROR storing dump", "err", err)
					dialog.ShowError(fmt.Errorf("error storing dump: %w", err), w)
					return
				}

				slog.Info("Binary dump complete!", "bytes", len(result.data), "allFF", firstNonFF(result.data) == -1)
				dialog.ShowInformation("Read finished", fmt.Sprintf("✅ Binary dump complete!\nRead %d bytes", len(result.data)), w)
			}
		})
	}()
}

func doReadDumpBinary(capacity int, progChan chan<- progressUpdate) ([]byte, error) {
	if progChan == nil {
		return readDumpWithProgress(capacity, nil)
	}
	return readDumpWithProgress(capacity, func(update progressUpdate) {
		select {
		case progChan <- update:
		default:
		}
	})
}

func readProgress(read, capacity int, elapsed time.Duration) progressUpdate {
	var speed float64
	if elapsed > 0 {
		speed = float64(read) / elapsed.Seconds() / 1024
	}
	return progressUpdate{
		progress: float64(read) / float64(capacity),
		status:   fmt.Sprintf("📥 %.1f KB/s • %d / %d bytes", speed, read, capacity),
	}
}

func readDumpWithProgress(capacity int, report func(progressUpdate)) ([]byte, error) {
	if Port == nil {
		return nil, fmt.Errorf("port not open")
	}

	slog.Info("Starting dump", "expected capacity", capacity)
	if capacity <= 0 || capacity%2 != 0 || capacity > 64<<20 {
		return nil, fmt.Errorf("invalid 16-bit dump length: %d", capacity)
	}
	checked, err := checkedCDC(Port)
	if err != nil {
		return nil, err
	}
	dump := make([]byte, capacity)
	var reader *bufio.Reader
	if !checked {
		reader = bufio.NewReaderSize(idleReader{Port, 5 * time.Second}, 32768)
		if err := writeAll(Port, []byte(fmt.Sprintf("READ_FULL %d\r\n", capacity))); err != nil {
			return nil, err
		}
		if err := expectLine(reader, "START_DUMP"); err != nil {
			return nil, err
		}
	}
	read := 0
	startTime := time.Now()
	lastReport := startTime

	for read < capacity {
		end := min(read+readBlockSize, capacity)
		if checked {
			err = readChecked(Port, read, dump[read:end])
		} else {
			_, err = io.ReadFull(reader, dump[read:end])
		}
		if err != nil {
			return nil, fmt.Errorf("read at byte %d: %w", read, err)
		}
		read = end
		now := time.Now()
		if report != nil && read < capacity && now.Sub(lastReport) >= 500*time.Millisecond {
			report(readProgress(read, capacity, now.Sub(startTime)))
			lastReport = now
		}
	}

	if !checked {
		if err := expectLine(reader, "END_DUMP"); err != nil {
			return nil, fmt.Errorf("dump end after %d bytes: %w", read, err)
		}
	}
	if report != nil {
		report(readProgress(read, capacity, time.Since(startTime)))
	}
	return dump, nil
}

// VerifyDump - reads NOR dump and compares it with currently open dump
func VerifyDump(w fyne.Window) {
	if Port == nil {
		slog.Error("ERROR verifying dump: port not open")
		dialog.ShowError(fmt.Errorf("port not open"), w)
		return
	}

	original, err := TableData.Get()
	if err != nil || len(original) == 0 {
		slog.Error("ERROR verifying dump: no firmware data in memory")
		dialog.ShowError(fmt.Errorf("no firmware data in memory"), w)
		return
	}

	flash, err := CurrentFlash.Get()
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

	progBar := widget.NewProgressBar()
	progBar.Min, progBar.Max = 0, 1

	statusLabel := widget.NewLabel("🔍 Preparing verification...")
	statusLabel.TextStyle.Monospace = true

	progressContent := container.NewVBox(statusLabel, progBar)
	progressDialog := dialog.NewCustomWithoutButtons("Verifying Dump", progressContent, w)
	progressDialog.Resize(fyne.NewSize(400, 150))
	progressDialog.Show()

	progChan := make(chan progressUpdate, 10)
	resultChan := make(chan []byte, 1)

	go func() {
		dump, err := doReadDumpBinary(len(original), progChan)
		if err != nil {
			resultChan <- nil
		} else {
			resultChan <- dump
		}
		close(progChan)
	}()

	go func() {
		for {
			select {
			case upd, ok := <-progChan:
				if !ok {
					return
				}
				fyne.Do(func() {
					progBar.SetValue(upd.progress)
					if upd.status != "" {
						statusLabel.SetText(strings.Replace(upd.status, "📥", "🔍", 1))
					}
				})
			case <-time.After(10 * time.Minute):
				fyne.Do(func() {
					progressDialog.Dismiss()
					slog.Error("ERROR verifying dump: verification timeout")
					dialog.ShowError(fmt.Errorf("verification timeout"), w)
				})
				return
			}
		}
	}()

	go func() {
		dump := <-resultChan

		fyne.Do(func() {
			progressDialog.Dismiss()
		})

		if dump == nil {
			dialog.ShowError(fmt.Errorf("failed to read Flash for verification"), w)
			return
		}

		for i := range original {
			if original[i] != dump[i] {
				err := fmt.Errorf("verification failed at 0x%X: expected 0x%02X, got 0x%02X",
					i, original[i], dump[i])
				slog.Error("ERROR verifying dump", "err", err)
				fyne.Do(func() {
					dialog.ShowError(err, w)
				})
				return
			}
		}

		slog.Info("Verification successful!", "bytes", len(original))
		fyne.Do(func() {
			dialog.ShowInformation("Success",
				fmt.Sprintf("✅ Verification successful!\n%d bytes matched", len(original)), w)
		})
	}()
}

package flashops

import (
	"bufio"
	"fmt"
	"log/slog"
	"time"

	"app/entity"
	"app/serial"
)

const BlockSize = 512

func (d *Device) Write(data []byte, flash *entity.Flash, report func(Progress)) error {
	if d.port == nil {
		return fmt.Errorf("port not open")
	}

	totalChunks := (len(data) + BlockSize - 1) / BlockSize
	info := fmt.Sprintf("Starting firmware write: %d bytes in %d chunk(s)", len(data), totalChunks)
	slog.Info(info)

	if len(data) == 0 || len(data)%2 != 0 || flash == nil || len(data) > flash.Capacity {
		return fmt.Errorf("invalid firmware size")
	}
	checked, err := serial.CheckedCDC(d.port)
	if err != nil {
		return err
	}
	if regs := flash.WriteTimings; regs != nil {
		if err := d.applyTimings(*regs); err != nil {
			return fmt.Errorf("write timings: %w", err)
		}
		slog.Info("Programming timings applied", "flash", flash.Name, "timings", *regs)
	}

	lastReport, lastWritten := time.Now(), 0
	for addr := 0; addr < len(data); addr += BlockSize {
		end := addr + BlockSize
		if end > len(data) {
			end = len(data)
		}
		if err := serial.ProgramBlock(d.port, addr, data[addr:end], checked); err != nil {
			return fmt.Errorf("write at 0x%x: %w", addr, err)
		}

		// Count only acknowledged bytes, including a short final block.
		now := time.Now()
		if report != nil && (now.Sub(lastReport) >= 500*time.Millisecond || end == len(data)) {
			report(WriteProgress(end, len(data), end-lastWritten, now.Sub(lastReport)))
			lastReport, lastWritten = now, end
		}
	}

	slog.Info("Resetting flash to read mode... ")
	if err := serial.WriteAll(d.port, []byte("RESET_FLASH\r\n")); err != nil {
		return err
	}
	if err := serial.ExpectLine(bufio.NewReader(serial.NewIdleReader(d.port, 3*time.Second)), "OK"); err != nil {
		return err
	}
	// Only send CONFIG at a known command boundary. On interruption the
	// conservative profile remains active until the next identification.
	if flash.WriteTimings != nil {
		if _, err := d.Configure(flash); err != nil {
			return fmt.Errorf("write completed, restoring read timings: %w", err)
		}
	}
	slog.Info("Write done")
	return nil
}

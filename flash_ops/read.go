package flashops

import (
	"bufio"
	"fmt"
	"io"
	"log/slog"
	"time"

	"app/serial"
)

func (d *Device) Read(capacity int, report func(Progress)) ([]byte, error) {
	if d.port == nil {
		return nil, fmt.Errorf("port not open")
	}

	slog.Info("Starting dump", "expected capacity", capacity)
	if capacity <= 0 || capacity%2 != 0 || capacity > 64<<20 {
		return nil, fmt.Errorf("invalid 16-bit dump length: %d", capacity)
	}
	checked, err := serial.CheckedCDC(d.port)
	if err != nil {
		return nil, err
	}
	dump := make([]byte, capacity)
	var reader *bufio.Reader
	if !checked {
		reader = bufio.NewReaderSize(serial.NewIdleReader(d.port, 5*time.Second), 32768)
		if err := serial.WriteAll(d.port, []byte(fmt.Sprintf("READ_FULL %d\r\n", capacity))); err != nil {
			return nil, err
		}
		if err := serial.ExpectLine(reader, "START_DUMP"); err != nil {
			return nil, err
		}
	}
	read := 0
	startTime := time.Now()
	lastReport := startTime

	for read < capacity {
		end := min(read+serial.ReadBlockSize, capacity)
		if checked {
			err = serial.ReadChecked(d.port, read, dump[read:end])
		} else {
			_, err = io.ReadFull(reader, dump[read:end])
		}
		if err != nil {
			return nil, fmt.Errorf("read at byte %d: %w", read, err)
		}
		read = end
		now := time.Now()
		if report != nil && read < capacity && now.Sub(lastReport) >= 500*time.Millisecond {
			report(ReadProgress(read, capacity, now.Sub(startTime)))
			lastReport = now
		}
	}

	if !checked {
		if err := serial.ExpectLine(reader, "END_DUMP"); err != nil {
			return nil, fmt.Errorf("dump end after %d bytes: %w", read, err)
		}
	}
	if report != nil {
		report(ReadProgress(read, capacity, time.Since(startTime)))
	}
	return dump, nil
}

func FirstNonFF(data []byte) int {
	for i, b := range data {
		if b != 0xff {
			return i
		}
	}
	return -1
}

func (d *Device) Verify(original []byte, report func(Progress)) error {
	dump, err := d.Read(len(original), report)
	if err != nil {
		return err
	}
	for i, v := range original {
		if dump[i] != v {
			return fmt.Errorf("verification failed at 0x%X: expected 0x%02X, got 0x%02X", i, v, dump[i])
		}
	}
	return nil
}

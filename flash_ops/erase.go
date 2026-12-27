package flashops

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"

	"app/serial"
)

func (d *Device) VerifyErase(capacity int, report func(Progress)) error {
	dump, err := d.Read(capacity, report)
	if err != nil {
		return fmt.Errorf("erase not verified: %w", err)
	}
	if i := FirstNonFF(dump); i >= 0 {
		return fmt.Errorf("erase check failed at 0x%08X: got 0x%02X, expected 0xFF", i, dump[i])
	}
	return nil
}

func (d *Device) Erase() error {
	if d.port == nil {
		return fmt.Errorf("port not open")
	}

	if err := serial.WriteAll(d.port, []byte("CHIP_ERASE\r\n")); err != nil {
		return fmt.Errorf("send command: %w", err)
	}

	reader := bufio.NewReader(d.port)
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

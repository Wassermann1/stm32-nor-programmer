package flashops

import (
	"bytes"
	"fmt"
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

	// The port polls every 100 ms. Keep partial lines across empty reads.
	deadline := time.Now().Add(5 * time.Second)
	var pending bytes.Buffer
	var buf [256]byte
	started := false
	for time.Now().Before(deadline) {
		n, err := d.port.Read(buf[:])
		pending.Write(buf[:n])
		for bytes.IndexByte(pending.Bytes(), '\n') >= 0 {
			raw, _ := pending.ReadString('\n')
			line := strings.TrimSpace(raw)
			switch line {
			case "":
				continue
			case "Starting chip erase":
				if !started {
					// Allow the firmware's 20 minute timeout plus USB latency.
					deadline = time.Now().Add(20*time.Minute + 5*time.Second)
					started = true
				}
			case "ChipErase SUCCESS":
				return nil
			default:
				return fmt.Errorf("chip erase: %s", line)
			}
		}
		if err != nil {
			return fmt.Errorf("erase interrupted, chip state unknown: %w", err)
		}
		if pending.Len() > len(buf) {
			return fmt.Errorf("invalid erase response")
		}
	}
	return fmt.Errorf("erase response timeout, chip state unknown")
}

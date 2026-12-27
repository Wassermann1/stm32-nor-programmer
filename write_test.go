package main

import (
	"strings"
	"testing"
	"time"

	"go.bug.st/serial"
)

func TestWriteProgress(t *testing.T) {
	initial := writeProgress(0, 1536, 0, 0)
	if initial.progress != 0 || !strings.Contains(initial.status, "0.0 KB/s • 0 / 1536 bytes") {
		t.Fatal(initial)
	}
	update := writeProgress(1024, 1536, 512, 500*time.Millisecond)
	if update.progress != 2.0/3 || !strings.Contains(update.status, "1.0 KB/s • 1024 / 1536 bytes") {
		t.Fatal(update)
	}
}

// Keep the write path completely disconnected from physical serial ports.
type mockWritePort struct {
	serial.Port
	wire scriptedPort
}

func (p *mockWritePort) Read(b []byte) (int, error)  { return p.wire.Read(b) }
func (p *mockWritePort) Write(b []byte) (int, error) { return p.wire.Write(b) }

func TestWriteProgressAcknowledgements(t *testing.T) {
	previous := Port
	defer func() { Port = previous }()
	for _, rejectLast := range []bool{false, true} {
		p := &mockWritePort{}
		Port = p
		p.wire.respond = func(w *scriptedPort, b []byte) {
			switch {
			case string(b) == "CDC_INFO\r\n":
				w.pending.WriteString("CDC1 CRC32 8192 512\r\n")
			case strings.HasPrefix(string(b), "WRITE_CRC "):
				w.pending.WriteString("READY\r\n")
			case string(b) == "RESET_FLASH\r\n":
				w.pending.WriteString("OK\r\n")
			case len(b) == 2 && rejectLast:
				w.pending.WriteString("Error VERIFY\r\n")
			case len(b) == 512 || len(b) == 2:
				w.pending.WriteString("WRITE_OK\r\n")
			default:
				t.Fatalf("unexpected request %q", b)
			}
		}
		var last progressUpdate
		err := doWriteFirmware(make([]byte, 514), &NOR_Flash{Capacity: 514}, func(u progressUpdate) { last = u })
		if rejectLast {
			if err == nil || last.progress >= 1 {
				t.Fatal("rejected block counted as written", err, last)
			}
		} else if err != nil || last.progress != 1 || !strings.Contains(last.status, "514 / 514 bytes") {
			t.Fatal(err, last)
		}
	}
}

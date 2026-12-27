package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestEraseReadProgress(t *testing.T) {
	initial := readProgress(0, 2048, 0)
	if initial.progress != 0 || !strings.Contains(initial.status, "0.0 KB/s • 0 / 2048 bytes") {
		t.Fatal(initial)
	}
	half := readProgress(1024, 2048, 500*time.Millisecond)
	if half.progress != 0.5 || !strings.Contains(half.status, "2.0 KB/s • 1024 / 2048 bytes") {
		t.Fatal(half)
	}
}

func TestVerifyEraseProgress(t *testing.T) {
	previous := Port
	defer func() { Port = previous }()
	for _, blank := range []bool{true, false} {
		p := &mockWritePort{}
		Port = p
		p.wire.respond = func(w *scriptedPort, b []byte) {
			switch string(b) {
			case "CDC_INFO\r\n":
				w.pending.WriteString("Unknown command\r\n")
			case "READ_FULL 10240\r\n":
				dump := bytes.Repeat([]byte{0xff}, 10240)
				if !blank {
					dump[len(dump)-1] = 0xfe
				}
				w.pending.WriteString("START_DUMP\r\n")
				w.pending.Write(dump)
				w.pending.WriteString("END_DUMP\r\n")
			default:
				t.Fatalf("unexpected command %q", b)
			}
		}
		var last progressUpdate
		err := verifyErase(10240, func(u progressUpdate) { last = u })
		if last.progress != 1 || !strings.Contains(last.status, "KB/s • 10240 / 10240 bytes") {
			t.Fatal(last)
		}
		if blank && err != nil {
			t.Fatal(err)
		}
		if !blank && (err == nil || !strings.Contains(err.Error(), "0x000027FF")) {
			t.Fatal("last byte error missing", err)
		}
	}
}

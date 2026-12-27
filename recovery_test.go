package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type pollingPort struct{ *scriptedPort }

func (p pollingPort) Read(b []byte) (int, error) {
	if p.pending.Len() == 0 {
		time.Sleep(100 * time.Millisecond)
	}
	return p.scriptedPort.Read(b)
}

// Report no progress even though the header reached the simulated device.
type zeroHeader struct {
	*scriptedPort
	injected bool
}

func (p *zeroHeader) Write(b []byte) (int, error) {
	n, err := p.scriptedPort.Write(b)
	if !p.injected && bytes.HasPrefix(b, []byte("WRITE_CRC ")) {
		p.injected = true
		return 0, nil
	}
	return n, err
}

func TestWriteRecovery(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		headers, payloads, reads int
		failure                  string
	}{
		{"short header", 2, 1, 2, ""},
		{"lost ack", 1, 1, 1, ""},
		{"partial payload", 2, 2, 2, ""},
		{"needs erase", 1, 1, 1, "ERASE_REQUIRED"},
		{"persistent CRC", 3, 3, 3, "after 3 attempts"},
		{"NOR timeout", 1, 1, 0, "Error TIMEOUT"},
		{"bad readback", 2, 2, 2, "readback mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				want := []byte{0xaa, 0x55}
				memory := []byte{255, 255}
				headers, payloads, reads := 0, 0, 0
				p := &scriptedPort{}
				p.respond = func(p *scriptedPort, b []byte) {
					switch {
					case strings.HasPrefix(string(b), "WRITE_CRC 200 2 "):
						headers++
						p.pending.WriteString("READY\r\n")
					case bytes.Equal(b, want):
						payloads++
						switch {
						case tc.name == "NOR timeout":
							p.pending.WriteString("Error TIMEOUT addr=200\r\n")
						case tc.name == "lost ack":
							copy(memory, want)
						case tc.name == "needs erase":
							memory[0] = 0
							p.pending.WriteString("Error CRC\r\n")
						case tc.name == "persistent CRC":
							p.pending.WriteString("Error CRC\r\n")
						case tc.name == "partial payload" && payloads == 1:
							p.pending.WriteString("Error RX incomplete or overrun\r\n")
						case tc.name == "bad readback" && payloads == 1:
							p.pending.WriteString("Error CRC\r\n")
						default:
							if tc.name != "bad readback" {
								copy(memory, want)
							}
							p.pending.WriteString("WRITE_OK\r\n")
						}
					case string(b) == "\x01\n":
						p.pending.WriteString("Unknown command\r\n")
					case string(b) == "CDC_INFO\r\n":
						p.pending.WriteString("CDC1 CRC32 8192 512\r\n")
					case string(b) == "READ_BLOCK 200 2\r\n":
						reads++
						p.pending.Write(memory)
						binary.Write(&p.pending, binary.LittleEndian, blockCRC(512, memory))
					default:
						t.Fatalf("unsafe request %q", b)
					}
				}
				var port io.ReadWriter = pollingPort{p}
				if tc.name == "short header" {
					port = &zeroHeader{scriptedPort: p}
				}
				err := programBlock(port, 512, want, true)
				if (err == nil) != (tc.failure == "") || err != nil && !strings.Contains(err.Error(), tc.failure) || headers != tc.headers || payloads != tc.payloads || reads != tc.reads {
					t.Fatal(err, headers, payloads, reads)
				}
			})
		})
	}
}

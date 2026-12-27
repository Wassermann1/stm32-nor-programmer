package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"testing"
)

type scriptedPort struct {
	pending bytes.Buffer
	writes  [][]byte
	respond func(*scriptedPort, []byte)
}

func (p *scriptedPort) Write(b []byte) (int, error) {
	p.writes = append(p.writes, bytes.Clone(b))
	p.respond(p, b)
	return len(b), nil
}
func (p *scriptedPort) Read(b []byte) (int, error) {
	if p.pending.Len() == 0 {
		return 0, nil
	}
	return p.pending.Read(b)
}

func TestCRCReadRecovery(t *testing.T) {
	data := bytes.Repeat([]byte{0, 255, 13, 10}, 2048)
	sum := crc32.ChecksumIEEE(append([]byte{0, 32, 0, 0}, data...))
	for _, failures := range []int{0, 1, 2, 3} {
		p := &scriptedPort{respond: func(p *scriptedPort, b []byte) {
			if string(b) != "READ_BLOCK 2000 2000\r\n" {
				t.Fatalf("bad request %q", b)
			}
			p.pending.Write(data)
			binary.Write(&p.pending, binary.LittleEndian, sum)
			if len(p.writes) <= failures {
				p.pending.Bytes()[255] ^= 1
				p.pending.WriteString("stale\r\n")
			}
		}}
		got := make([]byte, len(data))
		err := readChecked(p, 8192, got)
		if (err != nil) != (failures == 3) || len(p.writes) != min(3, failures+1) || p.pending.Len() != 0 {
			t.Fatal(failures, err)
		}
		if err == nil && !bytes.Equal(data, got) {
			t.Fatal("corrupt payload accepted")
		}
	}
}

func TestCDCWriteHandshake(t *testing.T) {
	d := []byte{0, 10, 13, 255}
	for _, ready := range []string{"READY\r\n", "NOT_READY\r\n", "READY\r\nstale\r\n"} {
		p := &scriptedPort{respond: func(p *scriptedPort, b []byte) {
			switch len(p.writes) {
			case 1:
				if string(b) != fmt.Sprintf("WRITE_CRC 2 4 %08x\r\n", blockCRC(2, d)) {
					t.Fatalf("header %q", b)
				}
				p.pending.WriteString(ready)
			case 2:
				if !bytes.Equal(b, d) {
					t.Fatal("wrong bytes")
				}
				p.pending.WriteString("Error CRC\r\n")
			default:
				t.Fatal("unsafe automatic write retry")
			}
		}}
		if sendBlock(p, 2, d, true, false) == nil {
			t.Fatal("accepted rejected block")
		}
		if (len(p.writes) == 2) != (ready == "READY\r\n") {
			t.Fatal("sent payload without READY")
		}
	}
}

type shortPort struct {
	bytes.Buffer
	stalled bool
}

func (p *shortPort) Write(data []byte) (int, error) {
	if p.stalled {
		return 0, nil
	}
	return p.Buffer.Write(data[:min(len(data), 3)])
}
func TestPartialSerialWrite(t *testing.T) {
	p := &shortPort{}
	d := []byte("fragmented")
	if writeAll(p, d) != nil || !bytes.Equal(p.Bytes(), d) {
		t.Fatal(p.Bytes())
	}
	p.stalled = true
	if writeAll(p, d) != io.ErrShortWrite {
		t.Fatal("unreported zero-length write")
	}
}

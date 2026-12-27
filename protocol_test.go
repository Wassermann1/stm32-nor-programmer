package main

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

type pausedReader struct {
	pauses int
	io.Reader
}

func (p *pausedReader) Read(b []byte) (int, error) {
	if p.pauses > 0 {
		p.pauses--
		return 0, nil
	}
	return p.Reader.Read(b)
}

func TestDumpFraming(t *testing.T) {
	payload := []byte("\xff\x00END_DUMP\r\n")
	stream := &pausedReader{120, strings.NewReader("\n\r\nSTART_DUMP\r\n" + string(payload) + "END_DUMP\r\nOK\r\n")}
	r := bufio.NewReader(idleReader{stream, time.Second})
	if err := expectLine(r, "START_DUMP"); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len(payload))
	if _, err := io.ReadFull(r, got); err != nil || !bytes.Equal(got, payload) {
		t.Fatal(got, err)
	}
	for _, want := range []string{"END_DUMP", "OK"} {
		if err := expectLine(r, want); err != nil {
			t.Fatal(err)
		}
	}
}

func TestConfigAck(t *testing.T) {
	for _, line := range []string{"\r\n", "\n\r\nUsage: config\r\n", "FSMC timing update failed\r\n"} {
		if expectLine(bufio.NewReader(strings.NewReader(line)), "FSMC timing updated") == nil {
			t.Fatal(line)
		}
	}
}

func TestEraseCheck(t *testing.T) {
	dump := bytes.Repeat([]byte{0xff}, 1<<24)
	if firstNonFF(dump) != -1 {
		t.Fatal("blank chip rejected")
	}
	dump[len(dump)-1] = 0xfe
	if firstNonFF(dump) != len(dump)-1 {
		t.Fatal("last byte missed")
	}
}

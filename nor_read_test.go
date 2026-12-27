package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFMCTimings(t *testing.T) {
	if nsToCycles(12) != 3 {
		t.Fatal("12 ns must round up to 3 ticks")
	}
	want := map[string]FSMC_TimingRegs{
		"S29GL128P": {9, 6, 20, 7}, "S29GL064N": {9, 6, 20, 7},
		"S29AL016M": {9, 6, 20, 6}, "MX29LV400BT": {9, 6, 20, 6},
		"ES29LV800DB": {9, 6, 20, 6}, "TV005700002": {8, 6, 20, 7},
	}
	for name, expected := range want {
		f, ok := FlashSpecs[name]
		if !ok {
			t.Fatal(name)
		}
		regs, _, err := CalcFSMCTimings(&f.Specs)
		if err != nil || regs != expected {
			t.Errorf("%s: got %+v want %+v (%v)", name, regs, expected, err)
		}
	}
	for _, spec := range []NOR_TimingSpec{{TACC: 151}, {TWC: 151}, {TRC: 151}} {
		r, _, err := CalcFSMCTimings(&spec)
		if err != nil || uint32(r.AddressSetupTime)+uint32(r.DataSetupTime) != 33 {
			t.Fatal(spec, r, err)
		}
	}
	for _, spec := range []NOR_TimingSpec{{TACC: 2000}, {TWPH: 80}, {TCEPH: 80}} {
		if _, _, err := CalcFSMCTimings(&spec); err == nil {
			t.Fatal("unrepresentable timing", spec)
		}
	}
}

// Opt-in hardware diagnostic. No NOR programming or erase commands.
func TestNORReadback(t *testing.T) {
	name := os.Getenv("NOR_READ_PORT")
	if name == "" {
		t.Skip("set NOR_READ_PORT to test a connected programmer")
	}
	p, err := openProgrammerPort(name)
	if err != nil {
		t.Fatal(err)
	}
	Port = p
	defer func() { p.Close(); Port = nil }()
	greeting, err := ReadResponse(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(strings.TrimSpace(greeting))
	checked, err := checkedCDC(p)
	if err != nil {
		t.Fatal(err)
	}
	if checked {
		payload := make([]byte, chunkSize)
		for i := range payload {
			payload[i] = byte(i)
		}
		for _, size := range []int{2, 62, 64, 66, 128, 510, 512} {
			if err := sendBlock(p, 0x200, payload[:size], true, true); err != nil {
				t.Fatalf("RAM loopback %d: %v", size, err)
			}
		}
	}
	r := bufio.NewReader(idleReader{p, 3 * time.Second})
	if _, err = fmt.Fprint(p, "READ_ID\r\n"); err != nil {
		t.Fatal(err)
	}
	line, err := r.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	id := strings.Fields(line)
	t.Log(id)
	if len(id) != 4 {
		t.Fatal("unexpected ID")
	}
	f := LookupFlash(id[0], id[1], id[2], id[3])
	if f == nil {
		t.Fatal("unknown NOR")
	}
	read := func(n int) []byte {
		d, err := doReadDumpBinary(n, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("size=%d first16=% X nonFF=%d firstNonFF=%d", len(d), d[:16], len(d)-bytes.Count(d, []byte{255}), firstNonFF(d))
		return d
	}
	before := read(f.Capacity)
	info, err := setTimings(f, r)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(info)
	after := read(f.Capacity)
	again := read(f.Capacity)
	if path := os.Getenv("NOR_REFERENCE"); path != "" {
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(again, want) {
			t.Fatal("reference mismatch")
		}
		t.Logf("verified %d bytes against %s", len(want), path)
	}
	t.Logf("initial==configured %t, configured==repeat %t", bytes.Equal(before, after), bytes.Equal(after, again))
	if !bytes.Equal(after, again) {
		t.Error("inconsistent reads")
	}
	if !bytes.Equal(before, after) {
		t.Error("data changed with timing profile")
	}
}

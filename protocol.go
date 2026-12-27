package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"
)

// The serial port returns (0, nil) on its short polling timeout.
type idleReader struct {
	port    io.Reader
	timeout time.Duration
}

func (r idleReader) Read(p []byte) (int, error) {
	deadline := time.Now().Add(r.timeout)
	for {
		n, err := r.port.Read(p)
		if n != 0 || err != nil || len(p) == 0 {
			return n, err
		}
		if !time.Now().Before(deadline) {
			return 0, fmt.Errorf("no serial data for %s", r.timeout)
		}
	}
}

type deviceError string

func (e deviceError) Error() string { return string(e) }

func expectLine(reader *bufio.Reader, want string) error {
	for i := 0; i < 8; i++ {
		line, err := reader.ReadSlice('\n')
		if err != nil {
			return fmt.Errorf("waiting for %q: %w", want, err)
		}
		got := strings.TrimSpace(string(line))
		if got == want {
			return nil
		}
		if strings.HasPrefix(got, "Error ") {
			return deviceError(got)
		}
		if got != "" {
			return fmt.Errorf("expected %q, got %.100q", want, got)
		}
	}
	return fmt.Errorf("missing %q", want)
}

func firstNonFF(data []byte) int {
	for i, b := range data {
		if b != 0xff {
			return i
		}
	}
	return -1
}

package serial

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"
)

// The serial port returns (0, nil) on its short polling timeout.
type IdleReader struct {
	port    io.Reader
	timeout time.Duration
}

func (r IdleReader) Read(p []byte) (int, error) {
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

func ExpectLine(reader *bufio.Reader, want string) error {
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

func ReadResponse(port io.Reader) (string, error) {
	buf := make([]byte, 256)
	var out strings.Builder
	deadline := time.Now().Add(3 * time.Second)
	for {
		if time.Now().After(deadline) {
			return "", fmt.Errorf("CDC input is still active, reconnect after the transfer stops")
		}
		n, err := port.Read(buf)
		if err != nil {
			return "", err
		}
		if n == 0 {
			break
		}
		if out.Len() < 512 {
			out.Write(buf[:n])
		}
	}
	greeting := out.String()
	if strings.Contains(greeting, "READY\r\n") {
		// A previous session may have left the STM32 waiting for a payload.
		time.Sleep(1600 * time.Millisecond)
		if err := drainIdle(port); err != nil {
			return "", err
		}
	}
	if !strings.HasPrefix(greeting, "Programmer connected") {
		return "Connected", nil
	}
	line, _, _ := strings.Cut(greeting, "\n")
	return strings.TrimSpace(line), nil
}

func NewIdleReader(port io.Reader, timeout time.Duration) io.Reader {
	return IdleReader{port, timeout}
}

package serial

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"log/slog"
	"strings"
	"time"
)

const (
	writeTimeout = 100 * time.Second
	readTimeout  = 3 * time.Second
)

const ReadBlockSize = 8192

func WriteAll(w io.Writer, b []byte) error {
	for len(b) > 0 {
		n, err := w.Write(b)
		if err != nil {
			return err
		}
		if n <= 0 || n > len(b) {
			return io.ErrShortWrite
		}
		b = b[n:]
	}
	return nil
}

func BlockCRC(offset int, data []byte) uint32 {
	var address [4]byte
	binary.LittleEndian.PutUint32(address[:], uint32(offset))
	return crc32.Update(crc32.ChecksumIEEE(address[:]), crc32.IEEETable, data)
}

// Only call at an idle transaction boundary. The serial port's 100 ms timeout
// separates stale bytes from the next handshake. Never purge pending output.
func drainIdle(port io.Reader) error {
	var tail [512]byte
	for discarded := 0; ; {
		n, err := port.Read(tail[:])
		if err != nil {
			return fmt.Errorf("CDC recovery: %w", err)
		}
		if n == 0 {
			if discarded > 0 {
				slog.Warn("Discarded stale CDC input", "bytes", discarded)
			}
			return nil
		}
		discarded += n
		if discarded > ReadBlockSize+4 {
			return fmt.Errorf("CDC stream did not stop")
		}
	}
}

// A timeout is not a legacy response. Only the old firmware's explicit
// rejection permits switching to READ_FULL / WRITE_BIN.
func CheckedCDC(port io.ReadWriter) (bool, error) {
	if err := drainIdle(port); err != nil {
		return false, err
	}
	if err := WriteAll(port, []byte("CDC_INFO\r\n")); err != nil {
		return false, err
	}
	r := bufio.NewReader(IdleReader{port, 2 * time.Second})
	for i := 0; i < 4; i++ {
		b, err := r.ReadSlice('\n')
		if err != nil {
			return false, fmt.Errorf("CDC_INFO: %w", err)
		}
		switch strings.TrimSpace(string(b)) {
		case "":
			continue
		case "CDC1 CRC32 8192 512":
			return true, nil
		case "Unknown command":
			slog.Warn("Legacy CDC without CRC")
			return false, nil
		default:
			return false, fmt.Errorf("unexpected CDC_INFO reply %.80q", b)
		}
	}
	return false, fmt.Errorf("missing CDC_INFO")
}

// Only one request is outstanding. On a bad response, wait for the end of
// the previous transfer before requesting the same address again.
func ReadChecked(port io.ReadWriter, offset int, data []byte) error {
	cmd := []byte(fmt.Sprintf("READ_BLOCK %x %x\r\n", offset, len(data)))
	var checksum [4]byte
	var cause error
	for attempt := 1; attempt <= 3; attempt++ {
		if err := WriteAll(port, cmd); err != nil {
			return fmt.Errorf("read request at 0x%x: %w", offset, err)
		}
		r := IdleReader{port, 2500 * time.Millisecond}
		n, err := io.ReadFull(r, data)
		if err == nil {
			var m int
			m, err = io.ReadFull(r, checksum[:])
			n += m
		}
		if err == nil {
			got, want := binary.LittleEndian.Uint32(checksum[:]), BlockCRC(offset, data)
			if got == want {
				return nil
			}
			cause = fmt.Errorf("CRC %08x, calculated %08x", got, want)
		} else {
			cause = fmt.Errorf("received %d/%d: %w", n, len(data)+4, err)
		}
		slog.Warn("Rejected CDC block", "offset", offset, "attempt", attempt, "err", cause)
		if err := drainIdle(port); err != nil {
			return err
		}
	}
	return fmt.Errorf("read 0x%08x after 3 attempts: %w", offset, cause)
}

func SendBlock(port io.ReadWriter, offset int, data []byte, checked, diagnostic bool) error {
	cmd := fmt.Sprintf("WRITE_BIN %x %x\r\n", offset, len(data))
	expected := "WRITE_OK"
	if diagnostic && !checked {
		return fmt.Errorf("CHECK_CRC requires CDC1")
	}
	if checked {
		verb := "WRITE_CRC"
		if diagnostic {
			verb = "CHECK_CRC"
			expected = "CHECK_OK"
		}
		cmd = fmt.Sprintf("%s %x %x %08x\r\n", verb, offset, len(data), BlockCRC(offset, data))
	}
	if err := WriteAll(port, []byte(cmd)); err != nil {
		return fmt.Errorf("header: %w", err)
	}
	deadline := IdleReader{port, readTimeout}
	r := bufio.NewReader(&deadline)
	if err := ExpectLine(r, "READY"); err != nil {
		return err
	}
	if r.Buffered() != 0 {
		return fmt.Errorf("unexpected data after READY")
	}
	if err := WriteAll(port, data); err != nil {
		return fmt.Errorf("payload: %w", err)
	}
	deadline.timeout = writeTimeout
	if checked {
		deadline.timeout = 8 * time.Second // 256 words, up to 10 ms each plus USB margin
	}
	return ExpectLine(r, expected)
}

// A failed host write can still have reached the device. Wait out the
// firmware's 1500 ms binary receive window and allow for word programming.
func syncAfterWrite(port io.ReadWriter) error {
	time.Sleep(4500 * time.Millisecond)
	if err := drainIdle(port); err != nil {
		return err
	}
	// badLine in CDC_Receive_FS discards even a nearly complete header.
	if err := WriteAll(port, []byte{1, '\n'}); err != nil {
		return err
	}
	if err := ExpectLine(bufio.NewReader(IdleReader{port, readTimeout}), "Unknown command"); err != nil {
		return err
	}
	ok, err := CheckedCDC(port)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("lost CDC1 during recovery")
	}
	return nil
}

func ProgramBlock(port io.ReadWriter, offset int, data []byte, checked bool) error {
	const maxAttempts = 3
	for attempt := 1; ; attempt++ {
		err := SendBlock(port, offset, data, checked, false)
		if !checked || (err == nil && attempt == 1) {
			return err
		}
		if err != nil {
			var reply deviceError
			if errors.As(err, &reply) && reply != "Error CRC" && reply != "Error RX incomplete or overrun" {
				return err
			}
			slog.Warn("Checking uncertain CDC write", "offset", offset, "attempt", attempt, "err", err)
			if syncErr := syncAfterWrite(port); syncErr != nil {
				return fmt.Errorf("%w; resync failed: %w", err, syncErr)
			}
		}
		actual := make([]byte, len(data))
		if readErr := ReadChecked(port, offset, actual); readErr != nil {
			return fmt.Errorf("write recovery readback: %w", readErr)
		}
		if bytes.Equal(actual, data) {
			slog.Info("Recovered CDC write", "offset", offset, "attempt", attempt)
			return nil
		}
		for i, want := range data {
			if actual[i]&want != want {
				return fmt.Errorf("ERASE_REQUIRED at 0x%x: got %02x, want %02x", offset+i, actual[i], want)
			}
		}
		if err == nil {
			return fmt.Errorf("readback mismatch after WRITE_OK")
		}
		if attempt == maxAttempts {
			return fmt.Errorf("after %d attempts: %w", attempt, err)
		}
	}
}

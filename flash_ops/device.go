package flashops

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"

	"app/entity"
	"app/serial"
)

// Device uses a single CDC connection. The caller owns the connection
// and runs one operation at a time.
type Device struct{ port io.ReadWriter }

func New(port io.ReadWriter) *Device { return &Device{port: port} }

func (d *Device) Identify() (*entity.Flash, error) {
	if err := serial.WriteAll(d.port, []byte("READ_ID\r\n")); err != nil {
		return nil, err
	}
	reader := bufio.NewReader(serial.NewIdleReader(d.port, 3*time.Second))
	for range 8 {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("read ID: %w", err)
		}
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		if len(parts) < 4 {
			return nil, fmt.Errorf("unexpected ID: %s", strings.TrimSpace(line))
		}
		flash := entity.LookupFlash(parts[0], parts[1], parts[2], parts[3])
		if flash == nil {
			return nil, fmt.Errorf("unsupported NOR flash: %s", strings.TrimSpace(line))
		}
		return flash, nil
	}
	return nil, fmt.Errorf("missing NOR ID")
}

func (d *Device) Configure(flash *entity.Flash) (string, error) {
	regs, summary, err := entity.CalcFSMCTimings(&flash.Specs)
	if err != nil {
		return "", err
	}
	info := fmt.Sprintf("[timing] %s → %s\n", flash.Name, summary)

	if err := d.applyTimings(regs); err != nil {
		return "", err
	}
	return info, nil
}

func (d *Device) applyTimings(regs entity.TimingRegs) error {
	cmd := fmt.Sprintf("CONFIG %d %d %d %d\r\n",
		regs.AddressSetupTime,
		regs.AddressHoldTime,
		regs.DataSetupTime,
		regs.BusTurnAroundDuration,
	)
	if err := serial.WriteAll(d.port, []byte(cmd)); err != nil {
		return fmt.Errorf("send config: %w", err)
	}
	if err := serial.ExpectLine(bufio.NewReader(serial.NewIdleReader(d.port, 3*time.Second)), "FSMC timing updated"); err != nil {
		return fmt.Errorf("CONFIG not confirmed: %w", err)
	}
	return nil
}

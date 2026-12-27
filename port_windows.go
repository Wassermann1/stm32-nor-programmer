package main

import (
	"golang.org/x/sys/windows"
	"io"
	"sync"
)

// CDC is request/response. Use synchronous handles so the byte count always
// belongs to the completed operation, including immediate completions.
type programmerPort struct {
	mu sync.Mutex
	h  windows.Handle
}

func openProgrammerPort(name string) (io.ReadWriteCloser, error) {
	path, err := windows.UTF16PtrFromString(`\\.\` + name)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil, err
	}
	var d windows.DCB
	if err = windows.GetCommState(h, &d); err == nil {
		d.BaudRate, d.ByteSize, d.Parity, d.StopBits = 115200, 8, 0, 0
		// Binary, no flow control, DTR and RTS asserted.
		d.Flags = 1 | 0x80 | windows.DTR_CONTROL_ENABLE | windows.RTS_CONTROL_ENABLE
		err = windows.SetCommState(h, &d)
	}
	if err == nil {
		err = windows.SetCommTimeouts(h, &windows.CommTimeouts{
			ReadIntervalTimeout: 0xffffffff, ReadTotalTimeoutMultiplier: 0xffffffff,
			ReadTotalTimeoutConstant: 100, WriteTotalTimeoutConstant: 3000,
		})
	}
	if err != nil {
		windows.CloseHandle(h)
		return nil, err
	}
	return &programmerPort{h: h}, nil
}
func (p *programmerPort) Read(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var n uint32
	err := windows.ReadFile(p.h, b, &n, nil)
	return int(n), err
}
func (p *programmerPort) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var n uint32
	err := windows.WriteFile(p.h, b, &n, nil)
	return int(n), err
}
func (p *programmerPort) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	err := windows.CloseHandle(p.h)
	p.h = windows.InvalidHandle
	return err
}

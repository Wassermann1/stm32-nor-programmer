package ui

import (
	"fmt"
	"log/slog"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"app/serial"
)

func (view *window) getPorts() {
	labels, ports, err := serial.USBPorts()
	if err != nil {
		slog.Error("ERROR getting ports", "err", err)
		return
	}
	view.portsMap = ports
	for _, label := range labels {
		slog.Info("found port", "port", label)
	}
	view.selector.Options = labels
	if _, ok := ports[view.selector.Selected]; !ok {
		view.selector.ClearSelected()
	}
	view.selector.Refresh()
}

func (view *window) openPort(w fyne.Window) {
	name := view.selector.Selected
	var err error
	if view.port != nil {
		return
	}
	address, ok := view.portsMap[name]
	if !ok {
		dialog.ShowError(fmt.Errorf("select an available port"), w)
		return
	}
	view.port, err = serial.Open(address)
	if err != nil {
		slog.Error("ERROR opening port:", "err", err)
		if strings.Contains(err.Error(), "Permission") {
			dialog.ShowInformation(
				"Permission denied",
				"Cannot open serial port.\n\n"+
					"Add yourself to the proper group:\n"+
					"sudo usermod -a -G uucp $USER - for Arch\n"+
					"sudo usermod -a -G dialout $USER - for Ubuntu\n"+
					"Then log out and log back in.",
				w)
		} else {
			dialog.ShowError(err, w)
		}
		return
	}
	slog.Info("Connected", "port", address)
	resp, err := serial.ReadResponse(view.port)
	if err != nil {
		slog.Error("ERROR reading response:", "err", err)
		view.port.Close()
		view.port = nil
		dialog.ShowError(err, w)
		return
	}
	slog.Info(resp)
	view.selector.Disable()
	fyne.Do(func() {
		view.readIDButton.Enable()
		view.closeDeviceMenu.Disabled = false
		view.openDeviceMenu.Disabled = true
	})
	dialog.ShowInformation("Connected", resp, w)
	view.connectProgrammerButton.Disable()
}

func (view *window) closeDevice(w fyne.Window) {
	if view.port != nil {
		view.port.Close()
		view.port = nil

		view.selector.Enable()
		view.selector.ClearSelected()
		if err := view.currentFlash.Set(nil); err != nil {
			slog.Error("ERROR clearing flash:", "err", err)
			dialog.ShowError(err, w)
		}
		view.connectProgrammerButton.Disable()
		view.readIDButton.Disable()
		view.readDumpButton.Disable()
		view.writeDumpButton.Disable()
		view.verifyDumpButton.Disable()
		view.eraseChipButton.Disable()
		view.openDeviceMenu.Disabled = true
		view.deviceInfoMenu.Disabled = true
		view.closeDeviceMenu.Disabled = true
	}
}

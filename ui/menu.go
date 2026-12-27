package ui

import (
	"fyne.io/fyne/v2"
)

func (view *window) makeMenu(a fyne.App, w fyne.Window) *fyne.MainMenu {

	// a quit item will be appended to our first (File) menu
	openFileMenu := fyne.NewMenuItem("Open", func() { view.openFile(a) })
	saveAsFileMenu := fyne.NewMenuItem("Save As", func() { view.saveAs(a, view.tableData) })
	file := fyne.NewMenu("File", openFileMenu, saveAsFileMenu)

	// Device menu
	refreshDeviceList := fyne.NewMenuItem("Refresh Device List", func() { view.getPorts() })
	view.openDeviceMenu = fyne.NewMenuItem("Open Device", func() { view.openPort(w) })
	view.openDeviceMenu.Disabled = true
	view.deviceInfoMenu = fyne.NewMenuItem("Device Info", func() { view.deviceInfo(w) })
	view.deviceInfoMenu.Disabled = true
	view.closeDeviceMenu = fyne.NewMenuItem("Close Device", func() { view.closeDevice(w) })
	view.closeDeviceMenu.Disabled = true
	device := fyne.NewMenu("Device", refreshDeviceList, view.openDeviceMenu, view.deviceInfoMenu, view.closeDeviceMenu)

	// Main menu container
	main := fyne.NewMainMenu(
		file,
		device,
	)
	return main
}

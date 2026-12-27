package ui

import (
	"io"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/widget"

	"app/entity"
	"app/logger"
)

type window struct {
	port     io.ReadWriteCloser
	portsMap map[string]string
	selector *widget.Select

	tableData    binding.Bytes
	logBuffer    binding.String
	currentFlash binding.Item[*entity.Flash]

	openDeviceMenu  *fyne.MenuItem
	deviceInfoMenu  *fyne.MenuItem
	closeDeviceMenu *fyne.MenuItem

	connectProgrammerButton *widget.Button
	readIDButton            *widget.Button
	readDumpButton          *widget.Button
	writeDumpButton         *widget.Button
	verifyDumpButton        *widget.Button
	eraseChipButton         *widget.Button

	flashImageCache map[string]fyne.Resource
	flashImage      *canvas.Image
	flashLabel      *widget.Label
}

func Run() {
	view := &window{
		tableData: binding.NewBytes(),
		logBuffer: binding.NewString(),
		currentFlash: binding.NewItem[*entity.Flash](func(a, b *entity.Flash) bool {
			return a == b || a != nil && b != nil && a.Name == b.Name
		}),
		flashImageCache: make(map[string]fyne.Resource),
	}
	logger.Init(view.logBuffer)
	defer func() {
		if view.port != nil {
			view.port.Close()
		}
	}()
	a := app.New()
	w := a.NewWindow("NOR Flash Programmer")

	// Device controls
	view.connectProgrammerButton = widget.NewButton("Connect Programmer", func() { view.openPort(w) })
	view.connectProgrammerButton.Disable()
	view.readIDButton = widget.NewButton("Read ID", func() { view.readID(w) })
	view.readIDButton.Disable()
	view.readDumpButton = widget.NewButton("Read Dump", func() { view.readDumpBinary(w) })
	view.readDumpButton.Disable()
	view.writeDumpButton = widget.NewButton("Write Dump", func() { view.writeFirmware(w) })
	view.writeDumpButton.Disable()
	view.verifyDumpButton = widget.NewButton("Verify Dump", func() { view.verifyDump(w) })
	view.verifyDumpButton.Disable()
	view.eraseChipButton = widget.NewButton("Erase Chip", func() { view.chipErase(w) })
	view.eraseChipButton.Disable()

	label, imagePanel := view.createFlashDisplay()

	actions := container.NewVBox(
		view.connectProgrammerButton, view.readIDButton, view.readDumpButton,
		view.writeDumpButton, view.verifyDumpButton, view.eraseChipButton, label,
	)

	// Composing main window
	right := container.NewVSplit(actions, imagePanel)
	right.SetOffset(0.0)
	left := view.createFirmwareTable()
	split := container.NewHSplit(left, right)
	split.SetOffset(0.7)
	mainContent := container.NewBorder(view.addToolbar(a), nil, nil, nil, split)

	w.SetMainMenu(view.makeMenu(a, w))
	w.SetContent(mainContent)
	w.Resize(fyne.NewSize(1240, 768))

	w.ShowAndRun()
}

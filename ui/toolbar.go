package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (view *window) addToolbar(a fyne.App) *fyne.Container {
	toolbar := widget.NewToolbar(
		widget.NewToolbarAction(theme.ViewRefreshIcon(), func() {
			view.getPorts()
		}),
		widget.NewToolbarAction(theme.DocumentIcon(), func() {
			view.openFile(a)
		}),
		widget.NewToolbarAction(theme.DocumentSaveIcon(), func() {
			view.saveAs(a, view.tableData)
		}),
		widget.NewToolbarAction(theme.FileTextIcon(), func() { view.showLog(a) }),
	)

	// Set our placeholder before Fyne tries to translate its default.
	view.selector = &widget.Select{PlaceHolder: "Select Port"}
	view.selector.ExtendBaseWidget(view.selector)
	view.selector.OnChanged = func(value string) {
		enabled := value != "" && view.port == nil
		view.openDeviceMenu.Disabled = !enabled
		if enabled {
			view.connectProgrammerButton.Enable()
		} else {
			view.connectProgrammerButton.Disable()
		}
	}
	return container.NewAdaptiveGrid(2, view.selector, toolbar)
}

func (view *window) showLog(a fyne.App) {
	logWindow := a.NewWindow("Log")
	logText := widget.NewMultiLineEntry()
	logText.Bind(view.logBuffer)
	logText.Wrapping = fyne.TextWrapBreak
	saveBtn := widget.NewButton("Save Log", func() { view.saveAs(a, stringProvider{view.logBuffer}) })
	logWindow.SetContent(container.NewBorder(nil, saveBtn, nil, nil, logText))
	logWindow.CenterOnScreen()
	logWindow.Resize(fyne.NewSize(800, 600))
	logWindow.Show()
}

package ui

import (
	"fmt"
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"app/static"
)

var flashImageMap = map[string]string{
	"Spansion S29AL016M":              "S29AL016M.png",
	"Spansion S29GL064N":              "S29GL064N.png",
	"Spansion S29GL128P":              "S29GL128P.png",
	"Macronix MX29LV400BT":            "MX29LV400BT.png",
	"Excel Semiconductor ES29LV800DB": "ES29LV800.png",
	"Toshiba TV00570002CDGB":             "TV00570002.png",
}

func (view *window) createFlashDisplay() (*widget.Label, *fyne.Container) {
	view.flashImage = canvas.NewImageFromResource(nil)
	view.flashImage.FillMode = canvas.ImageFillContain

	view.flashLabel = widget.NewLabel("No Flash Detected")
	view.flashLabel.TextStyle.Bold = true
	view.flashLabel.Alignment = fyne.TextAlignCenter

	view.currentFlash.AddListener(binding.NewDataListener(func() {
		fyne.Do(view.updateFlashDisplay)
	}))
	view.updateFlashDisplay()

	imageContainer := container.NewStack(view.flashImage)
	return view.flashLabel, imageContainer
}

func (view *window) updateFlashDisplay() {
	flash, _ := view.currentFlash.Get()

	if flash == nil || flash.Name == "" {
		view.flashLabel.SetText("No Flash Detected")
		view.flashLabel.Importance = widget.WarningImportance
		view.flashImage.File = ""
		view.flashImage.Resource = nil
	} else {
		view.flashLabel.SetText(flash.Name)
		view.flashLabel.Importance = widget.SuccessImportance

		if path, ok := flashImageMap[flash.Name]; ok {
			resource, err := view.loadEmbeddedImage(path)
			if err != nil {
				slog.Warn("could not load image", "path", path, "err", err)
				view.flashImage.Resource = theme.NewThemedResource(theme.QuestionIcon())
			} else {
				view.flashImage.Resource = resource
			}
			view.flashImage.FillMode = canvas.ImageFillContain
			view.flashImage.ScaleMode = canvas.ImageScaleSmooth
		} else {
			view.flashImage.Resource = theme.NewThemedResource(theme.QuestionIcon())
		}
	}

	view.flashLabel.Refresh()
	view.flashImage.Refresh()
}

func (view *window) loadEmbeddedImage(path string) (fyne.Resource, error) {
	if cached, ok := view.flashImageCache[path]; ok {
		return cached, nil
	}
	data, err := static.Images.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read embedded file %s: %w", path, err)
	}

	resource := fyne.NewStaticResource(path, data)
	view.flashImageCache[path] = resource
	return resource, nil
}

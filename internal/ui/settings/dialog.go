package settings

import (
	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/user/stl-dashboard/internal/config"
	"github.com/user/stl-dashboard/internal/db"
)

func ShowDialog(parent *gtk.Window, cfg *config.Config, database *db.Database, onSave func(*config.Config)) {
	dialog := adw.NewWindow()
	dialog.SetTitle("Settings")
	dialog.SetDefaultSize(480, 300)
	dialog.SetModal(true)
	dialog.SetTransientFor(parent)

	headerBar := adw.NewHeaderBar()

	contentBox := gtk.NewBox(gtk.OrientationVertical, 0)

	dirRow := gtk.NewBox(gtk.OrientationHorizontal, 8)
	dirRow.SetMarginTop(12)
	dirRow.SetMarginBottom(12)
	dirRow.SetMarginStart(12)
	dirRow.SetMarginEnd(12)

	dirLabel := gtk.NewLabel("Base Directory")
	dirLabel.SetHAlign(gtk.AlignStart)
	dirLabel.SetHExpand(true)

	dirEntry := gtk.NewEntry()
	dirEntry.SetPlaceholderText("Path to STL library folder")
	dirEntry.SetHExpand(true)
	dirEntry.SetText(cfg.BaseDirectory)

	browseBtn := gtk.NewButtonWithLabel("Browse…")
	browseBtn.AddCSSClass("flat")
	browseBtn.ConnectClicked(func() {
		fc := gtk.NewFileChooserNative("Select Folder", parent, gtk.FileChooserActionSelectFolder, "Select", "Cancel")
		fc.NativeDialog.ConnectResponse(func(responseId int) {
			if gtk.ResponseType(responseId) == gtk.ResponseAccept {
				file := fc.FileChooser.File()
				if path := file.Path(); path != "" {
					dirEntry.SetText(path)
				}
			}
		})
		fc.NativeDialog.Show()
	})

	dirRow.Append(dirLabel)
	dirRow.Append(dirEntry)
	dirRow.Append(browseBtn)

	contentBox.Append(dirRow)

	sep1 := gtk.NewSeparator(gtk.OrientationHorizontal)
	contentBox.Append(sep1)

	scanRow := gtk.NewBox(gtk.OrientationHorizontal, 8)
	scanRow.SetMarginTop(12)
	scanRow.SetMarginBottom(12)
	scanRow.SetMarginStart(12)
	scanRow.SetMarginEnd(12)

	scanLabel := gtk.NewLabel("Scan on startup")
	scanLabel.SetHAlign(gtk.AlignStart)
	scanLabel.SetHExpand(true)

	scanSwitch := gtk.NewSwitch()
	scanSwitch.SetActive(cfg.ScanOnStartup)

	scanRow.Append(scanLabel)
	scanRow.Append(scanSwitch)

	contentBox.Append(scanRow)

	sep2 := gtk.NewSeparator(gtk.OrientationHorizontal)
	contentBox.Append(sep2)

	buttonRow := gtk.NewBox(gtk.OrientationHorizontal, 8)
	buttonRow.SetHAlign(gtk.AlignEnd)
	buttonRow.SetMarginTop(12)
	buttonRow.SetMarginBottom(12)
	buttonRow.SetMarginStart(12)
	buttonRow.SetMarginEnd(12)

	cancelBtn := gtk.NewButtonWithLabel("Cancel")
	cancelBtn.ConnectClicked(func() {
		dialog.Destroy()
	})

	saveBtn := gtk.NewButtonWithLabel("Save")
	saveBtn.AddCSSClass("suggested-action")
	saveBtn.ConnectClicked(func() {
		newCfg := *cfg
		newCfg.BaseDirectory = dirEntry.Text()
		newCfg.ScanOnStartup = scanSwitch.Active()
		config.Save(&newCfg, database)
		onSave(&newCfg)
		dialog.Destroy()
	})

	buttonRow.Append(cancelBtn)
	buttonRow.Append(saveBtn)

	contentBox.Append(buttonRow)

	toolbarView := adw.NewToolbarView()
	toolbarView.AddTopBar(headerBar)
	toolbarView.SetContent(contentBox)

	dialog.SetContent(toolbarView)
	dialog.Present()
}

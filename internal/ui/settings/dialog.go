package settings

import (
	"context"

	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/user/stl-dashboard/internal/config"
	"github.com/user/stl-dashboard/internal/db"
	"github.com/user/stl-dashboard/internal/db/repository"
)

func ShowDialog(parent *gtk.Window, cfg *config.Config, database *db.Database, onSave func(*config.Config)) {
	dialog := adw.NewWindow()
	dialog.SetTitle("Settings")
	dialog.SetDefaultSize(520, 640)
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

	// ── Artist default folder patterns ──────────────────────────────────────
	ctx := context.Background()
	artists, _ := database.Artists.GetAll(ctx)
	// Working copies edited in memory; persisted on Save. Project-specific
	// patterns always take priority over these defaults at scan time.
	artistPatterns := make(map[int64]repository.FolderPatterns, len(artists))
	for _, a := range artists {
		artistPatterns[a.ID] = a.FolderPatterns
	}
	collectCurrent := func() {} // stashes the visible editor into artistPatterns

	if len(artists) > 0 {
		patHeading := gtk.NewLabel("Artist Default Patterns")
		patHeading.AddCSSClass("heading")
		patHeading.SetHAlign(gtk.AlignStart)
		patHeading.SetMarginTop(12)
		patHeading.SetMarginStart(12)
		patHeading.SetMarginEnd(12)
		contentBox.Append(patHeading)

		patHint := gtk.NewLabel("Applied to an artist's projects that don't define their own patterns.")
		patHint.AddCSSClass("dim-label")
		patHint.SetHAlign(gtk.AlignStart)
		patHint.SetWrap(true)
		patHint.SetMarginStart(12)
		patHint.SetMarginEnd(12)
		contentBox.Append(patHint)

		names := make([]string, len(artists))
		for i, a := range artists {
			names[i] = a.Name
		}
		artistDropdown := gtk.NewDropDownFromStrings(names)
		artistDropdown.SetHAlign(gtk.AlignStart)
		artistDropdown.SetMarginTop(8)
		artistDropdown.SetMarginBottom(8)
		artistDropdown.SetMarginStart(12)
		artistDropdown.SetMarginEnd(12)
		contentBox.Append(artistDropdown)

		editor := newPatternEditor()
		editor.Widget.SetMarginStart(12)
		editor.Widget.SetMarginEnd(12)
		editor.Widget.SetMarginBottom(12)
		contentBox.Append(editor.Widget)

		currentArtist := artists[0].ID
		editor.Load(artistPatterns[currentArtist])

		artistDropdown.Connect("notify::selected", func() {
			artistPatterns[currentArtist] = editor.Collect()
			idx := int(artistDropdown.Selected())
			if idx < 0 || idx >= len(artists) {
				return
			}
			currentArtist = artists[idx].ID
			editor.Load(artistPatterns[currentArtist])
		})

		collectCurrent = func() { artistPatterns[currentArtist] = editor.Collect() }
	}

	// ── Buttons ─────────────────────────────────────────────────────────────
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

		collectCurrent()
		for id, fp := range artistPatterns {
			_ = database.Artists.UpdateFolderPatterns(ctx, id, fp)
		}

		onSave(&newCfg)
		dialog.Destroy()
	})

	buttonRow.Append(cancelBtn)
	buttonRow.Append(saveBtn)

	scrolled := gtk.NewScrolledWindow()
	scrolled.SetVExpand(true)
	scrolled.SetChild(contentBox)

	toolbarView := adw.NewToolbarView()
	toolbarView.AddTopBar(headerBar)
	toolbarView.SetContent(scrolled)
	toolbarView.AddBottomBar(buttonRow)

	dialog.SetContent(toolbarView)
	dialog.Present()
}

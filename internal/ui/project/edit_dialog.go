package project

import (
	"context"

	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/user/stl-dashboard/internal/db"
	"github.com/user/stl-dashboard/internal/db/repository"
)

// ShowEditDialog opens a modal dialog for editing a project's thumbnail and
// folder-name patterns. onSaved is called after changes have been persisted.
func ShowEditDialog(parent *gtk.Window, database *db.Database, proj *repository.Project, onSaved func()) {
	dialog := adw.NewWindow()
	dialog.SetTitle("Edit Project")
	dialog.SetDefaultSize(560, 620)
	dialog.SetModal(true)
	dialog.SetTransientFor(parent)

	newThumbPath := proj.ThumbnailPath
	fp := proj.FolderPatterns // working copy

	headerBar := adw.NewHeaderBar()
	titleLabel := gtk.NewLabel(proj.Name)
	titleLabel.AddCSSClass("title-4")
	headerBar.SetTitleWidget(titleLabel)

	// ── Scrollable body ────────────────────────────────────────────────────
	vbox := gtk.NewBox(gtk.OrientationVertical, 16)
	vbox.SetMarginTop(16)
	vbox.SetMarginBottom(16)
	vbox.SetMarginStart(16)
	vbox.SetMarginEnd(16)

	// Thumbnail section
	thumbSection := gtk.NewBox(gtk.OrientationVertical, 8)

	thumbHeading := gtk.NewLabel("Preview Image")
	thumbHeading.SetHAlign(gtk.AlignStart)
	thumbHeading.AddCSSClass("heading")
	thumbSection.Append(thumbHeading)

	thumbRow := gtk.NewBox(gtk.OrientationHorizontal, 12)

	thumbPreview := gtk.NewPicture()
	thumbPreview.SetCanShrink(true)
	thumbPreview.SetContentFit(gtk.ContentFitContain)
	thumbPreview.SetSizeRequest(160, 120)
	if proj.ThumbnailPath != "" {
		thumbPreview.SetFilename(proj.ThumbnailPath)
	}
	thumbRow.Append(thumbPreview)

	browseBtn := gtk.NewButtonWithLabel("Browse…")
	browseBtn.SetVAlign(gtk.AlignCenter)
	browseBtn.ConnectClicked(func() {
		fc := gtk.NewFileChooserNative("Select Image", parent, gtk.FileChooserActionOpen, "Select", "Cancel")
		imgFilter := gtk.NewFileFilter()
		imgFilter.AddMIMEType("image/*")
		imgFilter.SetName("Images")
		fc.AddFilter(imgFilter)
		fc.NativeDialog.ConnectResponse(func(responseId int) {
			if gtk.ResponseType(responseId) == gtk.ResponseAccept {
				if file := fc.FileChooser.File(); file != nil {
					if path := file.Path(); path != "" {
						newThumbPath = path
						thumbPreview.SetFilename(path)
					}
				}
			}
		})
		fc.NativeDialog.Show()
	})
	thumbRow.Append(browseBtn)
	thumbSection.Append(thumbRow)
	vbox.Append(thumbSection)

	// ── Pattern sections ───────────────────────────────────────────────────

	type collectFn func() []string

	buildSection := func(title string, initial []string) (*gtk.Box, collectFn) {
		section := gtk.NewBox(gtk.OrientationVertical, 6)

		heading := gtk.NewLabel(title)
		heading.SetHAlign(gtk.AlignStart)
		heading.AddCSSClass("heading")
		section.Append(heading)

		listBox := gtk.NewBox(gtk.OrientationVertical, 4)
		section.Append(listBox)

		var entries []*gtk.Entry

		addRow := func(text string) {
			row := gtk.NewBox(gtk.OrientationHorizontal, 4)
			entry := gtk.NewEntry()
			entry.SetText(text)
			entry.SetHExpand(true)

			capturedEntry := entry
			capturedRow := row

			removeBtn := gtk.NewButtonFromIconName("list-remove-symbolic")
			removeBtn.AddCSSClass("flat")
			removeBtn.ConnectClicked(func() {
				listBox.Remove(capturedRow)
				for i, e := range entries {
					if e == capturedEntry {
						entries = append(entries[:i], entries[i+1:]...)
						break
					}
				}
			})

			row.Append(entry)
			row.Append(removeBtn)
			listBox.Append(row)
			entries = append(entries, entry)
		}

		for _, p := range initial {
			addRow(p)
		}

		addBtn := gtk.NewButtonWithLabel("Add Pattern")
		addBtn.AddCSSClass("flat")
		addBtn.SetHAlign(gtk.AlignStart)
		addBtn.ConnectClicked(func() { addRow("") })
		section.Append(addBtn)

		collect := func() []string {
			var result []string
			for _, e := range entries {
				if t := e.Text(); t != "" {
					result = append(result, t)
				}
			}
			return result
		}

		return section, collect
	}

	stlPlainSec, collectSTLPlain := buildSection("STL plain", fp.STLPlain)
	stlPreSec, collectSTLPre := buildSection("STL presupported", fp.STLPresupported)
	lysPlainSec, collectLYSPlain := buildSection("LYS plain", fp.LYSPlain)
	lysPreSec, collectLYSPre := buildSection("LYS presupported", fp.LYSPresupported)
	uncutSec, collectUncut := buildSection("Uncut", fp.Uncut)

	vbox.Append(gtk.NewSeparator(gtk.OrientationHorizontal))
	vbox.Append(stlPlainSec)
	vbox.Append(gtk.NewSeparator(gtk.OrientationHorizontal))
	vbox.Append(stlPreSec)
	vbox.Append(gtk.NewSeparator(gtk.OrientationHorizontal))
	vbox.Append(lysPlainSec)
	vbox.Append(gtk.NewSeparator(gtk.OrientationHorizontal))
	vbox.Append(lysPreSec)
	vbox.Append(gtk.NewSeparator(gtk.OrientationHorizontal))
	vbox.Append(uncutSec)

	scrolled := gtk.NewScrolledWindow()
	scrolled.SetVExpand(true)
	scrolled.SetChild(vbox)

	// ── Button row ─────────────────────────────────────────────────────────
	btnRow := gtk.NewBox(gtk.OrientationHorizontal, 8)
	btnRow.SetHAlign(gtk.AlignEnd)
	btnRow.SetMarginTop(12)
	btnRow.SetMarginBottom(12)
	btnRow.SetMarginStart(12)
	btnRow.SetMarginEnd(12)

	cancelBtn := gtk.NewButtonWithLabel("Cancel")
	cancelBtn.ConnectClicked(func() { dialog.Destroy() })

	saveBtn := gtk.NewButtonWithLabel("Save")
	saveBtn.AddCSSClass("suggested-action")
	saveBtn.ConnectClicked(func() {
		ctx := context.Background()

		if newThumbPath != proj.ThumbnailPath {
			_ = database.Projects.UpdateThumbnail(ctx, proj.ID, newThumbPath)
		}

		newPatterns := repository.FolderPatterns{
			STLPlain:        collectSTLPlain(),
			STLPresupported: collectSTLPre(),
			LYSPlain:        collectLYSPlain(),
			LYSPresupported: collectLYSPre(),
			Uncut:           collectUncut(),
			Images:          fp.Images,
			Videos:          fp.Videos,
		}
		_ = database.Projects.UpdateFolderPatterns(ctx, proj.ID, newPatterns)

		dialog.Destroy()
		if onSaved != nil {
			onSaved()
		}
	})

	btnRow.Append(cancelBtn)
	btnRow.Append(saveBtn)

	// ── Layout ─────────────────────────────────────────────────────────────
	toolbarView := adw.NewToolbarView()
	toolbarView.AddTopBar(headerBar)
	toolbarView.SetContent(scrolled)
	toolbarView.AddBottomBar(btnRow)

	dialog.SetContent(toolbarView)
	dialog.Present()
}

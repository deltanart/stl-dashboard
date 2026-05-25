package project

import (
	"context"
	"fmt"
	"strings"

	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/user/stl-dashboard/internal/db"
	"github.com/user/stl-dashboard/internal/db/repository"
)

type View struct {
	Widget           *gtk.Box
	title            *gtk.Label
	list             *gtk.ListBox
	db               *db.Database
	onBack           func()
	projectID        int64
	progressLabel    *gtk.Label
	markAllBtn       *gtk.Button
	onProjectChanged func(int64)
	onEditRequested  func(int64)
}

func NewView(database *db.Database, onBack func(), onProjectChanged func(int64)) *View {
	v := &View{
		db:               database,
		onBack:           onBack,
		onProjectChanged: onProjectChanged,
	}

	v.Widget = gtk.NewBox(gtk.OrientationVertical, 0)

	header := gtk.NewBox(gtk.OrientationHorizontal, 8)
	header.SetMarginTop(8)
	header.SetMarginBottom(8)
	header.SetMarginStart(12)
	header.SetMarginEnd(12)

	backBtn := gtk.NewButtonFromIconName("go-previous-symbolic")
	backBtn.ConnectClicked(func() {
		if onBack != nil {
			onBack()
		}
	})
	header.Append(backBtn)

	v.title = gtk.NewLabel("")
	v.title.AddCSSClass("title-2")
	v.title.SetHAlign(gtk.AlignStart)
	header.Append(v.title)

	v.progressLabel = gtk.NewLabel("")
	v.progressLabel.SetHAlign(gtk.AlignStart)
	v.progressLabel.AddCSSClass("caption")
	v.progressLabel.SetHExpand(true)
	header.Append(v.progressLabel)

	v.markAllBtn = gtk.NewButtonWithLabel("Mark All Printed")
	v.markAllBtn.AddCSSClass("flat")
	v.markAllBtn.ConnectClicked(func() {
		v.markAllPrinted()
	})
	header.Append(v.markAllBtn)

	editBtn := gtk.NewButtonFromIconName("document-edit-symbolic")
	editBtn.AddCSSClass("flat")
	editBtn.SetTooltipText("Edit project")
	editBtn.ConnectClicked(func() {
		if v.onEditRequested != nil {
			v.onEditRequested(v.projectID)
		}
	})
	header.Append(editBtn)

	v.Widget.Append(header)

	sep := gtk.NewSeparator(gtk.OrientationHorizontal)
	v.Widget.Append(sep)

	scroll := gtk.NewScrolledWindow()
	scroll.SetVExpand(true)

	v.list = gtk.NewListBox()
	v.list.SetSelectionMode(gtk.SelectionNone)
	v.list.AddCSSClass("boxed-list")
	v.list.SetMarginTop(12)
	v.list.SetMarginBottom(12)
	v.list.SetMarginStart(12)
	v.list.SetMarginEnd(12)

	scroll.SetChild(v.list)
	v.Widget.Append(scroll)

	return v
}

func (v *View) SetOnEditRequested(fn func(int64)) {
	v.onEditRequested = fn
}

func (v *View) Load(ctx context.Context, projectID int64) error {
	v.projectID = projectID

	p, err := v.db.Projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	v.title.SetText(p.Name)

	parts, err := v.db.Parts.GetByProjectWithFiles(ctx, projectID)
	if err != nil {
		return err
	}

	for v.list.RowAtIndex(0) != nil {
		v.list.Remove(v.list.RowAtIndex(0))
	}

	for _, part := range parts {
		v.list.Append(v.buildPartRow(part))
	}

	v.refreshProgress(parts)

	return nil
}

func (v *View) refreshProgress(parts []repository.Part) {
	printed := 0
	for _, p := range parts {
		if p.IsPrinted {
			printed++
		}
	}
	if len(parts) == 0 {
		v.progressLabel.SetText("")
	} else {
		v.progressLabel.SetText(fmt.Sprintf("%d / %d parts printed", printed, len(parts)))
	}
	allDone := len(parts) > 0 && printed == len(parts)
	v.markAllBtn.SetSensitive(!allDone)
}

func (v *View) markAllPrinted() {
	projID := v.projectID
	go func() {
		parts, err := v.db.Parts.GetByProject(context.Background(), projID)
		if err != nil {
			return
		}
		for _, part := range parts {
			if !part.IsPrinted {
				_ = v.db.Parts.SetPrinted(context.Background(), part.ID, true)
			}
		}
		glib.IdleAdd(func() {
			_ = v.Load(context.Background(), projID)
			if v.onProjectChanged != nil {
				v.onProjectChanged(projID)
			}
		})
	}()
}

func (v *View) buildPartRow(part repository.Part) *gtk.ListBoxRow {
	row := gtk.NewListBoxRow()

	box := gtk.NewBox(gtk.OrientationHorizontal, 12)
	box.SetMarginTop(8)
	box.SetMarginBottom(8)
	box.SetMarginStart(12)
	box.SetMarginEnd(12)

	check := gtk.NewCheckButton()
	check.SetActive(part.IsPrinted)
	check.SetVAlign(gtk.AlignCenter)

	partID := part.ID
	check.ConnectToggled(func() {
		active := check.Active()
		projID := v.projectID
		go func() {
			_ = v.db.Parts.SetPrinted(context.Background(), partID, active)
			parts, err := v.db.Parts.GetByProject(context.Background(), projID)
			if err != nil {
				return
			}
			glib.IdleAdd(func() {
				v.refreshProgress(parts)
				applyPrintedStyle(row, active)
				if v.onProjectChanged != nil {
					v.onProjectChanged(projID)
				}
			})
		}()
	})

	box.Append(check)

	infoBox := gtk.NewBox(gtk.OrientationVertical, 2)
	infoBox.SetHExpand(true)

	label := gtk.NewLabel(part.Name)
	label.SetHAlign(gtk.AlignStart)
	label.AddCSSClass("body")
	infoBox.Append(label)

	if chips := buildFileChips(part.Files); chips != nil {
		infoBox.Append(chips)
	}

	box.Append(infoBox)
	row.SetChild(box)

	applyPrintedStyle(row, part.IsPrinted)

	return row
}

func applyPrintedStyle(row *gtk.ListBoxRow, printed bool) {
	if printed {
		row.AddCSSClass("printed-part")
		row.RemoveCSSClass("unprinted-part")
	} else {
		row.AddCSSClass("unprinted-part")
		row.RemoveCSSClass("printed-part")
	}
}

// buildFileChips returns a horizontal box of small type labels, or nil if no
// files are associated with the part.
func buildFileChips(files []repository.FileEntry) *gtk.Box {
	type chipKey struct{ fileType, variant string }
	seen := make(map[chipKey]bool)
	var labels []string

	for _, f := range files {
		k := chipKey{f.FileType, f.Variant}
		if seen[k] {
			continue
		}
		seen[k] = true
		labels = append(labels, chipLabel(f.FileType, f.Variant))
	}

	if len(labels) == 0 {
		return nil
	}

	box := gtk.NewBox(gtk.OrientationHorizontal, 4)
	for _, l := range labels {
		chip := gtk.NewLabel(l)
		chip.AddCSSClass("caption")
		chip.AddCSSClass("file-chip")
		box.Append(chip)
	}
	return box
}

func chipLabel(fileType, variant string) string {
	ft := strings.ToUpper(fileType)
	switch variant {
	case string(db.VariantPresupported):
		return ft + " PS"
	case string(db.VariantUncut):
		return "Uncut"
	default:
		return ft
	}
}

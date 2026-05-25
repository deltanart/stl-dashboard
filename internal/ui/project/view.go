package project

import (
	"context"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/user/stl-dashboard/internal/db"
	"github.com/user/stl-dashboard/internal/db/repository"
)

type View struct {
	Widget *gtk.Box
	title  *gtk.Label
	list   *gtk.ListBox
	db     *db.Database
	onBack func()
}

func NewView(database *db.Database, onBack func()) *View {
	v := &View{
		db:     database,
		onBack: onBack,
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
	v.title.SetHExpand(true)
	header.Append(v.title)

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

func (v *View) Load(ctx context.Context, projectID int64) error {
	p, err := v.db.Projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	v.title.SetText(p.Name)

	parts, err := v.db.Parts.GetByProject(ctx, projectID)
	if err != nil {
		return err
	}

	for v.list.RowAtIndex(0) != nil {
		v.list.Remove(v.list.RowAtIndex(0))
	}

	for _, part := range parts {
		v.list.Append(v.buildPartRow(part))
	}

	return nil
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
		go func() {
			_ = v.db.Parts.SetPrinted(context.Background(), partID, active)
		}()
	})

	box.Append(check)

	label := gtk.NewLabel(part.Name)
	label.SetHAlign(gtk.AlignStart)
	label.SetHExpand(true)
	label.AddCSSClass("body")
	box.Append(label)

	row.SetChild(box)
	return row
}

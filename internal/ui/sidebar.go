package ui

import (
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/user/stl-dashboard/internal/db/repository"
)

type Sidebar struct {
	Box      *gtk.Box
	listBox  *gtk.ListBox
	onSelect func(artistID int64)
	rows     []sidebarRow
}

type sidebarRow struct {
	row      *gtk.ListBoxRow
	artistID int64
}

func NewSidebar(onSelect func(artistID int64)) *Sidebar {
	s := &Sidebar{onSelect: onSelect}

	s.Box = gtk.NewBox(gtk.OrientationVertical, 0)

	header := gtk.NewLabel("STL Dashboard")
	header.AddCSSClass("title-1")
	header.SetMarginTop(12)
	header.SetMarginBottom(12)
	header.SetMarginStart(12)
	header.SetMarginEnd(12)
	header.SetHAlign(gtk.AlignStart)
	s.Box.Append(header)

	sep := gtk.NewSeparator(gtk.OrientationHorizontal)
	s.Box.Append(sep)

	s.listBox = gtk.NewListBox()
	s.listBox.SetSelectionMode(gtk.SelectionSingle)
	s.listBox.ConnectRowActivated(func(row *gtk.ListBoxRow) {
		idx := row.Index()
		if idx >= 0 && idx < len(s.rows) {
			if s.onSelect != nil {
				s.onSelect(s.rows[idx].artistID)
			}
		}
	})

	scroll := gtk.NewScrolledWindow()
	scroll.SetVExpand(true)
	scroll.SetPolicy(gtk.PolicyNever, gtk.PolicyAutomatic)
	scroll.SetChild(s.listBox)
	s.Box.Append(scroll)

	return s
}

func (s *Sidebar) Populate(artists []repository.Artist) {
	for s.listBox.RowAtIndex(0) != nil {
		s.listBox.Remove(s.listBox.RowAtIndex(0))
	}
	s.rows = nil

	s.addRow("All Projects", 0)

	if len(artists) > 0 {
		sep := gtk.NewSeparator(gtk.OrientationHorizontal)
		sepRow := gtk.NewListBoxRow()
		sepRow.SetChild(sep)
		sepRow.SetActivatable(false)
		sepRow.SetSelectable(false)
		s.listBox.Append(sepRow)
		// placeholder entry so index math stays aligned
		s.rows = append(s.rows, sidebarRow{row: sepRow, artistID: -1})
	}

	for _, a := range artists {
		s.addRow(a.Name, a.ID)
	}

	if first := s.listBox.RowAtIndex(0); first != nil {
		s.listBox.SelectRow(first)
	}
}

func (s *Sidebar) addRow(label string, artistID int64) {
	lbl := gtk.NewLabel(label)
	lbl.SetHAlign(gtk.AlignStart)
	lbl.SetMarginTop(8)
	lbl.SetMarginBottom(8)
	lbl.SetMarginStart(12)
	lbl.SetMarginEnd(12)

	row := gtk.NewListBoxRow()
	row.SetChild(lbl)
	s.listBox.Append(row)
	s.rows = append(s.rows, sidebarRow{row: row, artistID: artistID})
}

func (s *Sidebar) SetActiveArtist(id int64) {
	for _, r := range s.rows {
		if r.artistID == id {
			s.listBox.SelectRow(r.row)
			return
		}
	}
}

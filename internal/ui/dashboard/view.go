package dashboard

import (
	"context"
	"strconv"
	"strings"
	"sync"

	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	coreglib "github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/user/stl-dashboard/internal/db/repository"
	"github.com/user/stl-dashboard/internal/thumbs"
)

// cardMap associates each ListItem box with its Card so we can retrieve it in
// bind/unbind without storing Go pointers inside GTK objects.
var cardMap sync.Map // key: uintptr(box.Native()), value: *Card

// View is the project grid shown as the main dashboard content.
type View struct {
	Widget *gtk.Stack

	scroll *gtk.ScrolledWindow
	grid   *gtk.GridView
	empty  *adw.StatusPage
	model  *ProjectModel
	filter *gtk.FilterListModel
	cusFilter *gtk.CustomFilter

	artistFilter int64
	searchQuery  string

	onProjectSelected func(int64)
	db                repository.ProjectRepository
	thumbs            *thumbs.Service
}

func NewView(db repository.ProjectRepository, svc *thumbs.Service, onProjectSelected func(int64)) *View {
	v := &View{
		db:                db,
		thumbs:            svc,
		onProjectSelected: onProjectSelected,
	}

	v.Widget = gtk.NewStack()
	v.Widget.SetTransitionType(gtk.StackTransitionTypeCrossfade)

	v.empty = adw.NewStatusPage()
	v.empty.SetIconName("folder-open-symbolic")
	v.empty.SetTitle("No Projects Found")
	v.empty.SetDescription("Start a scan to discover your 3D print files.")
	v.Widget.AddNamed(v.empty, "empty")

	v.model = NewProjectModel()

	v.cusFilter = gtk.NewCustomFilter(func(obj *coreglib.Object) bool {
		strObj := obj.Cast().(*gtk.StringObject)
		p, ok := v.model.GetByStringID(strObj.String())
		if !ok {
			return false
		}
		if v.artistFilter != 0 && p.ArtistID != v.artistFilter {
			return false
		}
		if v.searchQuery != "" {
			return strings.Contains(strings.ToLower(p.Name), strings.ToLower(v.searchQuery))
		}
		return true
	})

	v.filter = gtk.NewFilterListModel(v.model.List, &v.cusFilter.Filter)

	factory := gtk.NewSignalListItemFactory()
	factory.ConnectSetup(func(obj *coreglib.Object) {
		listItem := obj.Cast().(*gtk.ListItem)
		card := NewCard()
		listItem.SetChild(card.Box)
		cardMap.Store(uintptr(coreglib.InternObject(card.Box).Native()), card)
	})
	factory.ConnectBind(func(obj *coreglib.Object) {
		listItem := obj.Cast().(*gtk.ListItem)
		strObj := listItem.Item().Cast().(*gtk.StringObject)
		p, ok := v.model.GetByStringID(strObj.String())
		if !ok {
			return
		}
		if card := getCard(listItem); card != nil {
			card.Bind(p, v.thumbs)
		}
	})
	factory.ConnectUnbind(func(obj *coreglib.Object) {
		listItem := obj.Cast().(*gtk.ListItem)
		if card := getCard(listItem); card != nil {
			card.Unbind()
		}
	})
	factory.ConnectTeardown(func(obj *coreglib.Object) {
		listItem := obj.Cast().(*gtk.ListItem)
		if child := listItem.Child(); child != nil {
			if box, ok := child.(*gtk.Box); ok {
				cardMap.Delete(uintptr(coreglib.InternObject(box).Native()))
			}
		}
	})

	sel := gtk.NewNoSelection(v.filter)
	v.grid = gtk.NewGridView(sel, &factory.ListItemFactory)
	v.grid.SetMaxColumns(6)
	v.grid.SetMinColumns(2)
	v.grid.ConnectActivate(func(pos uint) {
		item := v.filter.Item(pos)
		if item == nil {
			return
		}
		strVal := item.Cast().(*gtk.StringObject).String()
		id, err := strconv.ParseInt(strVal, 10, 64)
		if err == nil && v.onProjectSelected != nil {
			v.onProjectSelected(id)
		}
	})

	v.scroll = gtk.NewScrolledWindow()
	v.scroll.SetVExpand(true)
	v.scroll.SetHExpand(true)
	v.scroll.SetChild(v.grid)
	v.Widget.AddNamed(v.scroll, "grid")

	return v
}

func (v *View) Load(ctx context.Context) error {
	projects, err := v.db.GetAllWithProgress(ctx)
	if err != nil {
		return err
	}
	v.model.Clear()
	for _, p := range projects {
		v.model.Append(p)
	}
	v.updateEmptyState()
	return nil
}

func (v *View) SetArtistFilter(artistID int64) {
	v.artistFilter = artistID
	v.cusFilter.Changed(gtk.FilterChangeDifferent)
	v.updateEmptyState()
}

func (v *View) SetSearchFilter(query string) {
	v.searchQuery = query
	v.cusFilter.Changed(gtk.FilterChangeDifferent)
	v.updateEmptyState()
}

func (v *View) UpdateProject(p repository.Project) {
	v.model.Update(p)
	v.cusFilter.Changed(gtk.FilterChangeDifferent)
}

func (v *View) updateEmptyState() {
	if v.filter.NItems() == 0 {
		v.Widget.SetVisibleChildName("empty")
	} else {
		v.Widget.SetVisibleChildName("grid")
	}
}

func getCard(listItem *gtk.ListItem) *Card {
	child := listItem.Child()
	if child == nil {
		return nil
	}
	box, ok := child.(*gtk.Box)
	if !ok {
		return nil
	}
	val, ok := cardMap.Load(uintptr(coreglib.InternObject(box).Native()))
	if !ok {
		return nil
	}
	return val.(*Card)
}

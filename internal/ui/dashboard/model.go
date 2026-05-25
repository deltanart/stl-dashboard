package dashboard

import (
	"strconv"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/user/stl-dashboard/internal/db/repository"
)

// ProjectModel couples a gtk.StringList (storing stringified project IDs) with
// a map for fast data lookup. gtk.StringList implements gio.ListModel, so it
// can be used directly with gtk.FilterListModel / gtk.SortListModel.
type ProjectModel struct {
	List     *gtk.StringList
	byID     map[int64]repository.Project
	ordered  []int64 // same order as List
}

func NewProjectModel() *ProjectModel {
	return &ProjectModel{
		List:    gtk.NewStringList(nil),
		byID:    make(map[int64]repository.Project),
		ordered: nil,
	}
}

func (m *ProjectModel) Append(p repository.Project) {
	m.List.Append(strconv.FormatInt(p.ID, 10))
	m.byID[p.ID] = p
	m.ordered = append(m.ordered, p.ID)
}

func (m *ProjectModel) Update(p repository.Project) {
	m.byID[p.ID] = p
}

func (m *ProjectModel) Clear() {
	n := m.List.NItems()
	if n > 0 {
		m.List.Splice(0, n, nil)
	}
	m.byID = make(map[int64]repository.Project)
	m.ordered = m.ordered[:0]
}

// GetByStringID parses a stringified project ID and returns the project.
func (m *ProjectModel) GetByStringID(s string) (repository.Project, bool) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return repository.Project{}, false
	}
	p, ok := m.byID[id]
	return p, ok
}

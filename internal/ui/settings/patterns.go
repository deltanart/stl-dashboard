package settings

import (
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/user/stl-dashboard/internal/db/repository"
)

// patternEditor renders editable lists of folder-name patterns for every
// FolderPatterns category. It can be re-loaded with a different set (used when
// switching the selected artist) and collected back into a FolderPatterns.
type patternEditor struct {
	Widget   *gtk.Box
	sections []*patternSection
}

type patternSection struct {
	box     *gtk.Box
	listBox *gtk.Box
	entries []*gtk.Entry
	field   func(*repository.FolderPatterns) *[]string
}

func newPatternEditor() *patternEditor {
	pe := &patternEditor{Widget: gtk.NewBox(gtk.OrientationVertical, 12)}

	categories := []struct {
		title string
		field func(*repository.FolderPatterns) *[]string
	}{
		{"STL plain", func(fp *repository.FolderPatterns) *[]string { return &fp.STLPlain }},
		{"STL presupported", func(fp *repository.FolderPatterns) *[]string { return &fp.STLPresupported }},
		{"LYS plain", func(fp *repository.FolderPatterns) *[]string { return &fp.LYSPlain }},
		{"LYS presupported", func(fp *repository.FolderPatterns) *[]string { return &fp.LYSPresupported }},
		{"Uncut", func(fp *repository.FolderPatterns) *[]string { return &fp.Uncut }},
		{"Images", func(fp *repository.FolderPatterns) *[]string { return &fp.Images }},
		{"Videos", func(fp *repository.FolderPatterns) *[]string { return &fp.Videos }},
	}

	for _, c := range categories {
		sec := newPatternSection(c.title, c.field)
		pe.sections = append(pe.sections, sec)
		pe.Widget.Append(gtk.NewSeparator(gtk.OrientationHorizontal))
		pe.Widget.Append(sec.box)
	}
	return pe
}

// Load replaces the editor's contents with the given patterns.
func (pe *patternEditor) Load(fp repository.FolderPatterns) {
	for _, sec := range pe.sections {
		sec.load(*sec.field(&fp))
	}
}

// Collect gathers the current entries into a FolderPatterns value.
func (pe *patternEditor) Collect() repository.FolderPatterns {
	var fp repository.FolderPatterns
	for _, sec := range pe.sections {
		*sec.field(&fp) = sec.collect()
	}
	return fp
}

func newPatternSection(title string, field func(*repository.FolderPatterns) *[]string) *patternSection {
	s := &patternSection{
		box:     gtk.NewBox(gtk.OrientationVertical, 6),
		listBox: gtk.NewBox(gtk.OrientationVertical, 4),
		field:   field,
	}

	heading := gtk.NewLabel(title)
	heading.SetHAlign(gtk.AlignStart)
	heading.AddCSSClass("heading")
	s.box.Append(heading)
	s.box.Append(s.listBox)

	addBtn := gtk.NewButtonWithLabel("Add Pattern")
	addBtn.AddCSSClass("flat")
	addBtn.SetHAlign(gtk.AlignStart)
	addBtn.ConnectClicked(func() { s.addRow("") })
	s.box.Append(addBtn)

	return s
}

func (s *patternSection) addRow(text string) {
	row := gtk.NewBox(gtk.OrientationHorizontal, 4)
	entry := gtk.NewEntry()
	entry.SetText(text)
	entry.SetHExpand(true)

	removeBtn := gtk.NewButtonFromIconName("list-remove-symbolic")
	removeBtn.AddCSSClass("flat")
	removeBtn.ConnectClicked(func() {
		s.listBox.Remove(row)
		for i, e := range s.entries {
			if e == entry {
				s.entries = append(s.entries[:i], s.entries[i+1:]...)
				break
			}
		}
	})

	row.Append(entry)
	row.Append(removeBtn)
	s.listBox.Append(row)
	s.entries = append(s.entries, entry)
}

func (s *patternSection) load(values []string) {
	for s.listBox.FirstChild() != nil {
		s.listBox.Remove(s.listBox.FirstChild())
	}
	s.entries = nil
	for _, v := range values {
		s.addRow(v)
	}
}

func (s *patternSection) collect() []string {
	var result []string
	for _, e := range s.entries {
		if t := e.Text(); t != "" {
			result = append(result, t)
		}
	}
	return result
}

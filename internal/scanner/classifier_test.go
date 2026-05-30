package scanner

import (
	"testing"

	"github.com/user/stl-dashboard/internal/db"
	"github.com/user/stl-dashboard/internal/db/repository"
)

func TestClassifyFolderWildcards(t *testing.T) {
	patterns := repository.FolderPatterns{
		STLPlain:        []string{"*_no_supports", "STL"},
		STLPresupported: []string{"*_pre_supported_stl", "Presupported"},
		Uncut:           []string{"*_uncut"},
		Images:          []string{"*_uncut/renders/", "renders"},
	}

	cases := []struct {
		relDir      string
		wantVariant db.FileVariant
		wantMatch   bool
	}{
		{"Knolan_no_supports", db.VariantPlain, true},
		{"Knolan_pre_supported_stl", db.VariantPresupported, true},
		{"Knolan_uncut", db.VariantUncut, true},
		{"Knolan_uncut/renders", db.VariantPlain, true},          // nested + wildcard
		{"deep/path/Knolan_uncut/renders", db.VariantPlain, true}, // trailing match at depth
		{"renders", db.VariantPlain, true},                        // bare segment
		{"STL", db.VariantPlain, true},                            // exact, case-insensitive below
		{"stl", db.VariantPlain, true},
		{"something_else", db.VariantPlain, false},
		{"", db.VariantPlain, false},
		{"renders/foobar", db.VariantPlain, false},        // trailing seg matches nothing
		{"renders/Knolan_uncut", db.VariantUncut, true},   // trailing *_uncut still wins
	}

	for _, c := range cases {
		gotVariant, gotMatch := ClassifyFolder(c.relDir, patterns)
		if gotMatch != c.wantMatch || (c.wantMatch && gotVariant != c.wantVariant) {
			t.Errorf("ClassifyFolder(%q) = (%v, %v), want (%v, %v)",
				c.relDir, gotVariant, gotMatch, c.wantVariant, c.wantMatch)
		}
	}
}

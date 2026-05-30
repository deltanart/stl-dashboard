package scanner

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/user/stl-dashboard/internal/db"
	"github.com/user/stl-dashboard/internal/db/repository"
)

type Classification struct {
	FileType db.FileType
}

func ClassifyFile(filename string) Classification {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".stl":
		return Classification{FileType: db.FileTypeSTL}
	case ".lys", ".lychee":
		return Classification{FileType: db.FileTypeLYS}
	case ".jpg", ".jpeg", ".png", ".webp":
		return Classification{FileType: db.FileTypeImage}
	case ".mp4", ".mov", ".webm":
		return Classification{FileType: db.FileTypeVideo}
	default:
		return Classification{FileType: db.FileTypeUnknown}
	}
}

// ClassifyFolder maps a folder path (relative to the project root, "/"-separated)
// to a file variant by matching it against the configured patterns. Presupported
// and uncut win over plain.
func ClassifyFolder(relDir string, patterns repository.FolderPatterns) (db.FileVariant, bool) {
	switch {
	case matchFolder(relDir, patterns.STLPresupported),
		matchFolder(relDir, patterns.LYSPresupported):
		return db.VariantPresupported, true
	case matchFolder(relDir, patterns.Uncut):
		return db.VariantUncut, true
	case matchFolder(relDir, patterns.STLPlain),
		matchFolder(relDir, patterns.LYSPlain),
		matchFolder(relDir, patterns.Images),
		matchFolder(relDir, patterns.Videos):
		return db.VariantPlain, true
	}
	return db.VariantPlain, false
}

// matchFolder reports whether relDir matches any of the given patterns. Patterns
// support shell globs (`*`, `?`, `[…]`) per path segment and may contain `/` to
// match nested folders. A pattern matches when its segments line up with the
// trailing segments of relDir, so `renders` matches `foo_uncut/renders` and
// `*_uncut/renders` matches `Bar_uncut/renders`. Matching is case-insensitive.
func matchFolder(relDir string, patterns []string) bool {
	if relDir == "" {
		return false
	}
	segs := strings.Split(strings.ToLower(relDir), "/")
	for _, p := range patterns {
		p = strings.Trim(strings.ToLower(strings.TrimSpace(p)), "/")
		if p == "" {
			continue
		}
		if matchTrailingSegments(segs, strings.Split(p, "/")) {
			return true
		}
	}
	return false
}

func matchTrailingSegments(segs, patSegs []string) bool {
	if len(patSegs) > len(segs) {
		return false
	}
	offset := len(segs) - len(patSegs)
	for i, ps := range patSegs {
		if ok, err := path.Match(ps, segs[offset+i]); err != nil || !ok {
			return false
		}
	}
	return true
}

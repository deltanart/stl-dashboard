package scanner

import (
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

func ClassifyFolder(folderName string, patterns repository.FolderPatterns) (db.FileVariant, bool) {
	lower := strings.ToLower(folderName)

	for _, p := range patterns.STLPresupported {
		if strings.ToLower(p) == lower {
			return db.VariantPresupported, true
		}
	}
	for _, p := range patterns.LYSPresupported {
		if strings.ToLower(p) == lower {
			return db.VariantPresupported, true
		}
	}
	for _, p := range patterns.Uncut {
		if strings.ToLower(p) == lower {
			return db.VariantUncut, true
		}
	}
	for _, p := range patterns.STLPlain {
		if strings.ToLower(p) == lower {
			return db.VariantPlain, true
		}
	}
	for _, p := range patterns.LYSPlain {
		if strings.ToLower(p) == lower {
			return db.VariantPlain, true
		}
	}
	for _, p := range patterns.Images {
		if strings.ToLower(p) == lower {
			return db.VariantPlain, true
		}
	}
	for _, p := range patterns.Videos {
		if strings.ToLower(p) == lower {
			return db.VariantPlain, true
		}
	}

	return db.VariantPlain, false
}

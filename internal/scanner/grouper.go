package scanner

import (
	"path/filepath"
	"strings"

	"github.com/user/stl-dashboard/internal/db"
	"github.com/user/stl-dashboard/internal/db/repository"
)

type RawFile struct {
	AbsolutePath string
	RelDir       string // folder path relative to the project root, "/"-separated
	FileName     string
}

type GroupedFile struct {
	FileType db.FileType
	Variant  db.FileVariant
	AbsPath  string
}

var suffixesToRemove = []string{
	"presupported",
	"supported",
	"_supp",
	"_s",
	"uncut",
}

func NormalizeName(filename string) string {
	name := strings.ToLower(strings.TrimSuffix(filename, filepath.Ext(filename)))
	name = strings.ReplaceAll(name, " ", "_")

	for _, suffix := range suffixesToRemove {
		for _, sep := range []string{"_", " ", ""} {
			name = strings.TrimSuffix(name, sep+suffix)
		}
	}

	return strings.Trim(name, "_")
}

func GroupFiles(files []RawFile, patterns repository.FolderPatterns) map[string][]GroupedFile {
	groups := make(map[string][]GroupedFile)

	for _, f := range files {
		cls := ClassifyFile(f.FileName)
		if cls.FileType == db.FileTypeUnknown {
			continue
		}
		variant, _ := ClassifyFolder(f.RelDir, patterns)
		key := NormalizeName(f.FileName)
		if key == "" {
			continue
		}
		groups[key] = append(groups[key], GroupedFile{
			FileType: cls.FileType,
			Variant:  variant,
			AbsPath:  f.AbsolutePath,
		})
	}

	return groups
}

package scanner

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/user/stl-dashboard/internal/db"
	"github.com/user/stl-dashboard/internal/db/repository"
)

type Progress struct {
	Current int
	Total   int
	Name    string
}

type Scanner struct {
	database *db.Database
	baseDir  string
}

func NewScanner(database *db.Database, baseDir string) *Scanner {
	return &Scanner{database: database, baseDir: filepath.Clean(baseDir)}
}

func (s *Scanner) Scan(ctx context.Context, progressFn func(Progress)) []error {
	scanStart := time.Now()
	var errs []error

	artistDirs, err := readSubdirs(s.baseDir)
	if err != nil {
		return []error{err}
	}

	var allProjects []struct {
		project *repository.Project
		artist  *repository.Artist
	}

	for _, artistDir := range artistDirs {
		artistName := filepath.Base(artistDir)
		artist, err := s.database.Artists.Create(ctx, artistName, artistDir)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		projectDirs, err := readSubdirs(artistDir)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		for _, projDir := range projectDirs {
			projName := filepath.Base(projDir)
			project, err := s.database.Projects.Create(ctx, artist.ID, projName, projDir)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			allProjects = append(allProjects, struct {
				project *repository.Project
				artist  *repository.Artist
			}{project, artist})
		}
	}

	for i, item := range allProjects {
		if ctx.Err() != nil {
			break
		}
		if err := s.scanProjectDir(ctx, item.project); err != nil {
			errs = append(errs, err)
		}
		if progressFn != nil {
			progressFn(Progress{Current: i + 1, Total: len(allProjects), Name: item.project.Name})
		}
	}

	_, _ = s.database.Files.DeleteMissing(ctx, scanStart)
	s.cleanupStale(ctx)

	return errs
}

func (s *Scanner) ScanProject(ctx context.Context, projectID int64) error {
	project, err := s.database.Projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	return s.scanProjectDir(ctx, project)
}

func (s *Scanner) scanProjectDir(ctx context.Context, project *repository.Project) error {
	patterns := project.FolderPatterns
	// Project-specific patterns take priority; otherwise fall back to the
	// artist's default folder patterns (if any are configured).
	if patterns.IsEmpty() {
		if artist, err := s.database.Artists.GetByID(ctx, project.ArtistID); err == nil {
			patterns = artist.FolderPatterns
		}
	}

	thumb := findThumbnail(project.BasePath, patterns)
	if thumb != "" && thumb != project.ThumbnailPath {
		_ = s.database.Projects.UpdateThumbnail(ctx, project.ID, thumb)
	}

	var rawFiles []RawFile
	base := filepath.Clean(project.BasePath)
	_ = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != base && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		relDir := relDirOf(base, path)
		if relDir == "" {
			// Files directly in the project root are not parts (the project
			// preview lives here); only files inside subfolders are scanned.
			return nil
		}
		rawFiles = append(rawFiles, RawFile{
			AbsolutePath: path,
			RelDir:       relDir,
			FileName:     d.Name(),
		})
		return nil
	})

	groups := GroupFiles(rawFiles, patterns)
	sortOrder := 0
	for partName, files := range groups {
		part, err := s.database.Parts.UpsertByName(ctx, project.ID, partName)
		if err != nil {
			continue
		}
		for _, gf := range files {
			info, _ := os.Stat(gf.AbsPath)
			size := int64(0)
			if info != nil {
				size = info.Size()
			}
			_, _ = s.database.Files.UpsertByPath(ctx, part.ID,
				string(gf.FileType), string(gf.Variant), gf.AbsPath, size)
		}
		sortOrder++
	}

	return nil
}

func (s *Scanner) cleanupStale(ctx context.Context) {
	artists, err := s.database.Artists.GetAll(ctx)
	if err != nil {
		return
	}
	for _, a := range artists {
		if _, err := os.Stat(a.BasePath); os.IsNotExist(err) {
			_ = s.database.Artists.Delete(ctx, a.ID)
		}
	}
	projects, err := s.database.Projects.GetAllWithProgress(ctx)
	if err != nil {
		return
	}
	for _, p := range projects {
		if _, err := os.Stat(p.BasePath); os.IsNotExist(err) {
			_ = s.database.Projects.Delete(ctx, p.ID)
		}
	}
}

func readSubdirs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			dirs = append(dirs, filepath.Join(dir, e.Name()))
		}
	}
	return dirs, nil
}

func findThumbnail(projectDir string, patterns repository.FolderPatterns) string {
	base := filepath.Clean(projectDir)

	// Prefer an image lying directly in the project folder (e.g. preview.jpg).
	if entries, err := os.ReadDir(base); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if ClassifyFile(e.Name()).FileType == db.FileTypeImage {
				return filepath.Join(base, e.Name())
			}
		}
	}

	// Otherwise take the first image inside a folder matching the Images patterns.
	var found string
	_ = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != base && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if ClassifyFile(d.Name()).FileType != db.FileTypeImage {
			return nil
		}
		if matchFolder(relDirOf(base, path), patterns.Images) {
			found = path
			return fs.SkipAll
		}
		return nil
	})
	return found
}

// relDirOf returns the folder containing path, relative to base, as a
// "/"-separated string. It is "" for files directly in base.
func relDirOf(base, path string) string {
	rel, err := filepath.Rel(base, filepath.Dir(path))
	if err != nil || rel == "." {
		return ""
	}
	return filepath.ToSlash(rel)
}

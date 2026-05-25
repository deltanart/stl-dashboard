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

	thumb := findThumbnail(project.BasePath, patterns)
	if thumb != "" && thumb != project.ThumbnailPath {
		_ = s.database.Projects.UpdateThumbnail(ctx, project.ID, thumb)
	}

	var rawFiles []RawFile
	subdirs, _ := readSubdirs(project.BasePath)
	for _, subdir := range subdirs {
		folderName := filepath.Base(subdir)
		entries, err := os.ReadDir(subdir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			rawFiles = append(rawFiles, RawFile{
				AbsolutePath: filepath.Join(subdir, entry.Name()),
				FolderName:   folderName,
				FileName:     entry.Name(),
			})
		}
	}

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
	entries, err := os.ReadDir(projectDir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		cls := ClassifyFile(e.Name())
		if cls.FileType == db.FileTypeImage {
			return filepath.Join(projectDir, e.Name())
		}
	}

	for _, imgDir := range patterns.Images {
		dir := filepath.Join(projectDir, imgDir)
		if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			cls := ClassifyFile(d.Name())
			if cls.FileType == db.FileTypeImage {
				return &foundFile{path: path}
			}
			return nil
		}); err != nil {
			if ff, ok := err.(*foundFile); ok {
				return ff.path
			}
		}
	}
	return ""
}

type foundFile struct{ path string }

func (f *foundFile) Error() string { return f.path }

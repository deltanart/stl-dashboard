package scanner

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/fsnotify/fsnotify"
	"github.com/user/stl-dashboard/internal/db"
)

const debounceDuration = 2 * time.Second

type Watcher struct {
	scanner  *Scanner
	database *db.Database
	baseDir  string
	watcher  *fsnotify.Watcher
}

func NewWatcher(s *Scanner, database *db.Database, baseDir string) *Watcher {
	return &Watcher{
		scanner:  s,
		database: database,
		baseDir:  filepath.Clean(baseDir),
	}
}

func (w *Watcher) Start(ctx context.Context, onProjectUpdated func(projectID int64)) error {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	w.watcher = fw

	if err := w.addRecursive(w.baseDir, 0); err != nil {
		fw.Close()
		return err
	}

	var (
		mu      sync.Mutex
		timers  = make(map[int64]*time.Timer)
	)

	fire := func(projectID int64) {
		mu.Lock()
		if t, ok := timers[projectID]; ok {
			t.Stop()
		}
		id := projectID
		timers[id] = time.AfterFunc(debounceDuration, func() {
			mu.Lock()
			delete(timers, id)
			mu.Unlock()
			if ctx.Err() != nil {
				return
			}
			if err := w.scanner.ScanProject(ctx, id); err == nil {
				glib.IdleAdd(func() { onProjectUpdated(id) })
			}
		})
		mu.Unlock()
	}

	go func() {
		defer fw.Close()
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-fw.Events:
				if !ok {
					return
				}
				projectID := w.projectIDForPath(ctx, event.Name)
				if projectID != 0 {
					fire(projectID)
				}
			case <-fw.Errors:
			}
		}
	}()

	return nil
}

func (w *Watcher) Stop() {
	if w.watcher != nil {
		w.watcher.Close()
	}
}

func (w *Watcher) addRecursive(dir string, depth int) error {
	if depth > 3 {
		return nil
	}
	if err := w.watcher.Add(dir); err != nil {
		return err
	}
	subdirs, err := readSubdirs(dir)
	if err != nil {
		return nil
	}
	for _, sub := range subdirs {
		w.addRecursive(sub, depth+1)
	}
	return nil
}

func (w *Watcher) projectIDForPath(ctx context.Context, path string) int64 {
	clean := filepath.Clean(path)
	rel, err := filepath.Rel(w.baseDir, clean)
	if err != nil {
		return 0
	}
	parts := strings.SplitN(filepath.ToSlash(rel), "/", 3)
	if len(parts) < 2 {
		return 0
	}
	artistName := parts[0]
	projectName := parts[1]
	projectPath := filepath.Join(w.baseDir, artistName, projectName)
	proj, err := w.database.Projects.GetByBasePath(ctx, projectPath)
	if err != nil {
		return 0
	}
	return proj.ID
}

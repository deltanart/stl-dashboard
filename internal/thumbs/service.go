package thumbs

import (
	"context"
	"os"

	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/user/stl-dashboard/internal/db"
)

const workerCount = 4
const queueBuffer = 100

type Request struct {
	SourcePath string
	OnComplete func(cachePath string)
	OnError    func(err error)
}

type Service struct {
	cacheDir string
	database *db.Database
	queue    chan Request
}

func NewService(cacheDir string, database *db.Database) *Service {
	os.MkdirAll(cacheDir, 0755)
	return &Service{
		cacheDir: cacheDir,
		database: database,
		queue:    make(chan Request, queueBuffer),
	}
}

func (s *Service) Start(ctx context.Context) {
	for range workerCount {
		go s.worker(ctx)
	}
}

func (s *Service) Request(req Request) {
	cachePath := CachePath(s.cacheDir, req.SourcePath)
	if ok, _ := IsCached(cachePath, req.SourcePath); ok {
		cp := cachePath
		glib.IdleAdd(func() { req.OnComplete(cp) })
		return
	}

	select {
	case s.queue <- req:
	default:
		if req.OnError != nil {
			go req.OnError(context.DeadlineExceeded)
		}
	}
}

func (s *Service) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case req := <-s.queue:
			cachePath := CachePath(s.cacheDir, req.SourcePath)
			err := Generate(req.SourcePath, cachePath)
			if err != nil {
				if req.OnError != nil {
					e := err
					glib.IdleAdd(func() { req.OnError(e) })
				}
			} else {
				cp := cachePath
				glib.IdleAdd(func() { req.OnComplete(cp) })
			}
		}
	}
}

func (s *Service) ClearCache() error {
	if err := os.RemoveAll(s.cacheDir); err != nil {
		return err
	}
	return os.MkdirAll(s.cacheDir, 0755)
}

func (s *Service) CacheSize() (int64, error) {
	var total int64
	err := walkDir(s.cacheDir, func(size int64) { total += size })
	return total, err
}

func walkDir(dir string, fn func(int64)) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		path := dir + "/" + e.Name()
		if e.IsDir() {
			walkDir(path, fn)
		} else {
			info, err := e.Info()
			if err == nil {
				fn(info.Size())
			}
		}
	}
	return nil
}

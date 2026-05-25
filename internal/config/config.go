package config

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"

	"github.com/user/stl-dashboard/internal/db"
	"github.com/user/stl-dashboard/internal/db/repository"
)

var defaultPatterns = repository.FolderPatterns{
	STLPlain:        []string{"STL", "stl", "models", "Models"},
	STLPresupported: []string{"STL Presupported", "Presupported", "presupported", "supported"},
	LYSPlain:        []string{"Lys", "LYS", "lychee", "Lychee"},
	LYSPresupported: []string{"Lys Presupported", "lychee supported"},
	Uncut:           []string{"uncut model", "Uncut", "uncut", "base"},
	Images:          []string{"renders", "Renders", "preview", "Preview"},
	Videos:          []string{"video", "Video", "videos"},
}

type Config struct {
	BaseDirectory     string
	DefaultPatterns   repository.FolderPatterns
	ScanOnStartup     bool
	ThumbnailCacheDir string
	DatabasePath      string
}

func DataDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "stl-dashboard")
}

func CacheDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "stl-dashboard")
}

func Load(database *db.Database) (*Config, error) {
	ctx := context.Background()
	cfg := &Config{
		DefaultPatterns:   defaultPatterns,
		ThumbnailCacheDir: filepath.Join(CacheDir(), "thumbs"),
		DatabasePath:      filepath.Join(DataDir(), "data.db"),
	}

	if v, err := database.Config.Get(ctx, "base_directory"); err == nil && v != "" {
		cfg.BaseDirectory = v
	}
	if v, err := database.Config.Get(ctx, "scan_on_startup"); err == nil && v != "" {
		cfg.ScanOnStartup, _ = strconv.ParseBool(v)
	}
	if v, err := database.Config.Get(ctx, "default_patterns"); err == nil && v != "" {
		_ = json.Unmarshal([]byte(v), &cfg.DefaultPatterns)
	}

	return cfg, nil
}

func Save(cfg *Config, database *db.Database) error {
	ctx := context.Background()
	if err := database.Config.Set(ctx, "base_directory", cfg.BaseDirectory); err != nil {
		return err
	}
	if err := database.Config.Set(ctx, "scan_on_startup", strconv.FormatBool(cfg.ScanOnStartup)); err != nil {
		return err
	}
	b, err := json.Marshal(cfg.DefaultPatterns)
	if err != nil {
		return err
	}
	return database.Config.Set(ctx, "default_patterns", string(b))
}

package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/user/stl-dashboard/internal/db/repository"
)

type Database struct {
	DB       *sql.DB
	Artists  repository.ArtistRepository
	Projects repository.ProjectRepository
	Parts    repository.PartRepository
	Files    repository.FileEntryRepository
	Config   repository.ConfigRepository
}

func Open(dataDir string) (*Database, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	dbPath := filepath.Join(filepath.Clean(dataDir), "data.db")
	dsn := "file:" + dbPath + "?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)"

	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	for _, stmt := range schema {
		if _, err := sqlDB.Exec(stmt); err != nil {
			sqlDB.Close()
			return nil, fmt.Errorf("apply schema: %w", err)
		}
	}

	for _, stmt := range migrations {
		if _, err := sqlDB.Exec(stmt); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			sqlDB.Close()
			return nil, fmt.Errorf("apply migration: %w", err)
		}
	}

	return &Database{
		DB:       sqlDB,
		Artists:  repository.NewArtistRepository(sqlDB),
		Projects: repository.NewProjectRepository(sqlDB),
		Parts:    repository.NewPartRepository(sqlDB),
		Files:    repository.NewFileEntryRepository(sqlDB),
		Config:   repository.NewConfigRepository(sqlDB),
	}, nil
}

func (d *Database) Close() error {
	return d.DB.Close()
}

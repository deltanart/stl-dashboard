package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
)

type Artist struct {
	ID             int64
	Name           string
	BasePath       string
	FolderPatterns FolderPatterns
}

type ArtistRepository interface {
	Create(ctx context.Context, name, basePath string) (*Artist, error)
	GetByID(ctx context.Context, id int64) (*Artist, error)
	GetAll(ctx context.Context) ([]Artist, error)
	UpdateFolderPatterns(ctx context.Context, id int64, patterns FolderPatterns) error
	Delete(ctx context.Context, id int64) error
}

type artistRepo struct{ db *sql.DB }

func NewArtistRepository(db *sql.DB) ArtistRepository { return &artistRepo{db} }

func (r *artistRepo) Create(ctx context.Context, name, basePath string) (*Artist, error) {
	basePath = filepath.Clean(basePath)
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO artists (name, base_path) VALUES (?, ?) ON CONFLICT(name) DO UPDATE SET base_path=excluded.base_path`,
		name, basePath)
	if err != nil {
		return nil, fmt.Errorf("artist create: %w", err)
	}
	// Don't trust LastInsertId here: with modernc SQLite an upsert that takes the
	// DO UPDATE branch returns a bogus incrementing rowid, not the real one. Look
	// the row up by its unique name instead (mirrors projectRepo.Create).
	return r.getByName(ctx, name)
}

func (r *artistRepo) getByName(ctx context.Context, name string) (*Artist, error) {
	a := &Artist{}
	var patternsJSON string
	err := r.db.QueryRowContext(ctx, `SELECT id, name, base_path, folder_patterns FROM artists WHERE name=?`, name).
		Scan(&a.ID, &a.Name, &a.BasePath, &patternsJSON)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(patternsJSON), &a.FolderPatterns)
	return a, nil
}

func (r *artistRepo) GetByID(ctx context.Context, id int64) (*Artist, error) {
	a := &Artist{}
	var patternsJSON string
	err := r.db.QueryRowContext(ctx, `SELECT id, name, base_path, folder_patterns FROM artists WHERE id=?`, id).
		Scan(&a.ID, &a.Name, &a.BasePath, &patternsJSON)
	if err != nil {
		return nil, fmt.Errorf("artist get by id: %w", err)
	}
	_ = json.Unmarshal([]byte(patternsJSON), &a.FolderPatterns)
	return a, nil
}

func (r *artistRepo) GetAll(ctx context.Context) ([]Artist, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, base_path, folder_patterns FROM artists ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("artist get all: %w", err)
	}
	defer rows.Close()
	var artists []Artist
	for rows.Next() {
		var a Artist
		var patternsJSON string
		if err := rows.Scan(&a.ID, &a.Name, &a.BasePath, &patternsJSON); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(patternsJSON), &a.FolderPatterns)
		artists = append(artists, a)
	}
	return artists, rows.Err()
}

func (r *artistRepo) UpdateFolderPatterns(ctx context.Context, id int64, patterns FolderPatterns) error {
	b, err := json.Marshal(patterns)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `UPDATE artists SET folder_patterns=? WHERE id=?`, string(b), id)
	return err
}

func (r *artistRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM artists WHERE id=?`, id)
	return err
}

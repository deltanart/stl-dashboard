package repository

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
)

type Artist struct {
	ID       int64
	Name     string
	BasePath string
}

type ArtistRepository interface {
	Create(ctx context.Context, name, basePath string) (*Artist, error)
	GetByID(ctx context.Context, id int64) (*Artist, error)
	GetAll(ctx context.Context) ([]Artist, error)
	Delete(ctx context.Context, id int64) error
}

type artistRepo struct{ db *sql.DB }

func NewArtistRepository(db *sql.DB) ArtistRepository { return &artistRepo{db} }

func (r *artistRepo) Create(ctx context.Context, name, basePath string) (*Artist, error) {
	basePath = filepath.Clean(basePath)
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO artists (name, base_path) VALUES (?, ?) ON CONFLICT(name) DO UPDATE SET base_path=excluded.base_path`,
		name, basePath)
	if err != nil {
		return nil, fmt.Errorf("artist create: %w", err)
	}
	id, _ := res.LastInsertId()
	if id == 0 {
		return r.getByName(ctx, name)
	}
	return &Artist{ID: id, Name: name, BasePath: basePath}, nil
}

func (r *artistRepo) getByName(ctx context.Context, name string) (*Artist, error) {
	a := &Artist{}
	err := r.db.QueryRowContext(ctx, `SELECT id, name, base_path FROM artists WHERE name=?`, name).
		Scan(&a.ID, &a.Name, &a.BasePath)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *artistRepo) GetByID(ctx context.Context, id int64) (*Artist, error) {
	a := &Artist{}
	err := r.db.QueryRowContext(ctx, `SELECT id, name, base_path FROM artists WHERE id=?`, id).
		Scan(&a.ID, &a.Name, &a.BasePath)
	if err != nil {
		return nil, fmt.Errorf("artist get by id: %w", err)
	}
	return a, nil
}

func (r *artistRepo) GetAll(ctx context.Context) ([]Artist, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, base_path FROM artists ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("artist get all: %w", err)
	}
	defer rows.Close()
	var artists []Artist
	for rows.Next() {
		var a Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.BasePath); err != nil {
			return nil, err
		}
		artists = append(artists, a)
	}
	return artists, rows.Err()
}

func (r *artistRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM artists WHERE id=?`, id)
	return err
}

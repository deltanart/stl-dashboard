package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
)

type FolderPatterns struct {
	STLPlain        []string `json:"stl_plain"`
	STLPresupported []string `json:"stl_presupported"`
	LYSPlain        []string `json:"lys_plain"`
	LYSPresupported []string `json:"lys_presupported"`
	Uncut           []string `json:"uncut"`
	Images          []string `json:"images"`
	Videos          []string `json:"videos"`
}

// IsEmpty reports whether no folder patterns are configured at all. Used to
// decide whether to fall back to an artist's default patterns.
func (fp FolderPatterns) IsEmpty() bool {
	return len(fp.STLPlain) == 0 && len(fp.STLPresupported) == 0 &&
		len(fp.LYSPlain) == 0 && len(fp.LYSPresupported) == 0 &&
		len(fp.Uncut) == 0 && len(fp.Images) == 0 && len(fp.Videos) == 0
}

type Project struct {
	ID             int64
	ArtistID       int64
	Name           string
	BasePath       string
	ThumbnailPath  string
	FolderPatterns FolderPatterns
	CreatedAt      string
	UpdatedAt      string
	TotalParts     int
	PrintedParts   int
}

func (p Project) PrintProgress() float64 {
	if p.TotalParts == 0 {
		return 0
	}
	return float64(p.PrintedParts) / float64(p.TotalParts)
}

func (p Project) IsComplete() bool {
	return p.TotalParts > 0 && p.PrintedParts >= p.TotalParts
}

type ProjectRepository interface {
	Create(ctx context.Context, artistID int64, name, basePath string) (*Project, error)
	GetByID(ctx context.Context, id int64) (*Project, error)
	GetAllWithProgress(ctx context.Context) ([]Project, error)
	GetByArtist(ctx context.Context, artistID int64) ([]Project, error)
	GetByBasePath(ctx context.Context, basePath string) (*Project, error)
	UpdateThumbnail(ctx context.Context, id int64, thumbPath string) error
	UpdateFolderPatterns(ctx context.Context, id int64, patterns FolderPatterns) error
	Delete(ctx context.Context, id int64) error
}

type projectRepo struct{ db *sql.DB }

func NewProjectRepository(db *sql.DB) ProjectRepository { return &projectRepo{db} }

func (r *projectRepo) Create(ctx context.Context, artistID int64, name, basePath string) (*Project, error) {
	basePath = filepath.Clean(basePath)
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO projects (artist_id, name, base_path) VALUES (?, ?, ?)
		 ON CONFLICT(base_path) DO UPDATE SET name=excluded.name, updated_at=datetime('now')`,
		artistID, name, basePath)
	if err != nil {
		return nil, fmt.Errorf("project create: %w", err)
	}
	return r.GetByBasePath(ctx, basePath)
}

func (r *projectRepo) GetByID(ctx context.Context, id int64) (*Project, error) {
	p := &Project{}
	var patternsJSON string
	var thumb sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT id, artist_id, name, base_path, thumbnail_path, folder_patterns, created_at, updated_at
		 FROM projects WHERE id=?`, id).
		Scan(&p.ID, &p.ArtistID, &p.Name, &p.BasePath, &thumb, &patternsJSON, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("project get by id: %w", err)
	}
	p.ThumbnailPath = thumb.String
	_ = json.Unmarshal([]byte(patternsJSON), &p.FolderPatterns)
	return p, nil
}

func (r *projectRepo) GetByBasePath(ctx context.Context, basePath string) (*Project, error) {
	basePath = filepath.Clean(basePath)
	p := &Project{}
	var patternsJSON string
	var thumb sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT id, artist_id, name, base_path, thumbnail_path, folder_patterns, created_at, updated_at
		 FROM projects WHERE base_path=?`, basePath).
		Scan(&p.ID, &p.ArtistID, &p.Name, &p.BasePath, &thumb, &patternsJSON, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("project get by path: %w", err)
	}
	p.ThumbnailPath = thumb.String
	_ = json.Unmarshal([]byte(patternsJSON), &p.FolderPatterns)
	return p, nil
}

func (r *projectRepo) GetAllWithProgress(ctx context.Context) ([]Project, error) {
	return r.queryWithProgress(ctx,
		`SELECT p.id, p.artist_id, p.name, p.base_path, p.thumbnail_path, p.folder_patterns,
		        p.created_at, p.updated_at,
		        COUNT(pt.id) AS total_parts,
		        COALESCE(SUM(pt.is_printed), 0) AS printed_parts
		 FROM projects p
		 LEFT JOIN parts pt ON pt.project_id = p.id
		 GROUP BY p.id
		 ORDER BY p.name`)
}

func (r *projectRepo) GetByArtist(ctx context.Context, artistID int64) ([]Project, error) {
	return r.queryWithProgress(ctx,
		`SELECT p.id, p.artist_id, p.name, p.base_path, p.thumbnail_path, p.folder_patterns,
		        p.created_at, p.updated_at,
		        COUNT(pt.id) AS total_parts,
		        COALESCE(SUM(pt.is_printed), 0) AS printed_parts
		 FROM projects p
		 LEFT JOIN parts pt ON pt.project_id = p.id
		 WHERE p.artist_id = ?
		 GROUP BY p.id
		 ORDER BY p.name`, artistID)
}

func (r *projectRepo) queryWithProgress(ctx context.Context, query string, args ...any) ([]Project, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var projects []Project
	for rows.Next() {
		var p Project
		var patternsJSON string
		var thumb sql.NullString
		if err := rows.Scan(&p.ID, &p.ArtistID, &p.Name, &p.BasePath, &thumb,
			&patternsJSON, &p.CreatedAt, &p.UpdatedAt, &p.TotalParts, &p.PrintedParts); err != nil {
			return nil, err
		}
		p.ThumbnailPath = thumb.String
		_ = json.Unmarshal([]byte(patternsJSON), &p.FolderPatterns)
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func (r *projectRepo) UpdateThumbnail(ctx context.Context, id int64, thumbPath string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE projects SET thumbnail_path=?, updated_at=datetime('now') WHERE id=?`, thumbPath, id)
	return err
}

func (r *projectRepo) UpdateFolderPatterns(ctx context.Context, id int64, patterns FolderPatterns) error {
	b, err := json.Marshal(patterns)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx,
		`UPDATE projects SET folder_patterns=?, updated_at=datetime('now') WHERE id=?`, string(b), id)
	return err
}

func (r *projectRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM projects WHERE id=?`, id)
	return err
}

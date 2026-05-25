package repository

import (
	"context"
	"database/sql"
	"fmt"
)

type Part struct {
	ID        int64
	ProjectID int64
	Name      string
	IsPrinted bool
	SortOrder int
	Files     []FileEntry
}

type PartRepository interface {
	Create(ctx context.Context, projectID int64, name string, sortOrder int) (*Part, error)
	GetByProject(ctx context.Context, projectID int64) ([]Part, error)
	GetByProjectWithFiles(ctx context.Context, projectID int64) ([]Part, error)
	SetPrinted(ctx context.Context, id int64, printed bool) error
	Delete(ctx context.Context, id int64) error
	UpsertByName(ctx context.Context, projectID int64, name string) (*Part, error)
}

type partRepo struct{ db *sql.DB }

func NewPartRepository(db *sql.DB) PartRepository { return &partRepo{db} }

func (r *partRepo) Create(ctx context.Context, projectID int64, name string, sortOrder int) (*Part, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO parts (project_id, name, sort_order) VALUES (?, ?, ?)`,
		projectID, name, sortOrder)
	if err != nil {
		return nil, fmt.Errorf("part create: %w", err)
	}
	id, _ := res.LastInsertId()
	return &Part{ID: id, ProjectID: projectID, Name: name, SortOrder: sortOrder}, nil
}

func (r *partRepo) GetByProject(ctx context.Context, projectID int64) ([]Part, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, project_id, name, is_printed, sort_order FROM parts WHERE project_id=? ORDER BY sort_order, name`,
		projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanParts(rows)
}

func (r *partRepo) GetByProjectWithFiles(ctx context.Context, projectID int64) ([]Part, error) {
	parts, err := r.GetByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	for i := range parts {
		rows, err := r.db.QueryContext(ctx,
			`SELECT id, part_id, file_type, variant, absolute_path, file_size, last_seen
			 FROM file_entries WHERE part_id=?`, parts[i].ID)
		if err != nil {
			return nil, err
		}
		parts[i].Files, err = scanFileEntries(rows)
		rows.Close()
		if err != nil {
			return nil, err
		}
	}
	return parts, nil
}

func (r *partRepo) SetPrinted(ctx context.Context, id int64, printed bool) error {
	v := 0
	if printed {
		v = 1
	}
	_, err := r.db.ExecContext(ctx, `UPDATE parts SET is_printed=? WHERE id=?`, v, id)
	return err
}

func (r *partRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM parts WHERE id=?`, id)
	return err
}

func (r *partRepo) UpsertByName(ctx context.Context, projectID int64, name string) (*Part, error) {
	p := &Part{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, project_id, name, is_printed, sort_order FROM parts WHERE project_id=? AND name=? LIMIT 1`,
		projectID, name).Scan(&p.ID, &p.ProjectID, &p.Name, &p.IsPrinted, &p.SortOrder)
	if err == nil {
		return p, nil
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO parts (project_id, name) VALUES (?, ?)`, projectID, name)
	if err != nil {
		return nil, fmt.Errorf("part upsert: %w", err)
	}
	id, _ := res.LastInsertId()
	return &Part{ID: id, ProjectID: projectID, Name: name}, nil
}

func scanParts(rows *sql.Rows) ([]Part, error) {
	var parts []Part
	for rows.Next() {
		var p Part
		var printed int
		if err := rows.Scan(&p.ID, &p.ProjectID, &p.Name, &printed, &p.SortOrder); err != nil {
			return nil, err
		}
		p.IsPrinted = printed == 1
		parts = append(parts, p)
	}
	return parts, rows.Err()
}

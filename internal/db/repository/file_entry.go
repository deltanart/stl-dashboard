package repository

import (
	"context"
	"database/sql"
	"path/filepath"
	"time"
)

type FileEntry struct {
	ID           int64
	PartID       int64
	FileType     string
	Variant      string
	AbsolutePath string
	FileSize     int64
	LastSeen     string
}

type FileEntryRepository interface {
	Create(ctx context.Context, partID int64, fileType, variant, absPath string, size int64) (*FileEntry, error)
	GetByPart(ctx context.Context, partID int64) ([]FileEntry, error)
	UpsertByPath(ctx context.Context, partID int64, fileType, variant, absPath string, size int64) (*FileEntry, error)
	DeleteByPath(ctx context.Context, absPath string) error
	DeleteMissing(ctx context.Context, lastSeen time.Time) (int64, error)
}

type fileEntryRepo struct{ db *sql.DB }

func NewFileEntryRepository(db *sql.DB) FileEntryRepository { return &fileEntryRepo{db} }

func (r *fileEntryRepo) Create(ctx context.Context, partID int64, fileType, variant, absPath string, size int64) (*FileEntry, error) {
	absPath = filepath.Clean(absPath)
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO file_entries (part_id, file_type, variant, absolute_path, file_size) VALUES (?, ?, ?, ?, ?)`,
		partID, fileType, variant, absPath, size)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &FileEntry{ID: id, PartID: partID, FileType: fileType, Variant: variant, AbsolutePath: absPath, FileSize: size}, nil
}

func (r *fileEntryRepo) GetByPart(ctx context.Context, partID int64) ([]FileEntry, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, part_id, file_type, variant, absolute_path, file_size, last_seen
		 FROM file_entries WHERE part_id=?`, partID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanFileEntries(rows)
}

func (r *fileEntryRepo) UpsertByPath(ctx context.Context, partID int64, fileType, variant, absPath string, size int64) (*FileEntry, error) {
	absPath = filepath.Clean(absPath)
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO file_entries (part_id, file_type, variant, absolute_path, file_size, last_seen)
		 VALUES (?, ?, ?, ?, ?, datetime('now'))
		 ON CONFLICT(absolute_path) DO UPDATE SET
		   part_id=excluded.part_id,
		   file_type=excluded.file_type,
		   variant=excluded.variant,
		   file_size=excluded.file_size,
		   last_seen=datetime('now')`,
		partID, fileType, variant, absPath, size)
	if err != nil {
		return nil, err
	}
	fe := &FileEntry{}
	err = r.db.QueryRowContext(ctx,
		`SELECT id, part_id, file_type, variant, absolute_path, file_size, last_seen
		 FROM file_entries WHERE absolute_path=?`, absPath).
		Scan(&fe.ID, &fe.PartID, &fe.FileType, &fe.Variant, &fe.AbsolutePath, &fe.FileSize, &fe.LastSeen)
	return fe, err
}

func (r *fileEntryRepo) DeleteByPath(ctx context.Context, absPath string) error {
	absPath = filepath.Clean(absPath)
	_, err := r.db.ExecContext(ctx, `DELETE FROM file_entries WHERE absolute_path=?`, absPath)
	return err
}

func (r *fileEntryRepo) DeleteMissing(ctx context.Context, lastSeen time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM file_entries WHERE last_seen < ?`, lastSeen.UTC().Format("2006-01-02 15:04:05"))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func scanFileEntries(rows *sql.Rows) ([]FileEntry, error) {
	var entries []FileEntry
	for rows.Next() {
		var fe FileEntry
		if err := rows.Scan(&fe.ID, &fe.PartID, &fe.FileType, &fe.Variant,
			&fe.AbsolutePath, &fe.FileSize, &fe.LastSeen); err != nil {
			return nil, err
		}
		entries = append(entries, fe)
	}
	return entries, rows.Err()
}

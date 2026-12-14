package file

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Save(ctx context.Context, fileURL, fileName string, fileSize int64, mimeType string) (*File, error) {
	var f File
	err := r.db.QueryRow(ctx,
		`INSERT INTO files (file_url, file_name, file_size, mime_type)
		 VALUES ($1, $2, $3, $4)
		 RETURNING file_id, file_url, file_name, file_size, mime_type, created_at`,
		fileURL, fileName, fileSize, mimeType).
		Scan(&f.FileID, &f.FileURL, &f.FileName, &f.FileSize, &f.MimeType, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *Repository) GetByID(ctx context.Context, fileID int) (*File, error) {
	var f File
	err := r.db.QueryRow(ctx,
		`SELECT file_id, file_url, file_name, file_size, mime_type, created_at
		 FROM files WHERE file_id = $1`,
		fileID).
		Scan(&f.FileID, &f.FileURL, &f.FileName, &f.FileSize, &f.MimeType, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}
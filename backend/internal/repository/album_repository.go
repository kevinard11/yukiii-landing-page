package repository

import (
	"context"
	"fmt"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AlbumRepository struct {
	db *pgxpool.Pool
}

func NewAlbumRepository(db *pgxpool.Pool) *AlbumRepository {
	return &AlbumRepository{db: db}
}

func (r *AlbumRepository) CreateAlbum(ctx context.Context, userID int64, title, description string) (models.Album, error) {
	var album models.Album
	err := r.db.QueryRow(ctx, `
		INSERT INTO public.albums (user_id, title, description)
		VALUES ($1, $2, $3)
		RETURNING album_id, user_id, title, description, created_at, updated_at
	`, userID, title, description).Scan(
		&album.AlbumID,
		&album.UserID,
		&album.Title,
		&album.Description,
		&album.CreatedAt,
		&album.UpdatedAt,
	)
	if err != nil {
		return models.Album{}, fmt.Errorf("insert album: %w", err)
	}
	return album, nil
}

func (r *AlbumRepository) GetAlbumsByUserID(ctx context.Context, userID int64) ([]models.Album, error) {
	rows, err := r.db.Query(ctx, `
		SELECT album_id, user_id, title, description, created_at, updated_at
		FROM public.albums
		WHERE user_id = $1
		ORDER BY created_at DESC, album_id DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("query albums for user: %w", err)
	}
	defer rows.Close()

	albums := make([]models.Album, 0)
	for rows.Next() {
		var album models.Album
		if err := rows.Scan(
			&album.AlbumID,
			&album.UserID,
			&album.Title,
			&album.Description,
			&album.CreatedAt,
			&album.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan album: %w", err)
		}
		albums = append(albums, album)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate albums: %w", err)
	}
	return albums, nil
}

func (r *AlbumRepository) DeleteAlbum(ctx context.Context, userID, albumID int64) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM public.albums
		WHERE album_id = $1 AND user_id = $2
	`, albumID, userID)
	if err != nil {
		return fmt.Errorf("rollback album record: %w", err)
	}
	return nil
}

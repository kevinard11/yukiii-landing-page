package repository

import (
	"context"
	"errors"
	"fmt"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AlbumRepository membaca dan mengubah data album di PostgreSQL.
type AlbumRepository struct {
	db *pgxpool.Pool
}

// NewAlbumRepository membuat album repository dan menyiapkan dependency yang dibutuhkan.
func NewAlbumRepository(db *pgxpool.Pool) *AlbumRepository {
	return &AlbumRepository{db: db}
}

// CreateAlbum Memvalidasi data, membuat album, dan menyiapkan prefix penyimpanannya.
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

// GetAlbumsByUserID mengambil album milik user di PostgreSQL.
func (r *AlbumRepository) GetAlbumsByUserID(ctx context.Context, userID int64) ([]models.Album, error) {
	owner, scopeArgs := ownerPredicate(ctx, "user_id", 1, 2)
	rows, err := r.db.Query(ctx, `
		SELECT album_id, user_id, title, description, created_at, updated_at
		FROM public.albums
		WHERE `+owner+` AND is_deleted=FALSE
		ORDER BY created_at DESC, album_id DESC
	`, append([]any{userID}, scopeArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("query albums for user: %w", err)
	}
	// Tutup hasil query agar cursor dan koneksi database dapat digunakan kembali.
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

// GetAlbumByIDAndUserID Mengambil album berdasarkan ID dan memastikan album dimiliki user peminta.
func (r *AlbumRepository) GetAlbumByIDAndUserID(ctx context.Context, userID, albumID int64) (models.Album, error) {
	var album models.Album
	err := r.db.QueryRow(ctx, `
		SELECT album_id, user_id, title, description, created_at, updated_at
		FROM public.albums
		WHERE album_id = $1 AND user_id = $2 AND is_deleted=FALSE
	`, albumID, userID).Scan(
		&album.AlbumID, &album.UserID, &album.Title, &album.Description,
		&album.CreatedAt, &album.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Album{}, fmt.Errorf("%w: id %d", models.ErrAlbumNotFound, albumID)
	}
	if err != nil {
		return models.Album{}, fmt.Errorf("query album by owner: %w", err)
	}
	return album, nil
}

// GetPhotosByAlbumID Mengambil metadata semua foto yang terdaftar pada album.
func (r *AlbumRepository) GetPhotosByAlbumID(ctx context.Context, albumID int64) ([]models.Photo, error) {
	rows, err := r.db.Query(ctx, `
		SELECT p.photo_id, p.album_id, p.object_key, p.original_filename, p.content_type, p.size_bytes, p.notes, p.created_at, p.updated_at
		FROM public.photos p
		JOIN public.albums a ON a.album_id = p.album_id
		WHERE p.album_id = $1 AND p.is_deleted=FALSE AND a.is_deleted=FALSE
		ORDER BY created_at DESC, photo_id DESC
	`, albumID)
	if err != nil {
		return nil, fmt.Errorf("query photos for album: %w", err)
	}
	// Tutup hasil query agar cursor dan koneksi database dapat digunakan kembali.
	defer rows.Close()

	photos := make([]models.Photo, 0)
	for rows.Next() {
		var photo models.Photo
		if err := rows.Scan(&photo.PhotoID, &photo.AlbumID, &photo.ObjectKey, &photo.OriginalFilename, &photo.ContentType, &photo.SizeBytes, &photo.Notes, &photo.CreatedAt, &photo.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan photo: %w", err)
		}
		photos = append(photos, photo)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate photos: %w", err)
	}
	return photos, nil
}

// UpdateAlbum memperbarui album di PostgreSQL.
func (r *AlbumRepository) UpdateAlbum(ctx context.Context, userID, albumID int64, title, description *string) (models.Album, error) {
	var album models.Album
	err := r.db.QueryRow(ctx, `
		UPDATE public.albums
		SET title = COALESCE($3, title), description = COALESCE($4, description)
		WHERE album_id = $1 AND user_id = $2 AND is_deleted=FALSE
		RETURNING album_id, user_id, title, description, created_at, updated_at
	`, albumID, userID, title, description).Scan(
		&album.AlbumID, &album.UserID, &album.Title, &album.Description,
		&album.CreatedAt, &album.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Album{}, fmt.Errorf("%w: id %d", models.ErrAlbumNotFound, albumID)
	}
	if err != nil {
		return models.Album{}, fmt.Errorf("update album: %w", err)
	}
	return album, nil
}

// DeleteAlbum menandai album dan metadata fotonya sebagai terhapus di PostgreSQL.
func (r *AlbumRepository) DeleteAlbum(ctx context.Context, userID, albumID int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin soft delete album: %w", err)
	}
	defer tx.Rollback(ctx)
	result, err := tx.Exec(ctx, `UPDATE public.albums SET is_deleted=TRUE WHERE album_id=$1 AND user_id=$2 AND is_deleted=FALSE`, albumID, userID)
	if err != nil {
		return fmt.Errorf("delete album record: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("%w: id %d", models.ErrAlbumNotFound, albumID)
	}
	if _, err := tx.Exec(ctx, `UPDATE public.photos SET is_deleted=TRUE WHERE album_id=$1 AND is_deleted=FALSE`, albumID); err != nil {
		return fmt.Errorf("soft delete album photos: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit soft delete album: %w", err)
	}
	return nil
}

// CreatePhoto membuat foto di PostgreSQL.
func (r *AlbumRepository) CreatePhoto(ctx context.Context, photo models.Photo) (models.Photo, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO public.photos (album_id, object_key, original_filename, content_type, size_bytes, notes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING photo_id, album_id, object_key, original_filename, content_type, size_bytes, notes, created_at, updated_at
	`, photo.AlbumID, photo.ObjectKey, photo.OriginalFilename, photo.ContentType, photo.SizeBytes, photo.Notes).Scan(
		&photo.PhotoID, &photo.AlbumID, &photo.ObjectKey, &photo.OriginalFilename,
		&photo.ContentType, &photo.SizeBytes, &photo.Notes, &photo.CreatedAt, &photo.UpdatedAt,
	)
	if err != nil {
		return models.Photo{}, fmt.Errorf("insert photo metadata: %w", err)
	}
	return photo, nil
}

// GetPhotoByID mengambil foto berdasarkan ID di PostgreSQL.
func (r *AlbumRepository) GetPhotoByID(ctx context.Context, userID, albumID, photoID int64) (models.Photo, error) {
	var photo models.Photo
	err := r.db.QueryRow(ctx, `
		SELECT p.photo_id, p.album_id, p.object_key, p.original_filename, p.content_type, p.size_bytes, p.notes, p.created_at, p.updated_at
		FROM public.photos p
		JOIN public.albums a ON a.album_id = p.album_id
		WHERE p.photo_id = $1 AND p.album_id = $2 AND a.user_id = $3 AND p.is_deleted=FALSE AND a.is_deleted=FALSE
	`, photoID, albumID, userID).Scan(
		&photo.PhotoID, &photo.AlbumID, &photo.ObjectKey, &photo.OriginalFilename,
		&photo.ContentType, &photo.SizeBytes, &photo.Notes, &photo.CreatedAt, &photo.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Photo{}, fmt.Errorf("%w: id %d", models.ErrPhotoNotFound, photoID)
	}
	if err != nil {
		return models.Photo{}, fmt.Errorf("query photo by owner: %w", err)
	}
	return photo, nil
}

// DeletePhoto Menandai metadata foto sebagai terhapus; business layer membersihkan object storage.
func (r *AlbumRepository) DeletePhoto(ctx context.Context, userID, albumID, photoID int64) error {
	result, err := r.db.Exec(ctx, `
		UPDATE public.photos p SET is_deleted=TRUE
		USING public.albums a
		WHERE p.album_id = a.album_id
		  AND p.photo_id = $1 AND p.album_id = $2 AND a.user_id = $3
		  AND p.is_deleted=FALSE AND a.is_deleted=FALSE
	`, photoID, albumID, userID)
	if err != nil {
		return fmt.Errorf("delete photo metadata: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("%w: id %d", models.ErrPhotoNotFound, photoID)
	}
	return nil
}

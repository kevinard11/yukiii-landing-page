package business

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/starter/backend/internal/models"
	"example.com/starter/backend/internal/storage"
)

var ErrInvalidAlbumInput = errors.New("data album tidak valid")
var ErrAlbumStorageUnavailable = errors.New("storage album tidak tersedia")
var ErrAlbumNotFound = models.ErrAlbumNotFound
var ErrPhotoNotFound = models.ErrPhotoNotFound
var ErrInvalidPhotoInput = errors.New("data foto tidak valid")

const (
	maxAlbumTitleLength       = 160
	maxAlbumDescriptionLength = 5000
)

// AlbumInput menampung data input untuk operasi album input.
type AlbumInput struct {
	Title       string
	Description string
}

// AlbumUpdateInput menampung data input untuk operasi album update input.
type AlbumUpdateInput struct {
	Title       *string
	Description *string
}

// albumRepository menetapkan operasi penyimpanan data yang dibutuhkan lapisan pemanggil.
type albumRepository interface {
	CreateAlbum(ctx context.Context, userID int64, title, description string) (models.Album, error)
	GetAlbumsByUserID(ctx context.Context, userID int64) ([]models.Album, error)
	GetAlbumByIDAndUserID(ctx context.Context, userID, albumID int64) (models.Album, error)
	GetPhotosByAlbumID(ctx context.Context, albumID int64) ([]models.Photo, error)
	UpdateAlbum(ctx context.Context, userID, albumID int64, title, description *string) (models.Album, error)
	DeleteAlbum(ctx context.Context, userID, albumID int64) error
	CreatePhoto(ctx context.Context, photo models.Photo) (models.Photo, error)
	GetPhotoByID(ctx context.Context, userID, albumID, photoID int64) (models.Photo, error)
	DeletePhoto(ctx context.Context, userID, albumID, photoID int64) error
}

// AlbumService menjalankan use case dan aturan bisnis fitur album.
type AlbumService struct {
	albums  albumRepository
	storage albumObjectStore
}

// albumObjectStore menyimpan state yang dibutuhkan fitur album object store.
type albumObjectStore interface {
	CreatePrefix(ctx context.Context, prefix string) error
	Remove(ctx context.Context, objectKey string) error
	RemovePrefix(ctx context.Context, prefix string) error
	Put(ctx context.Context, objectKey, contentType string, size int64, body io.Reader) (storage.ObjectInfo, error)
	PresignGet(ctx context.Context, objectKey string, expiry time.Duration) (*url.URL, error)
}

// NewAlbumService membuat album service dan menyiapkan dependency yang dibutuhkan.
func NewAlbumService(albums albumRepository, storage albumObjectStore) *AlbumService {
	return &AlbumService{albums: albums, storage: storage}
}

// CreateAlbum Memvalidasi data, membuat album, dan menyiapkan prefix penyimpanannya.
func (s *AlbumService) CreateAlbum(ctx context.Context, userID int64, input AlbumInput) (models.Album, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if userID <= 0 || input.Title == "" || utf8.RuneCountInString(input.Title) > maxAlbumTitleLength || utf8.RuneCountInString(input.Description) > maxAlbumDescriptionLength {
		return models.Album{}, ErrInvalidAlbumInput
	}
	if s.storage == nil {
		return models.Album{}, ErrAlbumStorageUnavailable
	}

	album, err := s.albums.CreateAlbum(ctx, userID, input.Title, input.Description)
	if err != nil {
		return models.Album{}, err
	}

	album.ObjectPrefix = albumObjectPrefix(album.AlbumID)
	if err := s.storage.CreatePrefix(ctx, album.ObjectPrefix); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
		defer cancel()

		markerCleanupErr := s.storage.Remove(cleanupCtx, album.ObjectPrefix)
		recordCleanupErr := s.albums.DeleteAlbum(cleanupCtx, userID, album.AlbumID)
		if markerCleanupErr != nil || recordCleanupErr != nil {
			return models.Album{}, fmt.Errorf("%w: gagal membuat prefix MinIO (%v); cleanup marker (%v); cleanup record (%v)", ErrAlbumStorageUnavailable, err, markerCleanupErr, recordCleanupErr)
		}
		return models.Album{}, fmt.Errorf("%w: gagal membuat prefix MinIO: %v", ErrAlbumStorageUnavailable, err)
	}
	return album, nil
}

// GetAlbumsByUserID mengambil album milik user sesuai aturan bisnis aplikasi.
func (s *AlbumService) GetAlbumsByUserID(ctx context.Context, userID int64) ([]models.Album, error) {
	if userID <= 0 {
		return nil, ErrInvalidAlbumInput
	}
	albums, err := s.albums.GetAlbumsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("ambil album milik user %d: %w", userID, err)
	}
	if albums == nil {
		return []models.Album{}, nil
	}
	for i := range albums {
		albums[i].ObjectPrefix = albumObjectPrefix(albums[i].AlbumID)
	}
	return albums, nil
}

// GetAlbumDetail Mengambil detail album beserta metadata foto yang terdaftar.
func (s *AlbumService) GetAlbumDetail(ctx context.Context, userID, albumID int64) (models.AlbumDetail, error) {
	if userID <= 0 || albumID <= 0 {
		return models.AlbumDetail{}, ErrInvalidAlbumInput
	}
	album, err := s.albums.GetAlbumByIDAndUserID(ctx, userID, albumID)
	if err != nil {
		return models.AlbumDetail{}, fmt.Errorf("ambil album %d milik user %d: %w", albumID, userID, err)
	}
	photos, err := s.albums.GetPhotosByAlbumID(ctx, albumID)
	if err != nil {
		return models.AlbumDetail{}, fmt.Errorf("ambil foto album %d: %w", albumID, err)
	}
	if photos == nil {
		photos = []models.Photo{}
	}
	album.ObjectPrefix = albumObjectPrefix(albumID)
	return models.AlbumDetail{Album: album, Photos: photos}, nil
}

// UpdateAlbum memperbarui album sesuai aturan bisnis aplikasi.
func (s *AlbumService) UpdateAlbum(ctx context.Context, userID, albumID int64, input AlbumUpdateInput) (models.Album, error) {
	if userID <= 0 || albumID <= 0 || (input.Title == nil && input.Description == nil) {
		return models.Album{}, ErrInvalidAlbumInput
	}
	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if title == "" || utf8.RuneCountInString(title) > maxAlbumTitleLength {
			return models.Album{}, ErrInvalidAlbumInput
		}
		input.Title = &title
	}
	if input.Description != nil {
		description := strings.TrimSpace(*input.Description)
		if utf8.RuneCountInString(description) > maxAlbumDescriptionLength {
			return models.Album{}, ErrInvalidAlbumInput
		}
		input.Description = &description
	}
	album, err := s.albums.UpdateAlbum(ctx, userID, albumID, input.Title, input.Description)
	if err != nil {
		return models.Album{}, fmt.Errorf("perbarui album %d milik user %d: %w", albumID, userID, err)
	}
	album.ObjectPrefix = albumObjectPrefix(album.AlbumID)
	return album, nil
}

// DeleteAlbum menghapus album sesuai aturan bisnis aplikasi.
func (s *AlbumService) DeleteAlbum(ctx context.Context, userID, albumID int64) error {
	if userID <= 0 || albumID <= 0 {
		return ErrInvalidAlbumInput
	}
	if s.storage == nil {
		return ErrAlbumStorageUnavailable
	}
	if _, err := s.albums.GetAlbumByIDAndUserID(ctx, userID, albumID); err != nil {
		return fmt.Errorf("pastikan album %d dimiliki user %d: %w", albumID, userID, err)
	}
	if err := s.storage.RemovePrefix(ctx, albumObjectPrefix(albumID)); err != nil {
		return fmt.Errorf("%w: hapus object album %d: %v", ErrAlbumStorageUnavailable, albumID, err)
	}
	if err := s.albums.DeleteAlbum(ctx, userID, albumID); err != nil {
		return fmt.Errorf("hapus data album %d: %w", albumID, err)
	}
	return nil
}

// UploadPhoto Memvalidasi foto, mengunggah object, lalu menyimpan metadata foto.
func (s *AlbumService) UploadPhoto(ctx context.Context, userID, albumID int64, filename, notes string, data []byte) (models.Photo, error) {
	filename = cleanOriginalFilename(filename)
	notes = strings.TrimSpace(notes)
	if userID <= 0 || albumID <= 0 || len(data) == 0 || int64(len(data)) > maxPhotoSizeBytes {
		return models.Photo{}, ErrInvalidPhotoInput
	}
	extension, contentType, err := validatePhotoFile(filename, data)
	if err != nil || utf8.RuneCountInString(notes) > maxPhotoNotesLength {
		return models.Photo{}, ErrInvalidPhotoInput
	}
	if s.storage == nil {
		return models.Photo{}, ErrAlbumStorageUnavailable
	}
	if _, err := s.albums.GetAlbumByIDAndUserID(ctx, userID, albumID); err != nil {
		return models.Photo{}, fmt.Errorf("pastikan album tujuan dimiliki user %d: %w", userID, err)
	}

	randomName := make([]byte, 16)
	if _, err := rand.Read(randomName); err != nil {
		return models.Photo{}, fmt.Errorf("buat nama object foto: %w", err)
	}
	objectKey := albumObjectPrefix(albumID) + hex.EncodeToString(randomName) + extension
	info, err := s.storage.Put(ctx, objectKey, contentType, int64(len(data)), bytes.NewReader(data))
	if err != nil {
		return models.Photo{}, fmt.Errorf("%w: upload foto ke object storage: %v", ErrAlbumStorageUnavailable, err)
	}

	photo := models.Photo{
		AlbumID:          albumID,
		ObjectKey:        info.ObjectKey,
		OriginalFilename: filename,
		ContentType:      contentType,
		SizeBytes:        info.Size,
		Notes:            notes,
	}
	created, err := s.albums.CreatePhoto(ctx, photo)
	if err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
		defer cancel()
		cleanupErr := s.storage.Remove(cleanupCtx, info.ObjectKey)
		if cleanupErr != nil {
			return models.Photo{}, fmt.Errorf("simpan metadata foto: %w; cleanup object: %v", err, cleanupErr)
		}
		return models.Photo{}, fmt.Errorf("simpan metadata foto: %w", err)
	}
	return created, nil
}

// GetPhoto Mengambil metadata foto dan URL akses sementara dari MinIO.
func (s *AlbumService) GetPhoto(ctx context.Context, userID, albumID, photoID int64) (models.PhotoAccess, error) {
	if userID <= 0 || albumID <= 0 || photoID <= 0 {
		return models.PhotoAccess{}, ErrInvalidPhotoInput
	}
	if s.storage == nil {
		return models.PhotoAccess{}, ErrAlbumStorageUnavailable
	}
	photo, err := s.albums.GetPhotoByID(ctx, userID, albumID, photoID)
	if err != nil {
		return models.PhotoAccess{}, fmt.Errorf("ambil metadata foto %d: %w", photoID, err)
	}
	const urlLifetime = 15 * time.Minute
	accessURL, err := s.storage.PresignGet(ctx, photo.ObjectKey, urlLifetime)
	if err != nil {
		return models.PhotoAccess{}, fmt.Errorf("%w: buat URL akses foto: %v", ErrAlbumStorageUnavailable, err)
	}
	return models.PhotoAccess{Photo: photo, AccessURL: accessURL.String(), URLExpiresAt: time.Now().Add(urlLifetime)}, nil
}

// DeletePhoto Menghapus metadata foto dan object terkait dari storage.
func (s *AlbumService) DeletePhoto(ctx context.Context, userID, albumID, photoID int64) error {
	if userID <= 0 || albumID <= 0 || photoID <= 0 {
		return ErrInvalidPhotoInput
	}
	if s.storage == nil {
		return ErrAlbumStorageUnavailable
	}
	photo, err := s.albums.GetPhotoByID(ctx, userID, albumID, photoID)
	if err != nil {
		return fmt.Errorf("pastikan foto dimiliki album milik user: %w", err)
	}
	if err := s.storage.Remove(ctx, photo.ObjectKey); err != nil {
		return fmt.Errorf("%w: hapus object foto: %v", ErrAlbumStorageUnavailable, err)
	}
	if err := s.albums.DeletePhoto(ctx, userID, albumID, photoID); err != nil {
		return fmt.Errorf("hapus metadata foto: %w", err)
	}
	return nil
}

const maxPhotoNotesLength = 2000

// cleanOriginalFilename Membersihkan nama file sebelum disimpan sebagai metadata.
func cleanOriginalFilename(filename string) string {
	filename = strings.ReplaceAll(filename, "\\", "/")
	filename = path.Base(filename)
	filename = strings.TrimSpace(filename)
	filename = strings.ReplaceAll(filename, "\x00", "")
	if filename == "" || filename == "." {
		return "photo"
	}
	return filename
}

// albumObjectPrefix Membentuk prefix object MinIO untuk foto milik sebuah album.
func albumObjectPrefix(albumID int64) string {
	return fmt.Sprintf("%d/", albumID)
}

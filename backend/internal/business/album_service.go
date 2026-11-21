package business

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/starter/backend/internal/models"
)

var ErrInvalidAlbumInput = errors.New("data album tidak valid")
var ErrAlbumStorageUnavailable = errors.New("storage album tidak tersedia")

const (
	maxAlbumTitleLength       = 160
	maxAlbumDescriptionLength = 5000
)

type AlbumInput struct {
	Title       string
	Description string
}

type albumRepository interface {
	CreateAlbum(ctx context.Context, userID int64, title, description string) (models.Album, error)
	GetAlbumsByUserID(ctx context.Context, userID int64) ([]models.Album, error)
	DeleteAlbum(ctx context.Context, userID, albumID int64) error
}

type AlbumService struct {
	albums  albumRepository
	storage albumObjectStore
}

type albumObjectStore interface {
	CreatePrefix(ctx context.Context, prefix string) error
	Remove(ctx context.Context, objectKey string) error
}

func NewAlbumService(albums albumRepository, storage albumObjectStore) *AlbumService {
	return &AlbumService{albums: albums, storage: storage}
}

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

func albumObjectPrefix(albumID int64) string {
	return fmt.Sprintf("%d/", albumID)
}

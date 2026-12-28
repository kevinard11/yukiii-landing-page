package business

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/starter/backend/internal/config"
	"example.com/starter/backend/internal/models"
	"example.com/starter/backend/internal/storage"
)

type pageImageRepository interface {
	GetPageByIDAndUserID(context.Context, int64, int64) (models.Page, error)
	CreatePageImage(context.Context, models.PageImage) (models.PageImage, error)
	GetPageImage(context.Context, int64, int64, int64) (models.PageImage, error)
	DeletePageImage(context.Context, int64, int64, int64) error
}

type imageStore interface {
	Put(context.Context, string, string, int64, io.Reader) (storage.ObjectInfo, error)
	Remove(context.Context, string) error
	PresignGet(context.Context, string, time.Duration) (*url.URL, error)
}

type pageImageService struct {
	pages   pageImageRepository
	storage imageStore
}

// UploadPageImage mengunggah halaman gambar sesuai aturan bisnis aplikasi.
func (s *pageImageService) UploadPageImage(ctx context.Context, userID, pageID int64, filename, altText string, data []byte) (models.PageImage, error) {
	filename = cleanOriginalFilename(filename)
	altText = strings.TrimSpace(altText)
	if userID <= 0 || pageID <= 0 || len(data) == 0 || int64(len(data)) > config.MaxPageImageSizeBytes || utf8.RuneCountInString(altText) > maxPageImageAltLen {
		return models.PageImage{}, ErrInvalidPageInput
	}
	extension, contentType, err := validatePhotoFile(filename, data)
	if err != nil {
		return models.PageImage{}, ErrInvalidPageInput
	}
	if s.storage == nil {
		return models.PageImage{}, ErrPageStorageUnavailable
	}
	if _, err := s.pages.GetPageByIDAndUserID(ctx, userID, pageID); err != nil {
		return models.PageImage{}, fmt.Errorf("verify page ownership before image upload: %w", err)
	}
	name := make([]byte, 16)
	if _, err := rand.Read(name); err != nil {
		return models.PageImage{}, fmt.Errorf("generate page image object name: %w", err)
	}
	key := pageObjectPrefix(pageID) + "images/" + hex.EncodeToString(name) + extension
	info, err := s.storage.Put(ctx, key, contentType, int64(len(data)), bytes.NewReader(data))
	if err != nil {
		return models.PageImage{}, fmt.Errorf("%w: upload image object: %v", ErrPageStorageUnavailable, err)
	}
	image := models.PageImage{
		PageID: pageID, ObjectKey: info.ObjectKey, OriginalFilename: filename,
		ContentType: contentType, SizeBytes: info.Size, AltText: altText,
	}
	created, err := s.pages.CreatePageImage(ctx, image)
	if err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
		defer cancel()
		cleanupErr := s.storage.Remove(cleanupCtx, info.ObjectKey)
		if cleanupErr != nil {
			return models.PageImage{}, fmt.Errorf("save page image metadata: %w; cleanup object: %v", err, cleanupErr)
		}
		return models.PageImage{}, fmt.Errorf("save page image metadata: %w", err)
	}
	return created, nil
}

// GetPageImage Mengambil metadata gambar halaman untuk user pemiliknya.
func (s *pageImageService) GetPageImage(ctx context.Context, userID, pageID, imageID int64) (models.PageImageAccess, error) {
	if userID <= 0 || pageID <= 0 || imageID <= 0 {
		return models.PageImageAccess{}, ErrInvalidPageInput
	}
	if s.storage == nil {
		return models.PageImageAccess{}, ErrPageStorageUnavailable
	}
	image, err := s.pages.GetPageImage(ctx, userID, pageID, imageID)
	if err != nil {
		return models.PageImageAccess{}, fmt.Errorf("get page image %d: %w", imageID, err)
	}
	const urlLifetime = 15 * time.Minute
	accessURL, err := s.storage.PresignGet(ctx, image.ObjectKey, urlLifetime)
	if err != nil {
		return models.PageImageAccess{}, fmt.Errorf("%w: create page image URL: %v", ErrPageStorageUnavailable, err)
	}
	return models.PageImageAccess{PageImage: image, AccessURL: accessURL.String(), URLExpiresAt: time.Now().Add(urlLifetime)}, nil
}

// DeletePageImage menghapus halaman gambar sesuai aturan bisnis aplikasi.
func (s *pageImageService) DeletePageImage(ctx context.Context, userID, pageID, imageID int64) error {
	if userID <= 0 || pageID <= 0 || imageID <= 0 {
		return ErrInvalidPageInput
	}
	if s.storage == nil {
		return ErrPageStorageUnavailable
	}
	image, err := s.pages.GetPageImage(ctx, userID, pageID, imageID)
	if err != nil {
		return fmt.Errorf("verify page image ownership before delete: %w", err)
	}
	if err := s.storage.Remove(ctx, image.ObjectKey); err != nil {
		return fmt.Errorf("%w: remove image object: %v", ErrPageStorageUnavailable, err)
	}
	if err := s.pages.DeletePageImage(ctx, userID, pageID, imageID); err != nil {
		return fmt.Errorf("delete page image metadata after object cleanup: %w", err)
	}
	return nil
}

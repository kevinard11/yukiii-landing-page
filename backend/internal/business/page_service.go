package business

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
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

var (
	ErrInvalidPageInput       = errors.New("data halaman tidak valid")
	ErrPageStorageUnavailable = errors.New("storage gambar halaman tidak tersedia")
	ErrPageNotFound           = models.ErrPageNotFound
	ErrPageImageNotFound      = models.ErrPageImageNotFound
)

const (
	maxPageTitleLength = 200
	maxPageImageAltLen = 500
	maxPageListLimit   = 100
)

// PageListFilter menyimpan state yang dibutuhkan fitur halaman list filter.
type PageListFilter struct {
	Limit        int
	Offset       int
	FavoriteOnly bool
}

// pageRepository menetapkan operasi penyimpanan data yang dibutuhkan lapisan pemanggil.
type pageRepository interface {
	CreatePage(context.Context, int64, string, []byte, []int64) (models.Page, error)
	GetPagesByUserID(context.Context, int64, int, int, bool) ([]models.Page, int, error)
	GetPageFavoriteIDs(context.Context, int64, []int64) (map[int64]bool, error)
	SetPageFavorite(context.Context, int64, int64) error
	RemovePageFavorite(context.Context, int64, int64) error
	GetPageByIDAndUserID(context.Context, int64, int64) (models.Page, error)
	UpdatePage(context.Context, int64, int64, *string, []byte, bool, []int64, bool) (models.Page, error)
	GetPageTodosByPageIDs(context.Context, int64, []int64) (map[int64][]models.LinkedTodo, error)
	DeletePage(context.Context, int64, int64) error
	GetPageImages(context.Context, int64, int64) ([]models.PageImage, error)
	CreatePageImage(context.Context, models.PageImage) (models.PageImage, error)
	GetPageImage(context.Context, int64, int64, int64) (models.PageImage, error)
	PageImageBelongsToPage(context.Context, int64, int64, int64) (bool, error)
	DeletePageImage(context.Context, int64, int64, int64) error
}

// pageObjectStore menyimpan state yang dibutuhkan fitur halaman object store.
type pageObjectStore interface {
	Put(context.Context, string, string, int64, io.Reader) (storage.ObjectInfo, error)
	Remove(context.Context, string) error
	RemovePrefix(context.Context, string) error
	PresignGet(context.Context, string, time.Duration) (*url.URL, error)
}

// PageService menjalankan use case dan aturan bisnis fitur halaman.
type PageService struct {
	pages   pageRepository
	storage pageObjectStore
}

// NewPageService membuat page service dan menyiapkan dependency yang dibutuhkan.
func NewPageService(pages pageRepository, objectStore pageObjectStore) *PageService {
	return &PageService{pages: pages, storage: objectStore}
}

// CreatePage Memvalidasi data halaman dan relasi task sebelum menyimpannya.
func (s *PageService) CreatePage(ctx context.Context, userID int64, input models.CreatePageRequest) (models.Page, error) {
	input.Title = strings.TrimSpace(input.Title)
	if userID <= 0 || !validPageTitle(input.Title) || !validLinkedTodoIDs(input.TodoIDs) {
		return models.Page{}, ErrInvalidPageInput
	}
	content, imageIDs, err := marshalPageDocument(input.Content)
	if err != nil || len(imageIDs) != 0 {
		return models.Page{}, ErrInvalidPageInput
	}
	page, err := s.pages.CreatePage(ctx, userID, input.Title, content, input.TodoIDs)
	if err != nil {
		return models.Page{}, fmt.Errorf("create page for user %d: %w", userID, err)
	}
	linkedTodos, err := s.pages.GetPageTodosByPageIDs(ctx, userID, []int64{page.PageID})
	if err != nil {
		return models.Page{}, fmt.Errorf("load linked todos for new page %d: %w", page.PageID, err)
	}
	page.LinkedTodos = emptyLinkedTodos(linkedTodos[page.PageID])
	return page, nil
}

// ListPages Mengambil halaman milik user berdasarkan filter dan pagination.
func (s *PageService) ListPages(ctx context.Context, userID int64, filter PageListFilter) (models.PageListResponse, error) {
	if userID <= 0 || filter.Limit < 1 || filter.Limit > maxPageListLimit || filter.Offset < 0 {
		return models.PageListResponse{}, ErrInvalidPageInput
	}
	pages, total, err := s.pages.GetPagesByUserID(ctx, userID, filter.Limit, filter.Offset, filter.FavoriteOnly)
	if err != nil {
		return models.PageListResponse{}, fmt.Errorf("list pages for user %d: %w", userID, err)
	}
	if pages == nil {
		pages = []models.Page{}
	}
	pageIDs := make([]int64, len(pages))
	for i := range pages {
		pageIDs[i] = pages[i].PageID
	}
	linkedTodos, err := s.pages.GetPageTodosByPageIDs(ctx, userID, pageIDs)
	if err != nil {
		return models.PageListResponse{}, fmt.Errorf("load task links for pages: %w", err)
	}
	favorites, err := s.pages.GetPageFavoriteIDs(ctx, userID, pageIDs)
	if err != nil {
		return models.PageListResponse{}, fmt.Errorf("load page favorites: %w", err)
	}
	for i := range pages {
		pages[i].LinkedTodos = emptyLinkedTodos(linkedTodos[pages[i].PageID])
		pages[i].IsFavorite = favorites[pages[i].PageID]
	}
	return models.PageListResponse{Items: pages, Total: total, Limit: filter.Limit, Offset: filter.Offset}, nil
}

// GetPage mengambil halaman sesuai aturan bisnis aplikasi.
func (s *PageService) GetPage(ctx context.Context, userID, pageID int64) (models.PageDetail, error) {
	if userID <= 0 || pageID <= 0 {
		return models.PageDetail{}, ErrInvalidPageInput
	}
	page, err := s.pages.GetPageByIDAndUserID(ctx, userID, pageID)
	if err != nil {
		return models.PageDetail{}, fmt.Errorf("get page %d: %w", pageID, err)
	}
	images, err := s.pages.GetPageImages(ctx, userID, pageID)
	if err != nil {
		return models.PageDetail{}, fmt.Errorf("get images for page %d: %w", pageID, err)
	}
	if images == nil {
		images = []models.PageImage{}
	}
	linkedTodos, err := s.pages.GetPageTodosByPageIDs(ctx, userID, []int64{pageID})
	if err != nil {
		return models.PageDetail{}, fmt.Errorf("get linked todos for page %d: %w", pageID, err)
	}
	page.LinkedTodos = emptyLinkedTodos(linkedTodos[pageID])
	favorites, err := s.pages.GetPageFavoriteIDs(ctx, userID, []int64{pageID})
	if err != nil {
		return models.PageDetail{}, fmt.Errorf("load page favorite: %w", err)
	}
	page.IsFavorite = favorites[pageID]
	return models.PageDetail{Page: page, Images: images}, nil
}

// SetPageFavorite menyimpan favorit halaman secara pribadi untuk user yang sedang login.
func (s *PageService) SetPageFavorite(ctx context.Context, userID, pageID int64) error {
	if userID <= 0 || pageID <= 0 {
		return ErrInvalidPageInput
	}
	if err := s.pages.SetPageFavorite(ctx, userID, pageID); err != nil {
		return fmt.Errorf("set page favorite: %w", err)
	}
	return nil
}

// RemovePageFavorite menghapus status favorit tanpa mengubah data halaman.
func (s *PageService) RemovePageFavorite(ctx context.Context, userID, pageID int64) error {
	if userID <= 0 || pageID <= 0 {
		return ErrInvalidPageInput
	}
	if err := s.pages.RemovePageFavorite(ctx, userID, pageID); err != nil {
		return fmt.Errorf("remove page favorite: %w", err)
	}
	return nil
}

// UpdatePage Memvalidasi perubahan halaman dan relasi task sebelum menyimpan pembaruan.
func (s *PageService) UpdatePage(ctx context.Context, userID, pageID int64, input models.UpdatePageRequest) (models.Page, error) {
	if userID <= 0 || pageID <= 0 || (input.Title == nil && input.Content == nil && input.TodoIDs == nil) {
		return models.Page{}, ErrInvalidPageInput
	}
	updateTodoIDs := input.TodoIDs != nil
	var todoIDs []int64
	if updateTodoIDs {
		todoIDs = *input.TodoIDs
		if !validLinkedTodoIDs(todoIDs) {
			return models.Page{}, ErrInvalidPageInput
		}
	}
	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if !validPageTitle(title) {
			return models.Page{}, ErrInvalidPageInput
		}
		input.Title = &title
	}
	if _, err := s.pages.GetPageByIDAndUserID(ctx, userID, pageID); err != nil {
		return models.Page{}, fmt.Errorf("verify page ownership before update: %w", err)
	}

	var content []byte
	updateContent := input.Content != nil
	if updateContent {
		var imageIDs []int64
		var err error
		content, imageIDs, err = marshalPageDocument(*input.Content)
		if err != nil {
			return models.Page{}, ErrInvalidPageInput
		}
		for _, imageID := range imageIDs {
			belongs, err := s.pages.PageImageBelongsToPage(ctx, userID, pageID, imageID)
			if err != nil {
				return models.Page{}, fmt.Errorf("validate image %d on page %d: %w", imageID, pageID, err)
			}
			if !belongs {
				return models.Page{}, ErrInvalidPageInput
			}
		}
	}
	page, err := s.pages.UpdatePage(ctx, userID, pageID, input.Title, content, updateContent, todoIDs, updateTodoIDs)
	if err != nil {
		return models.Page{}, fmt.Errorf("update page %d: %w", pageID, err)
	}
	favorites, err := s.pages.GetPageFavoriteIDs(ctx, userID, []int64{pageID})
	if err != nil {
		return models.Page{}, fmt.Errorf("load page favorite after update: %w", err)
	}
	page.IsFavorite = favorites[pageID]
	linkedTodos, err := s.pages.GetPageTodosByPageIDs(ctx, userID, []int64{pageID})
	if err != nil {
		return models.Page{}, fmt.Errorf("load linked todos for page %d: %w", pageID, err)
	}
	page.LinkedTodos = emptyLinkedTodos(linkedTodos[pageID])
	return page, nil
}

// validLinkedTodoIDs Memastikan ID task yang ditautkan valid dan tidak berulang.
func validLinkedTodoIDs(todoIDs []int64) bool {
	if len(todoIDs) > 50 {
		return false
	}
	seen := make(map[int64]struct{}, len(todoIDs))
	for _, todoID := range todoIDs {
		if todoID <= 0 {
			return false
		}
		if _, exists := seen[todoID]; exists {
			return false
		}
		seen[todoID] = struct{}{}
	}
	return true
}

// emptyLinkedTodos Membuat daftar relasi task kosong untuk response tanpa task tertaut.
func emptyLinkedTodos(todos []models.LinkedTodo) []models.LinkedTodo {
	if todos == nil {
		return []models.LinkedTodo{}
	}
	return todos
}

// DeletePage menghapus halaman sesuai aturan bisnis aplikasi.
func (s *PageService) DeletePage(ctx context.Context, userID, pageID int64) error {
	if userID <= 0 || pageID <= 0 {
		return ErrInvalidPageInput
	}
	if _, err := s.pages.GetPageByIDAndUserID(ctx, userID, pageID); err != nil {
		return fmt.Errorf("verify page ownership before delete: %w", err)
	}
	images, err := s.pages.GetPageImages(ctx, userID, pageID)
	if err != nil {
		return fmt.Errorf("list images before deleting page %d: %w", pageID, err)
	}
	if len(images) > 0 {
		if s.storage == nil {
			return ErrPageStorageUnavailable
		}
		if err := s.storage.RemovePrefix(ctx, pageObjectPrefix(pageID)); err != nil {
			return fmt.Errorf("%w: remove objects for page %d: %v", ErrPageStorageUnavailable, pageID, err)
		}
	}
	if err := s.pages.DeletePage(ctx, userID, pageID); err != nil {
		return fmt.Errorf("delete page %d after object cleanup: %w", pageID, err)
	}
	return nil
}

// UploadPageImage mengunggah halaman gambar sesuai aturan bisnis aplikasi.
func (s *PageService) UploadPageImage(ctx context.Context, userID, pageID int64, filename, altText string, data []byte) (models.PageImage, error) {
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
func (s *PageService) GetPageImage(ctx context.Context, userID, pageID, imageID int64) (models.PageImageAccess, error) {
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
func (s *PageService) DeletePageImage(ctx context.Context, userID, pageID, imageID int64) error {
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

// validPageTitle Memastikan judul halaman terisi dan tidak melewati batas panjang.
func validPageTitle(title string) bool {
	return title != "" && utf8.RuneCountInString(title) <= maxPageTitleLength
}

// marshalPageDocument Memvalidasi blok editor lalu mengubah dokumen halaman menjadi JSON.
func marshalPageDocument(document models.PageDocument) ([]byte, []int64, error) {
	if document.Version != 1 || document.Blocks == nil || len(document.Blocks) > 500 {
		return nil, nil, ErrInvalidPageInput
	}
	imageIDs := make([]int64, 0)
	for _, block := range document.Blocks {
		var values map[string]json.RawMessage
		if block.Type == "" || len(block.Data) == 0 || !json.Valid(block.Data) || json.Unmarshal(block.Data, &values) != nil || values == nil {
			return nil, nil, ErrInvalidPageInput
		}
		if !validPageBlock(block.Type, values) {
			return nil, nil, ErrInvalidPageInput
		}
		if block.Type == "image" {
			var image struct {
				ImageID int64 `json:"image_id"`
			}
			if err := json.Unmarshal(block.Data, &image); err != nil || image.ImageID <= 0 {
				return nil, nil, ErrInvalidPageInput
			}
			imageIDs = append(imageIDs, image.ImageID)
		}
	}
	content, err := json.Marshal(document)
	if err != nil {
		return nil, nil, fmt.Errorf("encode page document: %w", err)
	}
	return content, imageIDs, nil
}

// validPageBlock Memvalidasi jenis blok halaman dan bentuk data JSON-nya.
func validPageBlock(blockType string, data map[string]json.RawMessage) bool {
	stringField := func(name string, required bool) bool {
		raw, ok := data[name]
		if !ok {
			return !required
		}
		var value string
		return json.Unmarshal(raw, &value) == nil
	}
	switch blockType {
	case "heading":
		var heading struct {
			Level int    `json:"level"`
			Text  string `json:"text"`
		}
		return json.Unmarshal(rawObject(data), &heading) == nil && heading.Level >= 1 && heading.Level <= 6 && utf8.ValidString(heading.Text)
	case "paragraph", "quote":
		return stringField("text", true)
	case "callout":
		return stringField("text", true) && stringField("variant", false)
	case "bullet_list", "ordered_list":
		var list struct {
			Items []string `json:"items"`
		}
		return json.Unmarshal(rawObject(data), &list) == nil && list.Items != nil && len(list.Items) <= 500
	case "table":
		var table struct {
			Rows [][]string `json:"rows"`
		}
		if json.Unmarshal(rawObject(data), &table) != nil || table.Rows == nil || len(table.Rows) > 100 {
			return false
		}
		for _, row := range table.Rows {
			if len(row) > 30 {
				return false
			}
		}
		return true
	case "image":
		var image struct {
			ImageID int64  `json:"image_id"`
			AltText string `json:"alt_text"`
		}
		return json.Unmarshal(rawObject(data), &image) == nil && image.ImageID > 0 && utf8.RuneCountInString(image.AltText) <= maxPageImageAltLen
	case "divider":
		return true
	default:
		return false
	}
}

// rawObject Memastikan isi JSON merupakan object.
func rawObject(fields map[string]json.RawMessage) []byte {
	encoded, _ := json.Marshal(fields)
	return encoded
}

// pageObjectPrefix Membentuk prefix object MinIO untuk gambar milik sebuah halaman.
func pageObjectPrefix(pageID int64) string {
	return fmt.Sprintf("pages/%d/", pageID)
}

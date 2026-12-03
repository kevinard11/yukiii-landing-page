package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PageRepository membaca dan mengubah data halaman di PostgreSQL.
type PageRepository struct {
	db *pgxpool.Pool
}

// NewPageRepository membuat page repository dan menyiapkan dependency yang dibutuhkan.
func NewPageRepository(db *pgxpool.Pool) *PageRepository {
	return &PageRepository{db: db}
}

// CreatePage Memvalidasi data halaman dan relasi task sebelum menyimpannya.
func (r *PageRepository) CreatePage(ctx context.Context, userID int64, title string, content []byte, todoIDs []int64) (models.Page, error) {
	// Mulai transaksi agar perubahan terkait dapat di-commit bersama atau di-rollback bersama.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return models.Page{}, fmt.Errorf("begin create page: %w", err)
	}
	// Rollback membersihkan transaksi bila fungsi keluar sebelum commit; setelah commit tidak ada perubahan lagi.
	defer tx.Rollback(ctx)

	page, err := scanPage(tx.QueryRow(ctx, `
		INSERT INTO public.pages (user_id, title, content)
		VALUES ($1, $2, $3::jsonb)
		RETURNING page_id, user_id, title, content, created_at, updated_at
	`, userID, title, content))
	if err != nil {
		return models.Page{}, fmt.Errorf("insert page: %w", err)
	}
	if err := replacePageTodoLinks(ctx, tx, userID, page.PageID, todoIDs); err != nil {
		return models.Page{}, err
	}
	// Commit menerapkan seluruh perubahan transaksi sebagai satu unit.
	if err := tx.Commit(ctx); err != nil {
		return models.Page{}, fmt.Errorf("commit create page: %w", err)
	}
	return page, nil
}

// GetPagesByUserID mengambil halaman milik user di PostgreSQL.
func (r *PageRepository) GetPagesByUserID(ctx context.Context, userID int64, limit, offset int, favoriteOnly bool) ([]models.Page, int, error) {
	var total int
	owner, scopeArgs := ownerPredicate(ctx, "user_id", 1, 3)
	args := append([]any{userID, favoriteOnly}, scopeArgs...)
	where := owner + ` AND is_deleted=FALSE AND (NOT $2 OR EXISTS (SELECT 1 FROM public.page_favorites f WHERE f.user_id=$1 AND f.page_id=pages.page_id AND f.is_deleted=FALSE))`
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM public.pages WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count pages for user: %w", err)
	}
	rows, err := r.db.Query(ctx, `
		SELECT page_id, user_id, title, content, created_at, updated_at
		FROM public.pages
		WHERE `+where+`
		ORDER BY updated_at DESC, page_id DESC
		LIMIT `+pageParameters(len(args)), append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("query pages for user: %w", err)
	}
	// Tutup hasil query agar cursor dan koneksi database dapat digunakan kembali.
	defer rows.Close()

	pages := make([]models.Page, 0)
	for rows.Next() {
		page, err := scanPage(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan page: %w", err)
		}
		pages = append(pages, page)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate pages: %w", err)
	}
	return pages, total, nil
}

// GetPageFavoriteIDs mengembalikan status favorit user untuk daftar halaman yang ditampilkan.
func (r *PageRepository) GetPageFavoriteIDs(ctx context.Context, userID int64, pageIDs []int64) (map[int64]bool, error) {
	result := make(map[int64]bool, len(pageIDs))
	if len(pageIDs) == 0 {
		return result, nil
	}
	rows, err := r.db.Query(ctx, `SELECT page_id FROM public.page_favorites WHERE user_id=$1 AND page_id=ANY($2::bigint[]) AND is_deleted=FALSE`, userID, pageIDs)
	if err != nil {
		return nil, fmt.Errorf("query page favorites: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var pageID int64
		if err := rows.Scan(&pageID); err != nil {
			return nil, fmt.Errorf("scan page favorite: %w", err)
		}
		result[pageID] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate page favorites: %w", err)
	}
	return result, nil
}

// SetPageFavorite menambahkan relasi favorit hanya untuk halaman aktif milik user.
func (r *PageRepository) SetPageFavorite(ctx context.Context, userID, pageID int64) error {
	command, err := r.db.Exec(ctx, `INSERT INTO public.page_favorites (user_id,page_id) SELECT $1,page_id FROM public.pages WHERE page_id=$2 AND user_id=$1 AND is_deleted=FALSE ON CONFLICT (user_id,page_id) WHERE is_deleted=FALSE DO NOTHING`, userID, pageID)
	if err != nil {
		return fmt.Errorf("insert page favorite: %w", err)
	}
	if command.RowsAffected() == 0 {
		var accessible bool
		if err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.pages WHERE page_id=$1 AND user_id=$2 AND is_deleted=FALSE)`, pageID, userID).Scan(&accessible); err != nil {
			return fmt.Errorf("check page for favorite: %w", err)
		}
		if !accessible {
			return models.ErrPageNotFound
		}
	}
	return nil
}

// RemovePageFavorite menghapus status favorit aktif milik user pada halaman tersebut.
func (r *PageRepository) RemovePageFavorite(ctx context.Context, userID, pageID int64) error {
	var accessible bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.pages WHERE page_id=$1 AND user_id=$2 AND is_deleted=FALSE)`, pageID, userID).Scan(&accessible); err != nil {
		return fmt.Errorf("check page for favorite removal: %w", err)
	}
	if !accessible {
		return models.ErrPageNotFound
	}
	if _, err := r.db.Exec(ctx, `UPDATE public.page_favorites SET is_deleted=TRUE WHERE user_id=$1 AND page_id=$2 AND is_deleted=FALSE`, userID, pageID); err != nil {
		return fmt.Errorf("soft delete page favorite: %w", err)
	}
	return nil
}

// GetPageByIDAndUserID Mengambil halaman berdasarkan ID dan memastikan halaman dimiliki user peminta.
func (r *PageRepository) GetPageByIDAndUserID(ctx context.Context, userID, pageID int64) (models.Page, error) {
	page, err := scanPage(r.db.QueryRow(ctx, `
		SELECT page_id, user_id, title, content, created_at, updated_at
		FROM public.pages
		WHERE page_id = $1 AND user_id = $2 AND is_deleted=FALSE
	`, pageID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Page{}, fmt.Errorf("%w: id %d", models.ErrPageNotFound, pageID)
	}
	if err != nil {
		return models.Page{}, fmt.Errorf("query page by owner: %w", err)
	}
	return page, nil
}

// UpdatePage Memvalidasi perubahan halaman dan relasi task sebelum menyimpan pembaruan.
func (r *PageRepository) UpdatePage(ctx context.Context, userID, pageID int64, title *string, content []byte, updateContent bool, todoIDs []int64, updateTodoIDs bool) (models.Page, error) {
	// Mulai transaksi agar perubahan terkait dapat di-commit bersama atau di-rollback bersama.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return models.Page{}, fmt.Errorf("begin update page: %w", err)
	}
	// Rollback membersihkan transaksi bila fungsi keluar sebelum commit; setelah commit tidak ada perubahan lagi.
	defer tx.Rollback(ctx)
	var contentValue any
	if updateContent {
		contentValue = content
	}
	page, err := scanPage(tx.QueryRow(ctx, `
		UPDATE public.pages
		SET title = COALESCE($3, title),
		    content = CASE WHEN $4::boolean THEN $5::jsonb ELSE content END
		WHERE page_id = $1 AND user_id = $2 AND is_deleted=FALSE
		RETURNING page_id, user_id, title, content, created_at, updated_at
	`, pageID, userID, title, updateContent, contentValue))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Page{}, fmt.Errorf("%w: id %d", models.ErrPageNotFound, pageID)
	}
	if err != nil {
		return models.Page{}, fmt.Errorf("update page: %w", err)
	}
	if updateTodoIDs {
		if err := replacePageTodoLinks(ctx, tx, userID, pageID, todoIDs); err != nil {
			return models.Page{}, err
		}
	}
	// Commit menerapkan seluruh perubahan transaksi sebagai satu unit.
	if err := tx.Commit(ctx); err != nil {
		return models.Page{}, fmt.Errorf("commit update page: %w", err)
	}
	return page, nil
}

// GetPageTodosByPageIDs Mengambil task yang terhubung ke halaman milik user.
func (r *PageRepository) GetPageTodosByPageIDs(ctx context.Context, userID int64, pageIDs []int64) (map[int64][]models.LinkedTodo, error) {
	result := make(map[int64][]models.LinkedTodo, len(pageIDs))
	if len(pageIDs) == 0 {
		return result, nil
	}
	actorID := models.RequestAccessScope(ctx).ActorID
	if actorID == 0 {
		actorID = userID
	}
	owner, scopeArgs := relatedOwnerPredicate(ctx, "todos", "t.user_id", 1, 3)
	rows, err := r.db.Query(ctx, `
		SELECT l.page_id, t.todo_id, t.title
		FROM public.todo_links l
		JOIN public.todos t ON t.todo_id = l.todo_id AND t.user_id = l.user_id
		JOIN public.pages p ON p.page_id = l.page_id AND p.user_id = l.user_id
		WHERE `+owner+` AND l.page_id = ANY($2::bigint[])
		  AND l.is_deleted=FALSE AND t.is_deleted=FALSE AND p.is_deleted=FALSE
		ORDER BY l.page_id, l.position, t.todo_id
	`, append([]any{actorID, pageIDs}, scopeArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("query linked todos for pages: %w", err)
	}
	// Tutup hasil query agar cursor dan koneksi database dapat digunakan kembali.
	defer rows.Close()
	for rows.Next() {
		var pageID int64
		var todo models.LinkedTodo
		if err := rows.Scan(&pageID, &todo.TodoID, &todo.Title); err != nil {
			return nil, fmt.Errorf("scan linked todo for page: %w", err)
		}
		todo.Path = fmt.Sprintf("/todos/%d", todo.TodoID)
		result[pageID] = append(result[pageID], todo)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate linked todos for pages: %w", err)
	}
	return result, nil
}

// replacePageTodoLinks Mengganti relasi halaman ke task di dalam transaksi database.
func replacePageTodoLinks(ctx context.Context, tx pgx.Tx, userID, pageID int64, todoIDs []int64) error {
	if _, err := tx.Exec(ctx, `UPDATE public.todo_links SET is_deleted=TRUE WHERE user_id=$1 AND page_id=$2 AND is_deleted=FALSE`, userID, pageID); err != nil {
		return fmt.Errorf("replace page task links: soft delete old links: %w", err)
	}
	for position, todoID := range todoIDs {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.todos WHERE user_id=$1 AND todo_id=$2 AND is_deleted=FALSE)`, userID, todoID).Scan(&exists); err != nil {
			return fmt.Errorf("check linked todo %d: %w", todoID, err)
		}
		if !exists {
			return fmt.Errorf("%w: id %d", models.ErrTodoNotFound, todoID)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.todo_links (user_id, todo_id, page_id, position)
			VALUES ($1, $2, $3, $4)
		`, userID, todoID, pageID, position); err != nil {
			return fmt.Errorf("insert page-task link: %w", err)
		}
	}
	return nil
}

// DeletePage menghapus halaman di PostgreSQL.
func (r *PageRepository) DeletePage(ctx context.Context, userID, pageID int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin soft delete page: %w", err)
	}
	defer tx.Rollback(ctx)
	result, err := tx.Exec(ctx, `UPDATE public.pages SET is_deleted=TRUE WHERE page_id = $1 AND user_id = $2 AND is_deleted=FALSE`, pageID, userID)
	if err != nil {
		return fmt.Errorf("delete page: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("%w: id %d", models.ErrPageNotFound, pageID)
	}
	if _, err := tx.Exec(ctx, `UPDATE public.page_images SET is_deleted=TRUE WHERE page_id=$1 AND is_deleted=FALSE`, pageID); err != nil {
		return fmt.Errorf("soft delete page image metadata: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE public.todo_links SET is_deleted=TRUE WHERE user_id=$1 AND page_id=$2 AND is_deleted=FALSE`, userID, pageID); err != nil {
		return fmt.Errorf("soft delete page task links: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit soft delete page: %w", err)
	}
	return nil
}

// GetPageImages Mengambil metadata gambar yang tersimpan pada halaman.
func (r *PageRepository) GetPageImages(ctx context.Context, userID, pageID int64) ([]models.PageImage, error) {
	rows, err := r.db.Query(ctx, `
		SELECT i.image_id, i.page_id, i.object_key, i.original_filename,
		       i.content_type, i.size_bytes, i.alt_text, i.created_at, i.updated_at
		FROM public.page_images i
		JOIN public.pages p ON p.page_id = i.page_id
		WHERE p.page_id = $1 AND p.user_id = $2 AND p.is_deleted=FALSE AND i.is_deleted=FALSE
		ORDER BY i.created_at, i.image_id
	`, pageID, userID)
	if err != nil {
		return nil, fmt.Errorf("query page images: %w", err)
	}
	// Tutup hasil query agar cursor dan koneksi database dapat digunakan kembali.
	defer rows.Close()

	images := make([]models.PageImage, 0)
	for rows.Next() {
		image, err := scanPageImage(rows)
		if err != nil {
			return nil, fmt.Errorf("scan page image: %w", err)
		}
		images = append(images, image)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate page images: %w", err)
	}
	return images, nil
}

// CreatePageImage Menyimpan metadata gambar halaman ke PostgreSQL.
func (r *PageRepository) CreatePageImage(ctx context.Context, image models.PageImage) (models.PageImage, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO public.page_images (page_id, object_key, original_filename, content_type, size_bytes, alt_text)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING image_id, page_id, object_key, original_filename, content_type, size_bytes, alt_text, created_at, updated_at
	`, image.PageID, image.ObjectKey, image.OriginalFilename, image.ContentType, image.SizeBytes, image.AltText).Scan(
		&image.ImageID, &image.PageID, &image.ObjectKey, &image.OriginalFilename,
		&image.ContentType, &image.SizeBytes, &image.AltText, &image.CreatedAt, &image.UpdatedAt,
	)
	if err != nil {
		return models.PageImage{}, fmt.Errorf("insert page image metadata: %w", err)
	}
	return image, nil
}

// GetPageImage Mengambil metadata gambar halaman untuk user pemiliknya.
func (r *PageRepository) GetPageImage(ctx context.Context, userID, pageID, imageID int64) (models.PageImage, error) {
	image, err := scanPageImage(r.db.QueryRow(ctx, `
		SELECT i.image_id, i.page_id, i.object_key, i.original_filename,
		       i.content_type, i.size_bytes, i.alt_text, i.created_at, i.updated_at
		FROM public.page_images i
		JOIN public.pages p ON p.page_id = i.page_id
		WHERE i.image_id = $1 AND i.page_id = $2 AND p.user_id = $3 AND p.is_deleted=FALSE AND i.is_deleted=FALSE
	`, imageID, pageID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.PageImage{}, fmt.Errorf("%w: id %d", models.ErrPageImageNotFound, imageID)
	}
	if err != nil {
		return models.PageImage{}, fmt.Errorf("query page image by owner: %w", err)
	}
	return image, nil
}

// PageImageBelongsToPage Memeriksa kepemilikan gambar, halaman, dan user pada relasi database.
func (r *PageRepository) PageImageBelongsToPage(ctx context.Context, userID, pageID, imageID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM public.page_images i
			JOIN public.pages p ON p.page_id = i.page_id
			WHERE i.image_id = $1 AND i.page_id = $2 AND p.user_id = $3 AND p.is_deleted=FALSE AND i.is_deleted=FALSE
		)
	`, imageID, pageID, userID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check page image ownership: %w", err)
	}
	return exists, nil
}

// DeletePageImage menghapus halaman gambar di PostgreSQL.
func (r *PageRepository) DeletePageImage(ctx context.Context, userID, pageID, imageID int64) error {
	// Mulai transaksi agar perubahan terkait dapat di-commit bersama atau di-rollback bersama.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete page image: %w", err)
	}
	// Rollback membersihkan transaksi bila fungsi keluar sebelum commit; setelah commit tidak ada perubahan lagi.
	defer tx.Rollback(ctx)

	var content []byte
	err = tx.QueryRow(ctx, `
		SELECT p.content FROM public.pages p
		WHERE p.page_id = $1 AND p.user_id = $2 AND p.is_deleted=FALSE FOR UPDATE
	`, pageID, userID).Scan(&content)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: id %d", models.ErrPageNotFound, pageID)
	}
	if err != nil {
		return fmt.Errorf("lock page before image deletion: %w", err)
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.page_images WHERE page_id=$1 AND image_id=$2 AND is_deleted=FALSE)`, pageID, imageID).Scan(&exists); err != nil {
		return fmt.Errorf("check page image before deletion: %w", err)
	}
	if !exists {
		return fmt.Errorf("%w: id %d", models.ErrPageImageNotFound, imageID)
	}
	var document models.PageDocument
	if err := json.Unmarshal(content, &document); err != nil {
		return fmt.Errorf("decode page content before image deletion: %w", err)
	}
	blocks := make([]models.PageBlock, 0, len(document.Blocks))
	for _, block := range document.Blocks {
		if block.Type == "image" {
			var image struct {
				ImageID int64 `json:"image_id"`
			}
			if json.Unmarshal(block.Data, &image) == nil && image.ImageID == imageID {
				continue
			}
		}
		blocks = append(blocks, block)
	}
	document.Blocks = blocks
	updatedContent, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("encode page content after image deletion: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE public.pages SET content=$1::jsonb WHERE page_id=$2`, updatedContent, pageID); err != nil {
		return fmt.Errorf("remove page image references: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE public.page_images SET is_deleted=TRUE WHERE page_id=$1 AND image_id=$2 AND is_deleted=FALSE`, pageID, imageID); err != nil {
		return fmt.Errorf("soft delete page image metadata: %w", err)
	}
	// Commit menerapkan seluruh perubahan transaksi sebagai satu unit.
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit page image deletion: %w", err)
	}
	return nil
}

// rowScanner menyimpan state yang dibutuhkan fitur row scanner.
type rowScanner interface {
	Scan(dest ...any) error
}

// scanPage Memetakan satu baris query ke model halaman.
func scanPage(row rowScanner) (models.Page, error) {
	var page models.Page
	var content []byte
	err := row.Scan(&page.PageID, &page.UserID, &page.Title, &content, &page.CreatedAt, &page.UpdatedAt)
	if err != nil {
		return models.Page{}, err
	}
	if err := json.Unmarshal(content, &page.Content); err != nil {
		return models.Page{}, fmt.Errorf("decode page content: %w", err)
	}
	if page.Content.Blocks == nil {
		page.Content.Blocks = []models.PageBlock{}
	}
	return page, nil
}

// scanPageImage Memetakan satu baris query ke model metadata gambar.
func scanPageImage(row rowScanner) (models.PageImage, error) {
	var image models.PageImage
	err := row.Scan(&image.ImageID, &image.PageID, &image.ObjectKey, &image.OriginalFilename,
		&image.ContentType, &image.SizeBytes, &image.AltText, &image.CreatedAt, &image.UpdatedAt)
	return image, err
}

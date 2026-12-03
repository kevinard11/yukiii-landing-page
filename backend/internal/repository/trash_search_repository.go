package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TrashSearchRepository membaca Trash dan pencarian global untuk user dari PostgreSQL.
type TrashSearchRepository struct{ db *pgxpool.Pool }

// NewTrashSearchRepository membuat repository Trash dan pencarian global.
func NewTrashSearchRepository(db *pgxpool.Pool) *TrashSearchRepository {
	return &TrashSearchRepository{db: db}
}

// ListDeletedTodos mengambil To-Do terhapus milik user beserta jumlah totalnya.
func (r *TrashSearchRepository) ListDeletedTodos(ctx context.Context, userID int64, limit, offset int) ([]models.DeletedTodo, int, error) {
	owner, scopeArgs := ownerPredicate(ctx, "user_id", 1, 2)
	args := append([]any{userID}, scopeArgs...)
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM public.todos WHERE `+owner+` AND is_deleted=TRUE`, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count deleted todos: %w", err)
	}
	rows, err := r.db.Query(ctx, `
		SELECT todo_id, parent_todo_id, title, description, status, priority, updated_at
		FROM public.todos
		WHERE `+owner+` AND is_deleted=TRUE
		ORDER BY updated_at DESC, todo_id DESC
		LIMIT `+pageParameters(len(args))+`
	`, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("query deleted todos: %w", err)
	}
	defer rows.Close()
	items := make([]models.DeletedTodo, 0)
	for rows.Next() {
		var item models.DeletedTodo
		var status, priority string
		if err := rows.Scan(&item.TodoID, &item.ParentTodoID, &item.Title, &item.Description, &status, &priority, &item.DeletedAt); err != nil {
			return nil, 0, fmt.Errorf("scan deleted todo: %w", err)
		}
		item.Status, item.Priority = models.TodoStatus(status), models.TodoPriority(priority)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate deleted todos: %w", err)
	}
	return items, total, nil
}

// ListDeletedPages mengambil Pages terhapus milik user beserta jumlah totalnya.
func (r *TrashSearchRepository) ListDeletedPages(ctx context.Context, userID int64, limit, offset int) ([]models.DeletedPage, int, error) {
	owner, scopeArgs := ownerPredicate(ctx, "user_id", 1, 2)
	args := append([]any{userID}, scopeArgs...)
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM public.pages WHERE `+owner+` AND is_deleted=TRUE`, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count deleted pages: %w", err)
	}
	rows, err := r.db.Query(ctx, `
		SELECT page_id, title, updated_at
		FROM public.pages
		WHERE `+owner+` AND is_deleted=TRUE
		ORDER BY updated_at DESC, page_id DESC
		LIMIT `+pageParameters(len(args))+`
	`, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("query deleted pages: %w", err)
	}
	defer rows.Close()
	items := make([]models.DeletedPage, 0)
	for rows.Next() {
		var item models.DeletedPage
		if err := rows.Scan(&item.PageID, &item.Title, &item.DeletedAt); err != nil {
			return nil, 0, fmt.Errorf("scan deleted page: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate deleted pages: %w", err)
	}
	return items, total, nil
}

// RestoreTodo memulihkan task yang dipilih dan turunannya yang dihapus dalam aksi yang sama.
func (r *TrashSearchRepository) RestoreTodo(ctx context.Context, userID, todoID int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin restore todo: %w", err)
	}
	defer tx.Rollback(ctx)
	var parentID *int64
	var deletedAt time.Time
	err = tx.QueryRow(ctx, `SELECT parent_todo_id, updated_at FROM public.todos WHERE user_id=$1 AND todo_id=$2 AND is_deleted=TRUE FOR UPDATE`, userID, todoID).Scan(&parentID, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrTrashItemNotFound
	}
	if err != nil {
		return fmt.Errorf("load deleted todo for restore: %w", err)
	}
	// Jangan membuat subtask aktif di bawah induk yang masih berada di Trash.
	if parentID != nil {
		var parentActive bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.todos WHERE user_id=$1 AND todo_id=$2 AND is_deleted=FALSE)`, userID, *parentID).Scan(&parentActive); err != nil {
			return fmt.Errorf("check todo parent before restore: %w", err)
		}
		if !parentActive {
			return models.ErrTrashParentActiveRequired
		}
	}
	_, err = tx.Exec(ctx, `
		WITH RECURSIVE deleted_tree AS (
			SELECT todo_id FROM public.todos
			WHERE user_id=$1 AND todo_id=$2 AND is_deleted=TRUE AND updated_at=$3
			UNION ALL
			SELECT child.todo_id FROM public.todos child
			JOIN deleted_tree parent ON child.parent_todo_id=parent.todo_id
			WHERE child.user_id=$1 AND child.is_deleted=TRUE AND child.updated_at=$3
		), restored AS (
			UPDATE public.todos task SET is_deleted=FALSE
			FROM deleted_tree tree
			WHERE task.user_id=$1 AND task.todo_id=tree.todo_id AND task.is_deleted=TRUE AND task.updated_at=$3
			RETURNING task.todo_id
		)
		UPDATE public.todo_links link SET is_deleted=FALSE
		FROM restored task
		WHERE link.user_id=$1 AND link.todo_id=task.todo_id AND link.is_deleted=TRUE AND link.updated_at=$3
		  AND (link.page_id IS NULL OR EXISTS (
			SELECT 1 FROM public.pages page WHERE page.page_id=link.page_id AND page.user_id=$1 AND page.is_deleted=FALSE
		  ))
	`, userID, todoID, deletedAt)
	if err != nil {
		return fmt.Errorf("restore todo and related links: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit todo restore: %w", err)
	}
	return nil
}

// RestorePage memulihkan dokumen dan relasi aktif tanpa menghidupkan metadata gambar yang sudah dihapus dari storage.
func (r *TrashSearchRepository) RestorePage(ctx context.Context, userID, pageID int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin restore page: %w", err)
	}
	defer tx.Rollback(ctx)
	var contentBytes []byte
	var deletedAt time.Time
	err = tx.QueryRow(ctx, `SELECT content, updated_at FROM public.pages WHERE user_id=$1 AND page_id=$2 AND is_deleted=TRUE FOR UPDATE`, userID, pageID).Scan(&contentBytes, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrTrashItemNotFound
	}
	if err != nil {
		return fmt.Errorf("load deleted page for restore: %w", err)
	}
	// Hapus blok yang metadata gambarnya sudah dihapus karena file terkait tidak lagi tersedia di storage.
	var document models.PageDocument
	if err := json.Unmarshal(contentBytes, &document); err != nil {
		return fmt.Errorf("decode page document during restore: %w", err)
	}
	imageRows, err := tx.Query(ctx, `SELECT image_id FROM public.page_images WHERE page_id=$1 AND is_deleted=TRUE`, pageID)
	if err != nil {
		return fmt.Errorf("query deleted page images during restore: %w", err)
	}
	deletedImageIDs := make(map[int64]struct{})
	for imageRows.Next() {
		var imageID int64
		if err := imageRows.Scan(&imageID); err != nil {
			imageRows.Close()
			return fmt.Errorf("scan deleted page image: %w", err)
		}
		deletedImageIDs[imageID] = struct{}{}
	}
	if err := imageRows.Err(); err != nil {
		imageRows.Close()
		return fmt.Errorf("iterate deleted page images: %w", err)
	}
	imageRows.Close()
	keptBlocks := make([]models.PageBlock, 0, len(document.Blocks))
	for _, block := range document.Blocks {
		if block.Type == "image" {
			var image struct {
				ImageID int64 `json:"image_id"`
			}
			if json.Unmarshal(block.Data, &image) == nil {
				if _, wasDeleted := deletedImageIDs[image.ImageID]; wasDeleted {
					continue
				}
			}
		}
		keptBlocks = append(keptBlocks, block)
	}
	document.Blocks = keptBlocks
	updatedContent, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("encode page document during restore: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE public.pages SET content=$1::jsonb, is_deleted=FALSE WHERE user_id=$2 AND page_id=$3 AND is_deleted=TRUE`, updatedContent, userID, pageID); err != nil {
		return fmt.Errorf("restore page document: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE public.todo_links link SET is_deleted=FALSE
		WHERE link.user_id=$1 AND link.page_id=$2 AND link.is_deleted=TRUE AND link.updated_at=$3
		  AND EXISTS (SELECT 1 FROM public.todos task WHERE task.todo_id=link.todo_id AND task.user_id=$1 AND task.is_deleted=FALSE)
	`, userID, pageID, deletedAt); err != nil {
		return fmt.Errorf("restore page task links: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit page restore: %w", err)
	}
	return nil
}

// Search finds matching tasks and pages, while keeping linked entities in each result.
func (r *TrashSearchRepository) Search(ctx context.Context, userID int64, query string, limit int) (models.GlobalSearchResponse, error) {
	response := models.GlobalSearchResponse{Query: query, Todos: []models.SearchTodoResult{}, Pages: []models.SearchPageResult{}}
	todoRows, err := r.db.Query(ctx, `
		SELECT DISTINCT task.todo_id, task.title, task.description, task.status, task.priority
		FROM public.todos task
		WHERE task.user_id=$1 AND task.is_deleted=FALSE AND (
			strpos(lower(task.title), lower($2)) > 0 OR strpos(lower(task.description), lower($2)) > 0
			OR EXISTS (
				SELECT 1 FROM public.todo_links link
				LEFT JOIN public.pages page ON page.page_id=link.page_id AND page.user_id=link.user_id AND page.is_deleted=FALSE
				WHERE link.user_id=$1 AND link.todo_id=task.todo_id AND link.is_deleted=FALSE
				AND (strpos(lower(COALESCE(link.title,'')), lower($2)) > 0
				  OR strpos(lower(COALESCE(link.url,'')), lower($2)) > 0
				  OR strpos(lower(COALESCE(page.title,'')), lower($2)) > 0
				  OR strpos(lower(COALESCE(page.content::text,'')), lower($2)) > 0)
			)
		)
		ORDER BY task.title, task.todo_id LIMIT $3
	`, userID, query, limit)
	if err != nil {
		return models.GlobalSearchResponse{}, fmt.Errorf("search todos: %w", err)
	}
	todoIDs := make([]int64, 0)
	for todoRows.Next() {
		var item models.SearchTodoResult
		var status, priority string
		if err := todoRows.Scan(&item.TodoID, &item.Title, &item.Description, &status, &priority); err != nil {
			todoRows.Close()
			return models.GlobalSearchResponse{}, fmt.Errorf("scan todo search result: %w", err)
		}
		item.Status, item.Priority = models.TodoStatus(status), models.TodoPriority(priority)
		item.Path = fmt.Sprintf("/todos/%d", item.TodoID)
		item.Links = []models.TodoLink{}
		todoIDs = append(todoIDs, item.TodoID)
		response.Todos = append(response.Todos, item)
	}
	if err := todoRows.Err(); err != nil {
		todoRows.Close()
		return models.GlobalSearchResponse{}, fmt.Errorf("iterate todo search results: %w", err)
	}
	todoRows.Close()
	linksByTodo, err := getTodoLinks(ctx, r.db, userID, todoIDs)
	if err != nil {
		return models.GlobalSearchResponse{}, fmt.Errorf("load todo search result links: %w", err)
	}
	for i := range response.Todos {
		response.Todos[i].Links = linksByTodo[response.Todos[i].TodoID]
	}

	pageRows, err := r.db.Query(ctx, `
		SELECT DISTINCT page.page_id, page.title, page.updated_at
		FROM public.pages page
		WHERE page.user_id=$1 AND page.is_deleted=FALSE AND (
			strpos(lower(page.title), lower($2)) > 0 OR strpos(lower(page.content::text), lower($2)) > 0
			OR EXISTS (
				SELECT 1 FROM public.todo_links link
				JOIN public.todos task ON task.todo_id=link.todo_id AND task.user_id=link.user_id AND task.is_deleted=FALSE
				WHERE link.user_id=$1 AND link.page_id=page.page_id AND link.is_deleted=FALSE
				AND (strpos(lower(task.title), lower($2)) > 0 OR strpos(lower(task.description), lower($2)) > 0
				  OR strpos(lower(COALESCE(link.title,'')), lower($2)) > 0
				  OR strpos(lower(COALESCE(link.url,'')), lower($2)) > 0)
			)
		)
		ORDER BY page.updated_at DESC, page.page_id DESC LIMIT $3
	`, userID, query, limit)
	if err != nil {
		return models.GlobalSearchResponse{}, fmt.Errorf("search pages: %w", err)
	}
	pageIDs := make([]int64, 0)
	for pageRows.Next() {
		var item models.SearchPageResult
		if err := pageRows.Scan(&item.PageID, &item.Title, &item.UpdatedAt); err != nil {
			pageRows.Close()
			return models.GlobalSearchResponse{}, fmt.Errorf("scan page search result: %w", err)
		}
		item.Path = fmt.Sprintf("/pages/%d", item.PageID)
		item.LinkedTodos = []models.LinkedTodo{}
		pageIDs = append(pageIDs, item.PageID)
		response.Pages = append(response.Pages, item)
	}
	if err := pageRows.Err(); err != nil {
		pageRows.Close()
		return models.GlobalSearchResponse{}, fmt.Errorf("iterate page search results: %w", err)
	}
	pageRows.Close()
	linkedTodos, err := searchLinkedTodos(ctx, r.db, userID, pageIDs)
	if err != nil {
		return models.GlobalSearchResponse{}, err
	}
	for i := range response.Pages {
		response.Pages[i].LinkedTodos = linkedTodos[response.Pages[i].PageID]
	}
	return response, nil
}

// searchLinkedTodos loads active task links included by the global Pages search.
func searchLinkedTodos(ctx context.Context, db *pgxpool.Pool, userID int64, pageIDs []int64) (map[int64][]models.LinkedTodo, error) {
	result := make(map[int64][]models.LinkedTodo, len(pageIDs))
	if len(pageIDs) == 0 {
		return result, nil
	}
	rows, err := db.Query(ctx, `
		SELECT link.page_id, task.todo_id, task.title
		FROM public.todo_links link JOIN public.todos task ON task.todo_id=link.todo_id AND task.user_id=link.user_id
		JOIN public.pages page ON page.page_id=link.page_id AND page.user_id=link.user_id
		WHERE link.user_id=$1 AND link.page_id=ANY($2::bigint[]) AND link.is_deleted=FALSE AND task.is_deleted=FALSE AND page.is_deleted=FALSE
		ORDER BY link.page_id, link.position, task.todo_id
	`, userID, pageIDs)
	if err != nil {
		return nil, fmt.Errorf("query linked todos for search: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var pageID int64
		var item models.LinkedTodo
		if err := rows.Scan(&pageID, &item.TodoID, &item.Title); err != nil {
			return nil, fmt.Errorf("scan linked todo search result: %w", err)
		}
		item.Path = fmt.Sprintf("/todos/%d", item.TodoID)
		result[pageID] = append(result[pageID], item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate linked todos for search: %w", err)
	}
	for _, pageID := range pageIDs {
		if result[pageID] == nil {
			result[pageID] = []models.LinkedTodo{}
		}
	}
	return result, nil
}

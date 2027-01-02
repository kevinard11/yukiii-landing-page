package repository

import (
	"context"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DashboardRepository membaca ringkasan tanpa isi lengkap Pages atau relasi lintas fitur.
type DashboardRepository struct{ db *pgxpool.Pool }

func NewDashboardRepository(db *pgxpool.Pool) *DashboardRepository {
	return &DashboardRepository{db: db}
}

func (r *DashboardRepository) Summary(ctx context.Context, actorID int64) (models.DashboardSummary, error) {
	result := models.DashboardSummary{Todos: []models.Todo{}, Pages: []models.DashboardPage{}}
	owner, scopeArgs := ownerPredicate(ctx, "user_id", 1, 2)
	args := append([]any{actorID}, scopeArgs...)
	// Filter cakupan yang sama dipakai kedua daftar sebelum memilih baris terbaru.
	todos, err := r.db.Query(ctx, `SELECT todo_id,title,status,due_at FROM public.todos WHERE `+owner+`
		AND NOT is_deleted AND status <> 'done' AND due_at <= now()+interval '7 days'
		ORDER BY due_at,todo_id LIMIT 100`, args...)
	if err != nil {
		return result, err
	}
	defer todos.Close()
	for todos.Next() {
		var todo models.Todo
		if err := todos.Scan(&todo.TodoID, &todo.Title, &todo.Status, &todo.DueAt); err != nil {
			return result, err
		}
		result.Todos = append(result.Todos, todo)
	}
	if err := todos.Err(); err != nil {
		return result, err
	}
	todos.Close()
	pages, err := r.db.Query(ctx, `SELECT page_id,title,updated_at FROM public.pages WHERE `+owner+`
		AND NOT is_deleted ORDER BY updated_at DESC,page_id DESC LIMIT 5`, args...)
	if err != nil {
		return result, err
	}
	defer pages.Close()
	for pages.Next() {
		var page models.DashboardPage
		if err := pages.Scan(&page.PageID, &page.Title, &page.UpdatedAt); err != nil {
			return result, err
		}
		result.Pages = append(result.Pages, page)
	}
	if err := pages.Err(); err != nil {
		return result, err
	}
	pages.Close()
	result.Workspace, err = workspaceItems(ctx, r.db, actorID, "")
	return result, err
}

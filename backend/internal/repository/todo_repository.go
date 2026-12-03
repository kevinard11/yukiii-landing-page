package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TodoRepository membaca dan mengubah data task di PostgreSQL.
type TodoRepository struct {
	db *pgxpool.Pool
}

// NewTodoRepository membuat todo repository dan menyiapkan dependency yang dibutuhkan.
func NewTodoRepository(db *pgxpool.Pool) *TodoRepository {
	return &TodoRepository{db: db}
}

// CreateTodo Memvalidasi input dan aturan hierarki task, lalu menyimpan task beserta tautannya.
func (r *TodoRepository) CreateTodo(ctx context.Context, todo models.Todo, position *int64, links []models.TodoLinkInput) (models.Todo, error) {
	// Mulai transaksi agar perubahan terkait dapat di-commit bersama atau di-rollback bersama.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return models.Todo{}, fmt.Errorf("begin create todo: %w", err)
	}
	// Rollback membersihkan transaksi bila fungsi keluar sebelum commit; setelah commit tidak ada perubahan lagi.
	defer tx.Rollback(ctx)
	if err := lockTodoUser(ctx, tx, todo.UserID); err != nil {
		return models.Todo{}, err
	}
	if todo.ParentTodoID != nil {
		var parentIsSubtask bool
		if err := tx.QueryRow(ctx, `SELECT parent_todo_id IS NOT NULL FROM public.todos WHERE user_id=$1 AND todo_id=$2 AND is_deleted=FALSE FOR UPDATE`, todo.UserID, *todo.ParentTodoID).Scan(&parentIsSubtask); errors.Is(err, pgx.ErrNoRows) {
			return models.Todo{}, fmt.Errorf("%w: parent id %d", models.ErrTodoNotFound, *todo.ParentTodoID)
		} else if err != nil {
			return models.Todo{}, fmt.Errorf("validate todo parent: %w", err)
		}
		if parentIsSubtask {
			return models.Todo{}, models.ErrTodoDepthExceeded
		}
		if _, err := tx.Exec(ctx, `
			WITH RECURSIVE ancestors AS (
				SELECT todo_id, parent_todo_id FROM public.todos WHERE user_id=$1 AND todo_id=$2 AND is_deleted=FALSE
				UNION ALL
				SELECT parent.todo_id, parent.parent_todo_id FROM public.todos parent
				JOIN ancestors child ON parent.todo_id=child.parent_todo_id
				WHERE parent.user_id=$1 AND parent.is_deleted=FALSE
			)
			UPDATE public.todos SET status='in_progress', completed_at=NULL
			WHERE user_id=$1 AND is_deleted=FALSE AND todo_id IN (SELECT todo_id FROM ancestors) AND status='done'
		`, todo.UserID, *todo.ParentTodoID); err != nil {
			return models.Todo{}, fmt.Errorf("reopen completed todo ancestors: %w", err)
		}
	}
	created, err := scanTodo(tx.QueryRow(ctx, `
		INSERT INTO public.todos (
			user_id, parent_todo_id, title, description, status, priority,
			position, start_at, due_at, completed_at
		)
		VALUES (
			$1, $2, $3, $4, $5::varchar(20), $6,
			COALESCE($7::bigint, (
				SELECT COALESCE(MAX(position), 0) + 1024
				FROM public.todos
				WHERE user_id = $1 AND is_deleted = FALSE
				  AND status = $5::varchar(20)
				  AND parent_todo_id IS NOT DISTINCT FROM $2
			)), $8, $9, $10
		)
		RETURNING todo_id, user_id, parent_todo_id, title, description, status,
			priority, position, start_at, due_at, completed_at, created_at, updated_at
	`, todo.UserID, todo.ParentTodoID, todo.Title, todo.Description, string(todo.Status), string(todo.Priority), position, todo.StartAt, todo.DueAt, todo.CompletedAt))
	if err != nil {
		return models.Todo{}, fmt.Errorf("insert todo: %w", err)
	}
	if err := replaceTodoLinks(ctx, tx, todo.UserID, created.TodoID, links); err != nil {
		return models.Todo{}, err
	}
	linkMap, err := getTodoLinks(ctx, tx, todo.UserID, []int64{created.TodoID})
	if err != nil {
		return models.Todo{}, err
	}
	created.Links = linkMap[created.TodoID]
	// Commit menerapkan seluruh perubahan transaksi sebagai satu unit.
	if err := tx.Commit(ctx); err != nil {
		return models.Todo{}, fmt.Errorf("commit create todo: %w", err)
	}
	return created, nil
}

// ListTodos Mengambil task milik user berdasarkan filter dan pagination.
func (r *TodoRepository) ListTodos(ctx context.Context, userID int64, filter models.TodoListFilter) ([]models.Todo, int64, error) {
	var status, priority any
	if filter.Status != nil {
		status = string(*filter.Status)
	}
	if filter.Priority != nil {
		priority = string(*filter.Priority)
	}
	owner, scopeArgs := ownerPredicate(ctx, "user_id", 1, 8)
	filters := owner + `
		AND is_deleted = FALSE
		AND ($2::text IS NULL OR status = $2)
		AND ($3::text IS NULL OR priority = $3)
		AND ($4::bigint IS NULL OR parent_todo_id = $4)
		AND ($5::timestamptz IS NULL OR due_at >= $5)
		AND ($6::timestamptz IS NULL OR due_at <= $6)
		AND ($7 = '' OR title ILIKE '%' || $7 || '%' OR description ILIKE '%' || $7 || '%')
	`
	args := append([]any{userID, status, priority, filter.ParentTodoID, filter.DueAfter, filter.DueBefore, filter.Search}, scopeArgs...)
	var total int64
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM public.todos WHERE "+filters,
		args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count todos: %w", err)
	}

	rows, err := r.db.Query(ctx, `
		SELECT todo_id, user_id, parent_todo_id, title, description, status,
			priority, position, start_at, due_at, completed_at, created_at, updated_at
		FROM public.todos
		WHERE `+filters+`
		ORDER BY CASE status
			WHEN 'todo' THEN 1
			WHEN 'in_progress' THEN 2
			WHEN 'blocked' THEN 3
			WHEN 'done' THEN 4
			ELSE 5
		END, position, todo_id
		LIMIT `+pageParameters(len(args)), append(args, filter.Limit, filter.Offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("query todos: %w", err)
	}
	// Tutup hasil query agar cursor dan koneksi database dapat digunakan kembali.
	defer rows.Close()

	todos := make([]models.Todo, 0)
	for rows.Next() {
		todo, err := scanTodo(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan todo: %w", err)
		}
		todos = append(todos, todo)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate todos: %w", err)
	}
	rows.Close()
	ids := make([]int64, len(todos))
	for i := range todos {
		ids[i] = todos[i].TodoID
	}
	linkMap, err := getTodoLinks(ctx, r.db, userID, ids)
	if err != nil {
		return nil, 0, err
	}
	for i := range todos {
		todos[i].Links = linkMap[todos[i].TodoID]
	}
	return todos, total, nil
}

// GetTodoByID Mengambil task berdasarkan ID yang dimiliki user.
func (r *TodoRepository) GetTodoByID(ctx context.Context, userID, todoID int64) (models.Todo, error) {
	todo, err := scanTodo(r.db.QueryRow(ctx, `
		SELECT todo_id, user_id, parent_todo_id, title, description, status,
			priority, position, start_at, due_at, completed_at, created_at, updated_at
		FROM public.todos
		WHERE todo_id = $1 AND user_id = $2 AND is_deleted = FALSE
	`, todoID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Todo{}, fmt.Errorf("%w: id %d", models.ErrTodoNotFound, todoID)
	}
	if err != nil {
		return models.Todo{}, fmt.Errorf("query todo by owner: %w", err)
	}
	linkMap, err := getTodoLinks(ctx, r.db, userID, []int64{todoID})
	if err != nil {
		return models.Todo{}, err
	}
	todo.Links = linkMap[todoID]
	return todo, nil
}

// GetTodoDescendants Mengambil seluruh turunan task untuk menyusun struktur hierarki.
func (r *TodoRepository) GetTodoDescendants(ctx context.Context, userID, todoID int64) ([]models.TodoDescendant, error) {
	rows, err := r.db.Query(ctx, `
		WITH RECURSIVE descendants AS (
			SELECT task.todo_id, task.user_id, task.parent_todo_id, task.title, task.description,
				task.status, task.priority, task.position, task.start_at, task.due_at,
				task.completed_at, task.created_at, task.updated_at, 1 AS depth,
				ARRAY[task.todo_id]::bigint[] AS path
			FROM public.todos task WHERE task.user_id=$1 AND task.parent_todo_id=$2 AND task.is_deleted=FALSE
			UNION ALL
			SELECT child.todo_id, child.user_id, child.parent_todo_id, child.title, child.description,
				child.status, child.priority, child.position, child.start_at, child.due_at,
				child.completed_at, child.created_at, child.updated_at, parent.depth+1,
				parent.path || child.todo_id
			FROM public.todos child JOIN descendants parent
				ON child.user_id=$1 AND child.parent_todo_id=parent.todo_id
			WHERE child.is_deleted=FALSE AND NOT child.todo_id=ANY(parent.path)
		)
		SELECT todo_id, user_id, parent_todo_id, title, description, status, priority,
			position, start_at, due_at, completed_at, created_at, updated_at, depth
		FROM descendants ORDER BY depth, parent_todo_id, position, todo_id
	`, userID, todoID)
	if err != nil {
		return nil, fmt.Errorf("query subtasks: %w", err)
	}
	// Tutup hasil query agar cursor dan koneksi database dapat digunakan kembali.
	defer rows.Close()

	subtasks := make([]models.TodoDescendant, 0)
	for rows.Next() {
		var depth int
		var todo models.Todo
		var status, priority string
		err := rows.Scan(&todo.TodoID, &todo.UserID, &todo.ParentTodoID, &todo.Title, &todo.Description,
			&status, &priority, &todo.Position, &todo.StartAt, &todo.DueAt, &todo.CompletedAt,
			&todo.CreatedAt, &todo.UpdatedAt, &depth)
		if err != nil {
			return nil, fmt.Errorf("scan subtask: %w", err)
		}
		todo.Status, todo.Priority = models.TodoStatus(status), models.TodoPriority(priority)
		subtasks = append(subtasks, models.TodoDescendant{Todo: todo, Depth: depth})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subtasks: %w", err)
	}
	rows.Close()
	ids := make([]int64, len(subtasks))
	for i := range subtasks {
		ids[i] = subtasks[i].TodoID
	}
	linkMap, err := getTodoLinks(ctx, r.db, userID, ids)
	if err != nil {
		return nil, err
	}
	for i := range subtasks {
		subtasks[i].Links = linkMap[subtasks[i].TodoID]
	}
	return subtasks, nil
}

// UpdateTodo Memvalidasi perubahan dan tautan task, lalu menyimpan pembaruan.
func (r *TodoRepository) UpdateTodo(ctx context.Context, userID, todoID int64, changes models.TodoChanges) (models.Todo, int64, error) {
	// Mulai transaksi agar perubahan terkait dapat di-commit bersama atau di-rollback bersama.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return models.Todo{}, 0, fmt.Errorf("begin update todo: %w", err)
	}
	// Rollback membersihkan transaksi bila fungsi keluar sebelum commit; setelah commit tidak ada perubahan lagi.
	defer tx.Rollback(ctx)
	if err := lockTodoUser(ctx, tx, userID); err != nil {
		return models.Todo{}, 0, err
	}
	current, err := scanTodo(tx.QueryRow(ctx, `SELECT todo_id, user_id, parent_todo_id, title, description, status,
		priority, position, start_at, due_at, completed_at, created_at, updated_at
		FROM public.todos WHERE user_id=$1 AND todo_id=$2 AND is_deleted=FALSE FOR UPDATE`, userID, todoID))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Todo{}, 0, fmt.Errorf("%w: id %d", models.ErrTodoNotFound, todoID)
	}
	if err != nil {
		return models.Todo{}, 0, fmt.Errorf("load todo for update: %w", err)
	}
	parentID := current.ParentTodoID
	if changes.ParentTodoSet {
		parentID = changes.ParentTodoID
	}
	if parentID != nil {
		if *parentID == todoID {
			return models.Todo{}, 0, models.ErrTodoCycle
		}
		var parentIsSubtask bool
		if err := tx.QueryRow(ctx, `SELECT parent_todo_id IS NOT NULL FROM public.todos WHERE user_id=$1 AND todo_id=$2 AND is_deleted=FALSE FOR UPDATE`, userID, *parentID).Scan(&parentIsSubtask); errors.Is(err, pgx.ErrNoRows) {
			return models.Todo{}, 0, fmt.Errorf("%w: parent id %d", models.ErrTodoNotFound, *parentID)
		} else if err != nil {
			return models.Todo{}, 0, fmt.Errorf("validate parent todo: %w", err)
		}
		if parentIsSubtask {
			return models.Todo{}, 0, models.ErrTodoDepthExceeded
		}
		if changes.ParentTodoSet && !sameTodoID(parentID, current.ParentTodoID) {
			var hasChildren bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.todos WHERE user_id=$1 AND parent_todo_id=$2 AND is_deleted=FALSE)`, userID, todoID).Scan(&hasChildren); err != nil {
				return models.Todo{}, 0, fmt.Errorf("check existing todo subtasks: %w", err)
			}
			if hasChildren {
				return models.Todo{}, 0, models.ErrTodoDepthExceeded
			}
		}
		var cycle bool
		if err := tx.QueryRow(ctx, `WITH RECURSIVE ancestors(todo_id,parent_todo_id,path) AS (
			SELECT todo_id,parent_todo_id,ARRAY[todo_id]::bigint[] FROM public.todos WHERE user_id=$1 AND todo_id=$2 AND is_deleted=FALSE
			UNION ALL SELECT p.todo_id,p.parent_todo_id,a.path || p.todo_id FROM public.todos p
			JOIN ancestors a ON p.todo_id=a.parent_todo_id WHERE p.user_id=$1 AND p.is_deleted=FALSE AND NOT p.todo_id=ANY(a.path)
		) SELECT EXISTS(SELECT 1 FROM ancestors WHERE todo_id=$3)`, userID, *parentID, todoID).Scan(&cycle); err != nil {
			return models.Todo{}, 0, fmt.Errorf("check todo hierarchy cycle: %w", err)
		}
		if cycle {
			return models.Todo{}, 0, models.ErrTodoCycle
		}
	}
	newStatus := current.Status
	if changes.Status != nil {
		newStatus = *changes.Status
	}
	newStartAt, newDueAt := current.StartAt, current.DueAt
	if changes.StartAtSet {
		newStartAt = changes.StartAt
	}
	if changes.DueAtSet {
		newDueAt = changes.DueAt
	}
	if newStartAt != nil && newDueAt != nil && newDueAt.Before(*newStartAt) {
		return models.Todo{}, 0, models.ErrTodoDatesInvalid
	}
	if newStatus == models.TodoStatusDone {
		var openCount int64
		if err := tx.QueryRow(ctx, `WITH RECURSIVE descendants AS (
			SELECT todo_id,parent_todo_id,status FROM public.todos WHERE user_id=$1 AND parent_todo_id=$2 AND is_deleted=FALSE
			UNION ALL SELECT child.todo_id,child.parent_todo_id,child.status FROM public.todos child
			JOIN descendants parent ON child.user_id=$1 AND child.parent_todo_id=parent.todo_id AND child.is_deleted=FALSE
		) SELECT COUNT(*) FROM descendants WHERE status <> 'done'`, userID, todoID).Scan(&openCount); err != nil {
			return models.Todo{}, 0, fmt.Errorf("count open todo descendants: %w", err)
		}
		if openCount > 0 {
			return models.Todo{}, openCount, nil
		}
	}
	todo, err := scanTodo(tx.QueryRow(ctx, `
		UPDATE public.todos AS task
		SET title = COALESCE($3, task.title),
			description = COALESCE($4, task.description),
			status = COALESCE($5, task.status),
			priority = COALESCE($6, task.priority),
			position = COALESCE($7::bigint, CASE
				WHEN COALESCE($5, task.status) IS DISTINCT FROM task.status
					OR ($12 AND $13 IS DISTINCT FROM task.parent_todo_id)
				THEN (
					SELECT COALESCE(MAX(destination.position), 0) + 1024
					FROM public.todos destination
					WHERE destination.user_id = task.user_id AND destination.is_deleted = FALSE
					  AND destination.status = COALESCE($5, task.status)
					  AND destination.parent_todo_id IS NOT DISTINCT FROM
						CASE WHEN $12 THEN $13 ELSE task.parent_todo_id END
					  AND destination.todo_id <> task.todo_id
				)
				ELSE task.position
			END),
			start_at = CASE WHEN $8 THEN $9 ELSE task.start_at END,
			due_at = CASE WHEN $10 THEN $11 ELSE task.due_at END,
			parent_todo_id = CASE WHEN $12 THEN $13 ELSE task.parent_todo_id END,
			completed_at = CASE
				WHEN COALESCE($5, task.status) = 'done'
				THEN COALESCE(task.completed_at, CURRENT_TIMESTAMP)
				ELSE NULL
			END
		WHERE task.todo_id = $2 AND task.user_id = $1 AND task.is_deleted = FALSE
		RETURNING task.todo_id, task.user_id, task.parent_todo_id,
			task.title, task.description, task.status, task.priority,
			task.position, task.start_at, task.due_at, task.completed_at,
			task.created_at, task.updated_at
	`, userID, todoID, changes.Title, changes.Description, todoStatusValue(changes.Status), todoPriorityValue(changes.Priority), changes.Position,
		changes.StartAtSet, changes.StartAt, changes.DueAtSet, changes.DueAt, changes.ParentTodoSet, changes.ParentTodoID))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Todo{}, 0, fmt.Errorf("%w: id %d", models.ErrTodoNotFound, todoID)
	}
	if err != nil {
		return models.Todo{}, 0, fmt.Errorf("update todo: %w", err)
	}
	if todo.Status != models.TodoStatusDone && todo.ParentTodoID != nil {
		if _, err := tx.Exec(ctx, `WITH RECURSIVE ancestors AS (
			SELECT todo_id,parent_todo_id FROM public.todos WHERE user_id=$1 AND todo_id=$2 AND is_deleted=FALSE
			UNION ALL SELECT p.todo_id,p.parent_todo_id FROM public.todos p JOIN ancestors a ON p.todo_id=a.parent_todo_id WHERE p.user_id=$1 AND p.is_deleted=FALSE
		) UPDATE public.todos SET status='in_progress',completed_at=NULL WHERE user_id=$1 AND is_deleted=FALSE AND todo_id IN (SELECT todo_id FROM ancestors) AND status='done'`, userID, *todo.ParentTodoID); err != nil {
			return models.Todo{}, 0, fmt.Errorf("reopen todo ancestors: %w", err)
		}
	}
	if changes.LinksSet {
		if err := replaceTodoLinks(ctx, tx, userID, todoID, changes.Links); err != nil {
			return models.Todo{}, 0, err
		}
	}
	linkMap, err := getTodoLinks(ctx, tx, userID, []int64{todoID})
	if err != nil {
		return models.Todo{}, 0, err
	}
	todo.Links = linkMap[todoID]
	// Commit menerapkan seluruh perubahan transaksi sebagai satu unit.
	if err := tx.Commit(ctx); err != nil {
		return models.Todo{}, 0, fmt.Errorf("commit update todo: %w", err)
	}
	return todo, 0, nil
}

// todoLinkQueryer menyimpan state yang dibutuhkan fitur task tautan queryer.
type todoLinkQueryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

// replaceTodoLinks Mengganti relasi tautan task di dalam transaksi database.
func replaceTodoLinks(ctx context.Context, tx pgx.Tx, userID, todoID int64, links []models.TodoLinkInput) error {
	if _, err := tx.Exec(ctx, `UPDATE public.todo_links SET is_deleted=TRUE WHERE user_id=$1 AND todo_id=$2 AND is_deleted=FALSE`, userID, todoID); err != nil {
		return fmt.Errorf("replace todo links: soft delete old links: %w", err)
	}
	for position, link := range links {
		if link.PageID != nil {
			var exists bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.pages WHERE user_id=$1 AND page_id=$2 AND is_deleted=FALSE)`, userID, *link.PageID).Scan(&exists); err != nil {
				return fmt.Errorf("check referenced page %d: %w", *link.PageID, err)
			}
			if !exists {
				return fmt.Errorf("%w: id %d", models.ErrPageLinkNotFound, *link.PageID)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO public.todo_links (user_id, todo_id, page_id, position)
				VALUES ($1, $2, $3, $4)
			`, userID, todoID, *link.PageID, position); err != nil {
				return fmt.Errorf("insert todo page link: %w", err)
			}
			continue
		}
		url := strings.TrimSpace(link.URL)
		var title any
		if strings.TrimSpace(link.Title) != "" {
			title = strings.TrimSpace(link.Title)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.todo_links (user_id, todo_id, url, title, position)
			VALUES ($1, $2, $3, $4, $5)
		`, userID, todoID, url, title, position); err != nil {
			return fmt.Errorf("insert todo URL link: %w", err)
		}
	}
	return nil
}

// getTodoLinks Mengambil tautan halaman dan URL yang terhubung ke kumpulan task.
func getTodoLinks(ctx context.Context, queryer todoLinkQueryer, userID int64, todoIDs []int64) (map[int64][]models.TodoLink, error) {
	linksByTodo := make(map[int64][]models.TodoLink, len(todoIDs))
	if len(todoIDs) == 0 {
		return linksByTodo, nil
	}
	actorID := models.RequestAccessScope(ctx).ActorID
	if actorID == 0 {
		actorID = userID
	}
	owner, scopeArgs := relatedOwnerPredicate(ctx, "pages", "p.user_id", 1, 4)
	rows, err := queryer.Query(ctx, `
		SELECT l.todo_id, l.todo_link_id,
		       CASE WHEN l.page_id IS NOT NULL THEN 'page' ELSE 'url' END,
		       l.page_id, l.url,
		       COALESCE(p.title, l.title, ''),
		       CASE WHEN l.page_id IS NOT NULL THEN '/pages/' || l.page_id::text ELSE '' END,
		       l.position
		FROM public.todo_links l
		LEFT JOIN public.pages p ON p.page_id = l.page_id AND p.user_id = l.user_id
		WHERE l.todo_id = ANY($2::bigint[]) AND l.is_deleted=FALSE AND $3::bigint > 0
		  AND (l.page_id IS NULL OR (p.is_deleted=FALSE AND `+owner+`)) AND $1::bigint > 0
		ORDER BY l.todo_id, l.position, l.todo_link_id
	`, append([]any{actorID, todoIDs, userID}, scopeArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("query todo links: %w", err)
	}
	// Tutup hasil query agar cursor dan koneksi database dapat digunakan kembali.
	defer rows.Close()
	for rows.Next() {
		var todoID int64
		var link models.TodoLink
		if err := rows.Scan(&todoID, &link.TodoLinkID, &link.Type, &link.PageID, &link.URL, &link.Title, &link.Path, &link.Position); err != nil {
			return nil, fmt.Errorf("scan todo link: %w", err)
		}
		linksByTodo[todoID] = append(linksByTodo[todoID], link)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate todo links: %w", err)
	}
	for _, todoID := range todoIDs {
		if linksByTodo[todoID] == nil {
			linksByTodo[todoID] = []models.TodoLink{}
		}
	}
	return linksByTodo, nil
}

// DeleteTodo menghapus task di PostgreSQL.
func (r *TodoRepository) DeleteTodo(ctx context.Context, userID, todoID int64) error {
	// Mulai transaksi agar perubahan terkait dapat di-commit bersama atau di-rollback bersama.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete todo: %w", err)
	}
	// Rollback membersihkan transaksi bila fungsi keluar sebelum commit; setelah commit tidak ada perubahan lagi.
	defer tx.Rollback(ctx)
	if err := lockTodoUser(ctx, tx, userID); err != nil {
		return err
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.todos WHERE todo_id=$1 AND user_id=$2 AND is_deleted=FALSE)`, todoID, userID).Scan(&exists); err != nil {
		return fmt.Errorf("check todo before soft delete: %w", err)
	}
	if !exists {
		return fmt.Errorf("%w: id %d", models.ErrTodoNotFound, todoID)
	}
	_, err = tx.Exec(ctx, `
		WITH RECURSIVE descendants AS (
			SELECT todo_id FROM public.todos WHERE todo_id=$1 AND user_id=$2 AND is_deleted=FALSE
			UNION ALL
			SELECT child.todo_id FROM public.todos child
			JOIN descendants parent ON child.parent_todo_id=parent.todo_id
			WHERE child.user_id=$2 AND child.is_deleted=FALSE
		), marked AS (
			UPDATE public.todos SET is_deleted=TRUE
			WHERE user_id=$2 AND todo_id IN (SELECT todo_id FROM descendants) AND is_deleted=FALSE
			RETURNING todo_id
		)
		UPDATE public.todo_links SET is_deleted=TRUE
		WHERE user_id=$2 AND todo_id IN (SELECT todo_id FROM marked) AND is_deleted=FALSE
	`, todoID, userID)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	// Commit menerapkan seluruh perubahan transaksi sebagai satu unit.
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delete todo: %w", err)
	}
	return nil
}

// todoRowScanner menyimpan state yang dibutuhkan fitur task row scanner.
type todoRowScanner interface {
	Scan(dest ...any) error
}

// scanTodo Memetakan satu baris query ke model task.
func scanTodo(row todoRowScanner) (models.Todo, error) {
	todo := models.Todo{Links: []models.TodoLink{}}
	var status, priority string
	err := row.Scan(
		&todo.TodoID, &todo.UserID, &todo.ParentTodoID, &todo.Title, &todo.Description,
		&status, &priority, &todo.Position, &todo.StartAt, &todo.DueAt, &todo.CompletedAt,
		&todo.CreatedAt, &todo.UpdatedAt,
	)
	todo.Status = models.TodoStatus(status)
	todo.Priority = models.TodoPriority(priority)
	return todo, err
}

// todoStatusValue Mengubah status task opsional menjadi parameter untuk query SQL.
func todoStatusValue(status *models.TodoStatus) any {
	if status == nil {
		return nil
	}
	return string(*status)
}

// todoPriorityValue Mengubah prioritas task opsional menjadi parameter untuk query SQL.
func todoPriorityValue(priority *models.TodoPriority) any {
	if priority == nil {
		return nil
	}
	return string(*priority)
}

// lockTodoUser Mengunci row user agar perubahan posisi task tetap konsisten.
func lockTodoUser(ctx context.Context, tx pgx.Tx, userID int64) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, fmt.Sprintf("kevinside.todos:%d", userID)); err != nil {
		return fmt.Errorf("lock todo hierarchy for user %d: %w", userID, err)
	}
	return nil
}

// sameTodoID Membandingkan dua ID task, termasuk ketika salah satunya kosong.
func sameTodoID(first, second *int64) bool {
	if first == nil || second == nil {
		return first == nil && second == nil
	}
	return *first == *second
}

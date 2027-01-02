package repository

import (
	"context"
	"errors"
	"fmt"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SnippetRepository membaca dan mengubah snippet serta favorit user di PostgreSQL.
type SnippetRepository struct{ db *pgxpool.Pool }

// NewSnippetRepository membuat repository snippet dengan koneksi database aktif.
func NewSnippetRepository(db *pgxpool.Pool) *SnippetRepository {
	return &SnippetRepository{db: db}
}

// ListLanguages mengambil semua bahasa aktif agar katalog dapat digunakan lintas halaman dan user.
func (r *SnippetRepository) ListLanguages(ctx context.Context) ([]models.SnippetLanguageOption, error) {
	rows, err := r.db.Query(ctx, `SELECT language_code, language_name, is_system FROM public.snippet_languages WHERE is_deleted=FALSE ORDER BY lower(language_name), language_code`)
	if err != nil {
		return nil, fmt.Errorf("query snippet languages: %w", err)
	}
	defer rows.Close()
	items := make([]models.SnippetLanguageOption, 0)
	for rows.Next() {
		var item models.SnippetLanguageOption
		if err := rows.Scan(&item.Code, &item.Name, &item.IsSystem); err != nil {
			return nil, fmt.Errorf("scan snippet language: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate snippet languages: %w", err)
	}
	return items, nil
}

// CreateLanguage menyimpan bahasa global; konflik kode atau nama memberi respons konflik ke API.
func (r *SnippetRepository) CreateLanguage(ctx context.Context, userID int64, name, code string) (models.SnippetLanguageOption, error) {
	var item models.SnippetLanguageOption
	err := r.db.QueryRow(ctx, `INSERT INTO public.snippet_languages (language_code, language_name, created_by_user_id) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING RETURNING language_code, language_name, is_system`, code, name, userID).Scan(&item.Code, &item.Name, &item.IsSystem)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.SnippetLanguageOption{}, models.ErrSnippetLanguageExists
	}
	if err != nil {
		return models.SnippetLanguageOption{}, fmt.Errorf("insert snippet language: %w", err)
	}
	return item, nil
}

// LanguageExists memvalidasi bahwa suatu kode masih aktif sebelum dipakai pada snippet.
func (r *SnippetRepository) LanguageExists(ctx context.Context, code string) (bool, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.snippet_languages WHERE language_code=$1 AND is_deleted=FALSE)`, code).Scan(&exists); err != nil {
		return false, fmt.Errorf("check snippet language: %w", err)
	}
	return exists, nil
}

// ListSnippets hanya mengembalikan snippet shared dan private milik user peminta.
func (r *SnippetRepository) ListSnippets(ctx context.Context, userID int64, filter models.SnippetFilter) ([]models.Snippet, int, error) {
	var total int
	owner, scopeArgs := ownerPredicate(ctx, "s.user_id", 1, 6)
	args := append([]any{userID, filter.Query, nullableLanguage(filter.Language), nullableVisibility(filter.Visibility), filter.FavoriteOnly}, scopeArgs...)
	where := `s.is_deleted=FALSE
		AND (` + sharedSnippetPredicate(ctx) + ` OR ` + owner + `)
		AND ($2='' OR strpos(lower(s.title),lower($2))>0 OR strpos(lower(s.description),lower($2))>0
			OR strpos(lower(s.content),lower($2))>0 OR strpos(lower(array_to_string(s.tags,' ')),lower($2))>0)
		AND ($3::text IS NULL OR s.language=$3)
		AND ($4::text IS NULL OR s.visibility=$4)
		AND (NOT $5 OR EXISTS (SELECT 1 FROM public.snippet_favorites f
			WHERE f.snippet_id=s.snippet_id AND f.user_id=$1 AND f.is_deleted=FALSE))`
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM public.snippets s WHERE `+where,
		args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count visible snippets: %w", err)
	}
	editable, deletable, accessArgs := snippetActions(ctx, len(args)+1)
	rowArgs := append(append([]any{}, args...), accessArgs...)
	rows, err := r.db.Query(ctx, `
		SELECT s.snippet_id, s.visibility, s.language, s.title, s.description, s.content, s.tags,
		       EXISTS (SELECT 1 FROM public.snippet_favorites f
		               WHERE f.snippet_id=s.snippet_id AND f.user_id=$1 AND f.is_deleted=FALSE),
		       `+editable+`, `+deletable+`, s.created_at, s.updated_at
		FROM public.snippets s
		WHERE `+where+`
		ORDER BY EXISTS (SELECT 1 FROM public.snippet_favorites f
		                 WHERE f.snippet_id=s.snippet_id AND f.user_id=$1 AND f.is_deleted=FALSE) DESC,
		         s.updated_at DESC, s.snippet_id DESC
		LIMIT `+pageParameters(len(rowArgs)), append(rowArgs, filter.Limit, filter.Offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("query visible snippets: %w", err)
	}
	defer rows.Close()
	items := make([]models.Snippet, 0)
	for rows.Next() {
		item, err := scanSnippet(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan snippet: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate snippets: %w", err)
	}
	return items, total, nil
}

// GetSnippetByID mengambil snippet yang boleh dilihat user, termasuk snippet bawaan bersama.
func (r *SnippetRepository) GetSnippetByID(ctx context.Context, userID, snippetID int64) (models.Snippet, error) {
	owner, scopeArgs := ownerPredicate(ctx, "s.user_id", 1, 3)
	args := append([]any{userID, snippetID}, scopeArgs...)
	editable, deletable, accessArgs := snippetActions(ctx, len(args)+1)
	item, err := scanSnippet(r.db.QueryRow(ctx, `
		SELECT s.snippet_id, s.visibility, s.language, s.title, s.description, s.content, s.tags,
		       EXISTS (SELECT 1 FROM public.snippet_favorites f
		               WHERE f.snippet_id=s.snippet_id AND f.user_id=$1 AND f.is_deleted=FALSE),
		       `+editable+`, `+deletable+`, s.created_at, s.updated_at
		FROM public.snippets s
		WHERE s.snippet_id=$2 AND s.is_deleted=FALSE
		  AND (`+sharedSnippetPredicate(ctx)+` OR `+owner+`)
	`, append(args, accessArgs...)...))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Snippet{}, models.ErrSnippetNotFound
	}
	if err != nil {
		return models.Snippet{}, fmt.Errorf("query snippet by id: %w", err)
	}
	return item, nil
}

// CreateSnippet membuat snippet pribadi atau bersama milik user.
func (r *SnippetRepository) CreateSnippet(ctx context.Context, userID int64, item models.Snippet) (models.Snippet, error) {
	var snippetID int64
	err := r.db.QueryRow(ctx, `
		INSERT INTO public.snippets (user_id, visibility, language, title, description, content, tags)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING snippet_id
	`, userID, item.Visibility, item.Language, item.Title, item.Description, item.Content, item.Tags).Scan(&snippetID)
	if err != nil {
		return models.Snippet{}, fmt.Errorf("insert snippet: %w", err)
	}
	return r.GetSnippetByID(ctx, userID, snippetID)
}

// UpdateSnippet hanya mengizinkan pemilik mengedit; user lain tetap hanya dapat membaca snippet shared.
func (r *SnippetRepository) UpdateSnippet(ctx context.Context, userID, snippetID int64, input models.UpdateSnippetRequest) (models.Snippet, error) {
	err := r.db.QueryRow(ctx, `
		UPDATE public.snippets s
		SET visibility=CASE WHEN $3::boolean THEN $4 ELSE s.visibility END,
		    language=CASE WHEN $5::boolean THEN $6 ELSE s.language END,
		    title=CASE WHEN $7::boolean THEN $8 ELSE s.title END,
		    description=CASE WHEN $9::boolean THEN $10 ELSE s.description END,
		    content=CASE WHEN $11::boolean THEN $12 ELSE s.content END,
		    tags=CASE WHEN $13::boolean THEN $14::text[] ELSE s.tags END
		WHERE s.snippet_id=$1 AND s.user_id=$2 AND s.is_deleted=FALSE
		RETURNING s.snippet_id
	`, snippetID, userID,
		input.Visibility != nil, input.Visibility,
		input.Language != nil, input.Language,
		input.Title != nil, input.Title,
		input.Description != nil, input.Description,
		input.Content != nil, input.Content,
		input.Tags != nil, dereferenceTags(input.Tags),
	).Scan(&snippetID)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Snippet{}, models.ErrSnippetNotFound
	}
	if err != nil {
		return models.Snippet{}, fmt.Errorf("update owned snippet: %w", err)
	}
	return r.GetSnippetByID(ctx, userID, snippetID)
}

// DeleteSnippet menandai snippet milik user terhapus agar barisnya tetap dapat dipulihkan dari Trash.
func (r *SnippetRepository) DeleteSnippet(ctx context.Context, userID, snippetID int64) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE public.snippets SET is_deleted=TRUE
		WHERE snippet_id=$1 AND user_id=$2 AND is_deleted=FALSE
	`, snippetID, userID)
	if err != nil {
		return fmt.Errorf("soft delete snippet: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrSnippetNotFound
	}
	return nil
}

// ListDeletedSnippets hanya mengambil snippet terhapus milik user peminta.
func (r *SnippetRepository) ListDeletedSnippets(ctx context.Context, userID int64, limit, offset int) ([]models.DeletedSnippet, int, error) {
	owner, scopeArgs := ownerPredicate(ctx, "user_id", 1, 2)
	args := append([]any{userID}, scopeArgs...)
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM public.snippets WHERE `+owner+` AND is_deleted=TRUE`, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count deleted snippets: %w", err)
	}
	rows, err := r.db.Query(ctx, `
		SELECT snippet_id, visibility, language, title, updated_at
		FROM public.snippets WHERE `+owner+` AND is_deleted=TRUE
		ORDER BY updated_at DESC, snippet_id DESC LIMIT `+pageParameters(len(args))+`
	`, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("query deleted snippets: %w", err)
	}
	defer rows.Close()
	items := make([]models.DeletedSnippet, 0)
	for rows.Next() {
		var item models.DeletedSnippet
		var visibility, language string
		if err := rows.Scan(&item.SnippetID, &visibility, &language, &item.Title, &item.DeletedAt); err != nil {
			return nil, 0, fmt.Errorf("scan deleted snippet: %w", err)
		}
		item.Visibility = models.SnippetVisibility(visibility)
		item.Language = models.SnippetLanguage(language)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate deleted snippets: %w", err)
	}
	return items, total, nil
}

// RestoreSnippet hanya memulihkan snippet terhapus kepada pemilik aslinya.
func (r *SnippetRepository) RestoreSnippet(ctx context.Context, userID, snippetID int64) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE public.snippets SET is_deleted=FALSE
		WHERE snippet_id=$1 AND user_id=$2 AND is_deleted=TRUE
	`, snippetID, userID)
	if err != nil {
		return fmt.Errorf("restore snippet: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrSnippetNotFound
	}
	return nil
}

// SetFavorite menambahkan favorit pribadi secara idempoten pada snippet yang dapat diakses.
func (r *SnippetRepository) SetFavorite(ctx context.Context, userID, snippetID int64) error {
	var accessible bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM public.snippets
		 WHERE snippet_id=$1 AND is_deleted=FALSE AND (visibility='shared' OR user_id=$2))
	`, snippetID, userID).Scan(&accessible); err != nil {
		return fmt.Errorf("check snippet visibility for favorite: %w", err)
	}
	if !accessible {
		return models.ErrSnippetNotFound
	}
	_, err := r.db.Exec(ctx, `
		INSERT INTO public.snippet_favorites (user_id,snippet_id)
		VALUES ($1,$2)
		ON CONFLICT (user_id,snippet_id) WHERE is_deleted=FALSE DO NOTHING
	`, userID, snippetID)
	if err != nil {
		return fmt.Errorf("set snippet favorite: %w", err)
	}
	return nil
}

// RemoveFavorite menandai relasi favorit user terhapus tanpa mengubah snippet.
func (r *SnippetRepository) RemoveFavorite(ctx context.Context, userID, snippetID int64) error {
	var accessible bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM public.snippets
		 WHERE snippet_id=$1 AND is_deleted=FALSE AND (visibility='shared' OR user_id=$2))
	`, snippetID, userID).Scan(&accessible); err != nil {
		return fmt.Errorf("check snippet visibility for favorite removal: %w", err)
	}
	if !accessible {
		return models.ErrSnippetNotFound
	}
	if _, err := r.db.Exec(ctx, `
		UPDATE public.snippet_favorites SET is_deleted=TRUE
		WHERE user_id=$1 AND snippet_id=$2 AND is_deleted=FALSE
	`, userID, snippetID); err != nil {
		return fmt.Errorf("remove snippet favorite: %w", err)
	}
	return nil
}

// scanSnippet memetakan hasil query umum ke model API.
func scanSnippet(row rowScanner) (models.Snippet, error) {
	item := models.Snippet{Tags: []string{}}
	var visibility, language string
	err := row.Scan(&item.SnippetID, &visibility, &language, &item.Title, &item.Description,
		&item.Content, &item.Tags, &item.IsFavorite, &item.IsEditable, &item.IsDeletable, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return models.Snippet{}, err
	}
	item.Visibility = models.SnippetVisibility(visibility)
	item.Language = models.SnippetLanguage(language)
	if item.Tags == nil {
		item.Tags = []string{}
	}
	return item, nil
}

// nullableLanguage meneruskan filter bahasa opsional ke query tanpa membuat nilai pengganti.
func nullableLanguage(value *models.SnippetLanguage) any {
	if value == nil {
		return nil
	}
	return string(*value)
}

// nullableVisibility meneruskan filter visibilitas opsional ke query.
func nullableVisibility(value *models.SnippetVisibility) any {
	if value == nil {
		return nil
	}
	return string(*value)
}

// dereferenceTags menyediakan slice kosong saat PATCH tidak mengubah daftar tag.
func dereferenceTags(value *[]string) []string {
	if value == nil {
		return []string{}
	}
	return *value
}

// sharedSnippetPredicate mempertahankan publikasi snippet sesuai izin eksplisit role.
func canReadSharedSnippets(ctx context.Context) bool {
	for _, permission := range models.RequestAccessScope(ctx).Permissions {
		if permission.Feature == "snippets" && permission.Action == "read_shared" {
			return true
		}
	}
	return false
}

func sharedSnippetPredicate(ctx context.Context) string {
	if canReadSharedSnippets(ctx) {
		return "s.visibility='shared'"
	}
	return "(s.visibility='shared' AND s.user_id IS NULL)"
}

// snippetActions membuat indikator UI dari kebijakan edit dan hapus yang dapat memiliki cakupan berbeda.
func snippetActions(ctx context.Context, nextArg int) (string, string, []any) {
	scope := models.RequestAccessScope(ctx)
	if scope.Feature == "" {
		const own = "COALESCE(s.user_id=$1,FALSE)"
		return own, own, nil
	}
	actions := map[string]string{"edit": "FALSE", "delete": "FALSE"}
	var args []any
	for _, permission := range scope.Permissions {
		if _, tracked := actions[permission.Action]; !tracked || permission.Feature != "snippets" {
			continue
		}
		scope.Permission = permission
		clause, extra := ownerPredicate(models.WithAccessScope(ctx, scope), "s.user_id", 1, nextArg+len(args))
		actions[permission.Action] = "COALESCE(s.user_id IS NOT NULL AND (" + clause + "),FALSE)"
		args = append(args, extra...)
	}
	return actions["edit"], actions["delete"], args
}

package repository

import (
	"context"
	"errors"
	"time"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CalendarRepository struct{ pool *pgxpool.Pool }

func NewCalendarRepository(pool *pgxpool.Pool) *CalendarRepository {
	return &CalendarRepository{pool: pool}
}

const calendarColumns = "event_id,user_id,title,description,location,starts_at,ends_at,all_day,color,tags"

func scanCalendarEvent(row pgx.Row) (models.CalendarEvent, error) {
	var e models.CalendarEvent
	err := row.Scan(&e.ID, &e.UserID, &e.Title, &e.Description, &e.Location, &e.StartsAt, &e.EndsAt, &e.AllDay, &e.Color, &e.Tags)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, models.ErrCalendarNotFound
	}
	// Format konsisten untuk tanggal seharian pada server di zona waktu mana pun.
	e.StartsAt, e.EndsAt = e.StartsAt.UTC(), e.EndsAt.UTC()
	return e, err
}

func calendarDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (r *CalendarRepository) Agenda(ctx context.Context, actor int64, from, until time.Time) (models.CalendarAgenda, error) {
	const limit = 500
	result := models.CalendarAgenda{Events: []models.CalendarEvent{}, Tasks: []models.CalendarTask{}}

	// Bandingkan acara seharian sebagai tanggal. Acara berjam memakai waktu absolut.
	scope, args := agendaOwnerPredicate(ctx, "calendar", 5)
	rows, err := r.pool.Query(ctx, `SELECT `+calendarColumns+` FROM public.calendar_events
		WHERE NOT is_deleted AND ((NOT all_day AND starts_at < $2 AND ends_at > $1)
		 OR (all_day AND starts_at < $4 AND ends_at > $3)) AND `+scope+
		` ORDER BY starts_at,event_id LIMIT 501`, append([]any{from, until, calendarDate(from), calendarDate(until), actor}, args...)...)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		event, err := scanCalendarEvent(rows)
		if err != nil {
			rows.Close()
			return result, err
		}
		result.Events = append(result.Events, event)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return result, err
	}
	// Tenggat To-Do memakai izin To-Do sendiri, terlepas dari cakupan izin Kalender.
	scope, args = agendaOwnerPredicate(ctx, "todos", 3)
	rows, err = r.pool.Query(ctx, `SELECT todo_id,title,status,due_at FROM public.todos
		WHERE NOT is_deleted AND due_at >= $1 AND due_at < $2 AND `+scope+` ORDER BY due_at,todo_id LIMIT 501`,
		append([]any{from, until, actor}, args...)...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var task models.CalendarTask
		if err := rows.Scan(&task.ID, &task.Title, &task.Status, &task.DueAt); err != nil {
			return result, err
		}
		result.Tasks = append(result.Tasks, task)
	}
	if len(result.Events) > limit {
		result.Events, result.Truncated = result.Events[:limit], true
	}
	if len(result.Tasks) > limit {
		result.Tasks, result.Truncated = result.Tasks[:limit], true
	}
	return result, rows.Err()
}

func (r *CalendarRepository) Create(ctx context.Context, owner int64, e models.CalendarInput) (models.CalendarEvent, error) {
	return scanCalendarEvent(r.pool.QueryRow(ctx, `INSERT INTO public.calendar_events
		(user_id,title,description,location,starts_at,ends_at,all_day,color,tags)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING `+calendarColumns,
		owner, e.Title, e.Description, e.Location, e.StartsAt, e.EndsAt, e.AllDay, e.Color, e.Tags))
}

func (r *CalendarRepository) Update(ctx context.Context, owner, id int64, e models.CalendarInput) (models.CalendarEvent, error) {
	return scanCalendarEvent(r.pool.QueryRow(ctx, `UPDATE public.calendar_events
		SET title=$3,description=$4,location=$5,starts_at=$6,ends_at=$7,all_day=$8,color=$9,tags=$10,updated_at=now()
		WHERE user_id=$1 AND event_id=$2 AND NOT is_deleted RETURNING `+calendarColumns,
		owner, id, e.Title, e.Description, e.Location, e.StartsAt, e.EndsAt, e.AllDay, e.Color, e.Tags))
}

func (r *CalendarRepository) Delete(ctx context.Context, owner, id int64) error {
	result, err := r.pool.Exec(ctx, `UPDATE public.calendar_events SET is_deleted=true, updated_at=now()
		WHERE user_id=$1 AND event_id=$2 AND NOT is_deleted`, owner, id)
	if err == nil && result.RowsAffected() == 0 {
		return models.ErrCalendarNotFound
	}
	return err
}

func (r *CalendarRepository) Attachments(ctx context.Context, owner, id int64) ([]models.CalendarAttachment, error) {
	rows, err := r.pool.Query(ctx, `SELECT a.attachment_id,a.filename,a.content_type,a.size_bytes
		FROM public.calendar_attachments a JOIN public.calendar_events e USING(event_id)
		WHERE e.user_id=$1 AND e.event_id=$2 AND NOT e.is_deleted AND NOT a.is_deleted ORDER BY a.attachment_id`, owner, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.CalendarAttachment{}
	for rows.Next() {
		var a models.CalendarAttachment
		if err := rows.Scan(&a.ID, &a.Filename, &a.ContentType, &a.Size); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *CalendarRepository) Attachment(ctx context.Context, owner, id, attachmentID int64) (models.CalendarAttachment, error) {
	var a models.CalendarAttachment
	err := r.pool.QueryRow(ctx, `SELECT a.object_key,a.filename,a.content_type,a.size_bytes
		FROM public.calendar_attachments a JOIN public.calendar_events e USING(event_id)
		WHERE e.user_id=$1 AND e.event_id=$2 AND a.attachment_id=$3 AND NOT e.is_deleted AND NOT a.is_deleted`,
		owner, id, attachmentID).Scan(&a.ObjectKey, &a.Filename, &a.ContentType, &a.Size)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, models.ErrCalendarNotFound
	}
	a.ID = attachmentID
	return a, err
}

func (r *CalendarRepository) AddAttachment(ctx context.Context, owner, id int64, a models.CalendarAttachment) (models.CalendarAttachment, error) {
	// Kunci acara agar penghapusan dan penambahan metadata tidak melewati satu sama lain.
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return a, err
	}
	defer tx.Rollback(ctx)
	var eventID int64
	err = tx.QueryRow(ctx, `SELECT event_id FROM public.calendar_events WHERE event_id=$2 AND user_id=$1 AND NOT is_deleted FOR UPDATE`, owner, id).Scan(&eventID)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, models.ErrCalendarNotFound
	}
	if err != nil {
		return a, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO public.calendar_attachments (event_id,object_key,filename,content_type,size_bytes)
		VALUES($1,$2,$3,$4,$5) RETURNING attachment_id`, eventID, a.ObjectKey, a.Filename, a.ContentType, a.Size).Scan(&a.ID)
	if err != nil {
		return a, err
	}
	return a, tx.Commit(ctx)
}

func (r *CalendarRepository) DeleteAttachment(ctx context.Context, owner, id, attachmentID int64) error {
	_, err := r.pool.Exec(ctx, `UPDATE public.calendar_attachments a SET is_deleted=true, updated_at=now() FROM public.calendar_events e
		WHERE e.event_id=a.event_id AND e.user_id=$1 AND e.event_id=$2 AND a.attachment_id=$3`, owner, id, attachmentID)
	return err
}

// Widget hanya membaca data yang lolos cakupan widget dan izin fitur asal.
func agendaOwnerPredicate(ctx context.Context, feature string, actor int) (string, []any) {
	permission := models.RequestAccessScope(ctx).Feature
	if permission != "dashboard_calendar" {
		if feature == "calendar" {
			return ownerPredicate(ctx, "user_id", actor, actor+1)
		}
		return relatedOwnerPredicate(ctx, feature, "user_id", actor, actor+1)
	}
	scope, args := ownerPredicate(ctx, "user_id", actor, actor+1)
	source, sourceArgs := relatedOwnerPredicate(ctx, feature, "user_id", actor, actor+1+len(args))
	return scope + " AND " + source, append(args, sourceArgs...)
}

func (r *CalendarRepository) ListTrash(ctx context.Context, actor int64, limit, offset int) (models.DeletedCalendarList, error) {
	result := models.DeletedCalendarList{Items: []models.DeletedCalendarEvent{}}
	scope, args := ownerPredicate(ctx, "user_id", 1, 2)
	filters := append([]any{actor}, args...)
	base := ` FROM public.calendar_events WHERE is_deleted AND ` + scope

	if err := r.pool.QueryRow(ctx, `SELECT count(*)`+base, filters...).Scan(&result.Total); err != nil {
		return result, err
	}
	rows, err := r.pool.Query(ctx, `SELECT event_id,title,updated_at`+base+
		` ORDER BY updated_at DESC,event_id DESC LIMIT `+pageParameters(len(filters)), append(filters, limit, offset)...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var event models.DeletedCalendarEvent
		if err := rows.Scan(&event.ID, &event.Title, &event.DeletedAt); err != nil {
			return result, err
		}
		result.Items = append(result.Items, event)
	}
	return result, rows.Err()
}

func (r *CalendarRepository) Restore(ctx context.Context, owner, id int64) error {
	// Lampiran acara ikut kembali karena penghapusan acara hanya menandai baris induknya.
	result, err := r.pool.Exec(ctx, `UPDATE public.calendar_events SET is_deleted=false,updated_at=now()
		WHERE user_id=$1 AND event_id=$2 AND is_deleted`, owner, id)
	if err == nil && result.RowsAffected() == 0 {
		return models.ErrCalendarNotFound
	}
	return err
}

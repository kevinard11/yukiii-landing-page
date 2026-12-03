package repository

import (
	"context"
	"database/sql"
	"fmt"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AuditLogRepository menulis dan membaca metadata aktivitas dari PostgreSQL.
type AuditLogRepository struct{ db *pgxpool.Pool }

// NewAuditLogRepository membuat repository audit dengan pool database yang sudah tersedia.
func NewAuditLogRepository(db *pgxpool.Pool) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

// Record menambahkan satu event; repository audit tidak menyediakan operasi update atau delete.
func (r *AuditLogRepository) Record(ctx context.Context, event models.AuditEvent) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO public.audit_logs (
			occurred_at, actor_user_id, actor_username, actor_identifier, action,
			http_method, request_path, entity_type, entity_id, source_ip,
			response_status, outcome
		) VALUES ($1,$2,NULLIF($3,''),NULLIF($4,''),$5,$6,$7,NULLIF($8,''),$9,$10,$11,$12)
	`, event.OccurredAt, event.ActorUserID, event.ActorUsername, event.ActorIdentifier,
		event.Action, event.HTTPMethod, event.RequestPath, event.EntityType, event.EntityID,
		event.SourceIP, event.ResponseStatus, event.Outcome)
	if err != nil {
		return fmt.Errorf("insert audit event: %w", err)
	}
	return nil
}

// List mengambil audit terbaru dengan filter yang sudah divalidasi business layer.
func (r *AuditLogRepository) List(ctx context.Context, filter models.AuditLogFilter) (models.AuditLogList, error) {
	scope := models.RequestAccessScope(ctx)
	owner, scopeArgs := ownerPredicate(ctx, "actor_user_id", 8, 9)
	where := `
		($1::bigint IS NULL OR actor_user_id=$1)
		AND ($2='' OR COALESCE(actor_username,'') ILIKE '%' || $2 || '%' OR COALESCE(actor_identifier,'') ILIKE '%' || $2 || '%')
		AND ($3='' OR action=$3)
		AND ($4::integer IS NULL OR response_status=$4)
		AND ($5::timestamptz IS NULL OR occurred_at >= $5)
		AND ($6::timestamptz IS NULL OR occurred_at <= $6)
		AND ($7='' OR source_ip=$7) AND ` + owner
	args := append([]any{filter.UserID, filter.Actor, filter.Action, filter.Status, filter.From, filter.To, filter.SourceIP, scope.ActorID}, scopeArgs...)
	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM public.audit_logs WHERE `+where,
		args...).Scan(&total); err != nil {
		return models.AuditLogList{}, fmt.Errorf("count audit logs: %w", err)
	}
	rows, err := r.db.Query(ctx, `
		SELECT audit_log_id, occurred_at, actor_user_id, COALESCE(actor_username,''),
		       COALESCE(actor_identifier,''), action, http_method, request_path,
		       COALESCE(entity_type,''), entity_id, source_ip, response_status, outcome
		FROM public.audit_logs
		WHERE `+where+`
		ORDER BY occurred_at DESC, audit_log_id DESC
		LIMIT `+pageParameters(len(args)), append(args, filter.Limit, filter.Offset)...)
	if err != nil {
		return models.AuditLogList{}, fmt.Errorf("query audit logs: %w", err)
	}
	defer rows.Close()
	items := make([]models.AuditLog, 0)
	for rows.Next() {
		var item models.AuditLog
		var actorID, entityID sql.NullInt64
		if err := rows.Scan(&item.AuditLogID, &item.OccurredAt, &actorID, &item.ActorUsername,
			&item.ActorIdentifier, &item.Action, &item.HTTPMethod, &item.RequestPath,
			&item.EntityType, &entityID, &item.SourceIP, &item.ResponseStatus, &item.Outcome); err != nil {
			return models.AuditLogList{}, fmt.Errorf("scan audit log: %w", err)
		}
		if actorID.Valid {
			item.ActorUserID = &actorID.Int64
		}
		if entityID.Valid {
			item.EntityID = &entityID.Int64
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return models.AuditLogList{}, fmt.Errorf("iterate audit logs: %w", err)
	}
	return models.AuditLogList{Items: items, Total: total, Limit: filter.Limit, Offset: filter.Offset}, nil
}

package documents

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type Store struct{ DB *pgxpool.Pool }
type Template struct {
	ID   int64  `json:"id"`
	Kind string `json:"kind"`
}
type Draft struct {
	ID         int64           `json:"id"`
	TemplateID int64           `json:"templateId"`
	Title      string          `json:"title"`
	Revision   int64           `json:"revision"`
	Created    time.Time       `json:"created"`
	Updated    time.Time       `json:"updated"`
	State      json.RawMessage `json:"state,omitempty" swaggertype:"object"`
}

func (s Store) Templates(ctx context.Context, uid int64) ([]Template, error) {
	rows, err := s.DB.Query(ctx, "SELECT id,kind FROM document_templates WHERE owner_id=$1 AND NOT is_deleted ORDER BY id DESC", uid)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Template])
}
func (s Store) Add(ctx context.Context, uid int64, t *Template, data []byte) error {
	return s.DB.QueryRow(ctx, "INSERT INTO document_templates(owner_id,kind,source) VALUES($1,$2,$3) RETURNING id", uid, t.Kind, data).Scan(&t.ID)
}
func (s Store) File(ctx context.Context, uid, id int64) ([]byte, error) {
	if id == 0 {
		return invitation, nil
	}
	var data []byte
	// Arsip template masih diperlukan oleh draft lama.
	err := s.DB.QueryRow(ctx, `SELECT source FROM document_templates t WHERE owner_id=$1 AND id=$2 AND
 (NOT is_deleted OR EXISTS(SELECT 1 FROM document_drafts WHERE owner_id=$1 AND template_id=$2 AND NOT is_deleted))`, uid, id).Scan(&data)
	return data, err
}
func (s Store) Remove(ctx context.Context, uid, id int64) error {
	return s.DB.QueryRow(ctx, "UPDATE document_templates SET is_deleted=true WHERE owner_id=$1 AND id=$2 AND NOT is_deleted RETURNING id", uid, id).Scan(&id)
}

const cols = "id,coalesce(template_id,0),title,revision,created_at,updated_at"

func (s Store) List(ctx context.Context, uid int64) ([]Draft, error) {
	rows, err := s.DB.Query(ctx, "SELECT "+cols+",NULL::jsonb FROM document_drafts WHERE owner_id=$1 AND NOT is_deleted ORDER BY updated_at DESC", uid)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Draft])
}
func (s Store) Read(ctx context.Context, uid, id int64) (d Draft, err error) {
	err = s.DB.QueryRow(ctx, "SELECT "+cols+",state FROM document_drafts WHERE owner_id=$1 AND id=$2 AND NOT is_deleted", uid, id).Scan(&d.ID, &d.TemplateID, &d.Title, &d.Revision, &d.Created, &d.Updated, &d.State)
	return
}
func (s Store) Save(ctx context.Context, uid int64, d *Draft) error {
	const result = " RETURNING id,revision,created_at,updated_at"
	var row pgx.Row
	if d.ID == 0 {
		row = s.DB.QueryRow(ctx, `INSERT INTO document_drafts(owner_id,template_id,title,state)
 SELECT $1,NULLIF($2::bigint,0),$3,$4 WHERE $2=0 OR EXISTS(SELECT 1 FROM document_templates WHERE owner_id=$1 AND id=$2 AND NOT is_deleted)`+result, uid, d.TemplateID, d.Title, d.State)
	} else {
		row = s.DB.QueryRow(ctx, `UPDATE document_drafts SET title=$1,state=$2,revision=revision+1,updated_at=now()
 WHERE owner_id=$3 AND id=$4 AND revision=$5 AND NOT is_deleted AND coalesce(template_id,0)=$6`+result, d.Title, d.State, uid, d.ID, d.Revision, d.TemplateID)
	}
	return row.Scan(&d.ID, &d.Revision, &d.Created, &d.Updated)
}
func (s Store) Delete(ctx context.Context, uid, id, revision int64) error {
	return s.DB.QueryRow(ctx, "UPDATE document_drafts SET is_deleted=true WHERE owner_id=$1 AND id=$2 AND revision=$3 AND NOT is_deleted RETURNING id", uid, id, revision).Scan(&id)
}

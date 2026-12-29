package exams

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image/png"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Actor struct {
	ID    int64
	Name  string
	Admin bool
}
type Service struct{ DB *pgxpool.Pool }

func (s Service) Execute(ctx context.Context, a Actor, action string, body json.RawMessage) (any, error) {
	var result any
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var err error
		switch action {
		case "home":
			result, err = home(ctx, tx, a)
		case "start", "run", "save", "submit", "grade":
			var d Run
			if json.Unmarshal(body, &d) != nil || d.ID < 1 {
				return ErrInvalid
			}
			result, err = attempt(ctx, tx, a, action, d)
		default:
			if !a.Admin {
				return ErrDenied
			}
			result, err = manage(ctx, tx, action, body)
		}
		return err
	})
	return result, err
}

func manage(ctx context.Context, tx pgx.Tx, action string, body json.RawMessage) (any, error) {
	switch action {
	case "assign":
		var d struct {
			User int64
			Exam int64
			On   *bool
		}
		if json.Unmarshal(body, &d) != nil || d.On == nil {
			return nil, ErrInvalid
		}
		query := `DELETE FROM exam_assignments WHERE user_id=$1 AND exam=$2`
		if *d.On {
			query = `INSERT INTO exam_assignments(user_id,exam)
 SELECT u.user_id,e.id FROM public."user" u JOIN public."role" r USING(role_id)
 CROSS JOIN exams e WHERE u.user_id=$1 AND e.id=$2 AND u.is_active AND NOT u.is_deleted
 AND r.role_name!='admin' AND NOT r.is_deleted ON CONFLICT DO NOTHING`
		}
		tag, err := tx.Exec(ctx, query, d.User, d.Exam)
		if err == nil && tag.RowsAffected() == 0 {
			return nil, ErrInvalid
		}
		return true, err
	case "exam":
		var c Config
		if json.Unmarshal(body, &c) != nil || !c.valid() {
			return nil, ErrInvalid
		}
		var count, active int
		err := tx.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE (body->>'active')::boolean) FROM exam_questions WHERE id=ANY($1)`, c.IDs).Scan(&count, &active)
		if err != nil {
			return nil, err
		}
		if count != len(c.IDs) || active == 0 {
			return nil, ErrEmpty
		}
		id := c.ID
		c.ID = 0
		c.Size = 0
		if id == 0 {
			err = tx.QueryRow(ctx, "INSERT INTO exams(config) VALUES($1) RETURNING id", c).Scan(&id)
		} else {
			err = tx.QueryRow(ctx, "UPDATE exams SET config=$1 WHERE id=$2 RETURNING id", c, id).Scan(&id)
		}
		return id, err
	case "image":
		data, err := DecodeDiagram(body)
		if err != nil {
			return nil, err
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(data))
		_, err = tx.Exec(ctx, "INSERT INTO exam_images VALUES($1,$2) ON CONFLICT DO NOTHING", digest, data)
		return digest, err
	case "question", "import":
		var bank []Question
		if action == "question" {
			var q Question
			if json.Unmarshal(body, &q) != nil {
				return nil, ErrInvalid
			}
			if q.ID == "" {
				q.ID = "Q-" + uuid.NewString()
			}
			bank = []Question{q}
		} else if json.Unmarshal(body, &bank) != nil || len(bank) == 0 || len(bank) > 500 {
			return nil, ErrInvalid
		}
		added := int64(0)
		for _, q := range bank {
			q.Needed = 0
			if !q.valid() {
				return nil, ErrInvalid
			}
			for _, digest := range q.Images {
				var exists bool
				if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM exam_images WHERE digest=$1)", digest).Scan(&exists); err != nil {
					return nil, err
				}
				if !exists {
					return nil, ErrInvalid
				}
			}
			query := "INSERT INTO exam_questions VALUES($1,$2) ON CONFLICT DO NOTHING"
			if action == "question" {
				query = "INSERT INTO exam_questions VALUES($1,$2) ON CONFLICT(id) DO UPDATE SET body=excluded.body"
			}
			tag, err := tx.Exec(ctx, query, q.ID, q)
			if err != nil {
				return nil, err
			}
			added += tag.RowsAffected()
		}
		return added, nil
	}
	return nil, ErrInvalid
}

func (s Service) Image(ctx context.Context, a Actor, digest string) ([]byte, error) {
	var data []byte
	err := s.DB.QueryRow(ctx, `SELECT content FROM exam_images WHERE digest=$1 AND ($2 OR EXISTS(
 SELECT FROM exam_runs r, jsonb_array_elements(r.questions) q
 WHERE r.user_id=$3 AND q->'images' ? $1))`, digest, a.Admin, a.ID).Scan(&data)
	return data, err
}

// Daftar peserta tidak mengandung bank soal, ID soal, atau jawaban.
func home(ctx context.Context, tx pgx.Tx, a Actor) (any, error) {
	rows, err := tx.Query(ctx, "SELECT id FROM exam_runs WHERE finished IS NULL AND deadline<=$1 AND ($2 OR user_id=$3) ORDER BY id", time.Now().Unix(), a.Admin, a.ID)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if _, err = attempt(ctx, tx, a, "run", Run{ID: id}); err != nil {
			return nil, err
		}
	}
	result := map[string]any{"name": a.Name, "admin": a.Admin}
	var list, runs json.RawMessage
	err = tx.QueryRow(ctx, `SELECT COALESCE(jsonb_agg(
 (CASE WHEN $1 THEN e.config ELSE e.config-'ids' END) ||
 jsonb_build_object('id',e.id,'size',least((config->>'count')::int,
 (SELECT count(*) FROM jsonb_array_elements_text(config->'ids') item
 JOIN exam_questions q ON q.id=item WHERE (body->>'active')::boolean))) ORDER BY e.id),'[]')
 FROM exams e WHERE $1 OR EXISTS(SELECT FROM exam_assignments WHERE exam=e.id AND user_id=$2)`, a.Admin, a.ID).Scan(&list)
	if err != nil {
		return nil, err
	}
	err = tx.QueryRow(ctx, `SELECT COALESCE(jsonb_agg(summary ORDER BY id DESC),'[]') FROM
 (SELECT id,exam,u.username AS name,deadline,finished,config,score,score IS NULL AS pending
 FROM exam_runs JOIN public."user" u USING(user_id) WHERE $1 OR user_id=$2) summary`, a.Admin, a.ID).Scan(&runs)
	if err != nil {
		return nil, err
	}
	result["exams"], result["runs"] = list, runs
	if a.Admin {
		var bank, users, assignments json.RawMessage
		err = tx.QueryRow(ctx, `SELECT
 (SELECT COALESCE(jsonb_agg(body ORDER BY id),'[]') FROM exam_questions),
 (SELECT COALESCE(jsonb_agg(jsonb_build_object('id',user_id,'name',username) ORDER BY username),'[]')
 FROM public."user" u JOIN public."role" r USING(role_id)
 WHERE u.is_active AND NOT u.is_deleted AND NOT r.is_deleted AND r.role_name!='admin'),
 (SELECT COALESCE(jsonb_agg(a),'[]') FROM exam_assignments a)`).Scan(&bank, &users, &assignments)
		result["bank"], result["users"], result["assignments"] = bank, users, assignments
	}
	return result, err
}

// DecodeDiagram memvalidasi konten PNG dan membatasi alokasi untuk kedua mode ujian.
func DecodeDiagram(body []byte) ([]byte, error) {
	var data []byte
	if json.Unmarshal(body, &data) != nil {
		return nil, ErrInvalid
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > 5000 || cfg.Height > 5000 || cfg.Width*cfg.Height > 10000000 {
		return nil, ErrInvalid
	}
	if _, err = png.Decode(bytes.NewReader(data)); err != nil {
		return nil, ErrInvalid
	}
	return data, nil
}

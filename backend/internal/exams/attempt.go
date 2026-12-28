package exams

import (
	"context"
	"crypto/rand"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5"
)

// Kunci penugasan agar dua tab tidak memakai kuota yang sama.
func start(ctx context.Context, tx pgx.Tx, user, exam int64) (int64, error) {
	var c Config
	err := tx.QueryRow(ctx, `SELECT config FROM exams e JOIN exam_assignments a ON e.id=a.exam
 WHERE a.user_id=$1 AND e.id=$2 FOR UPDATE OF a`, user, exam).Scan(&c)
	if err != nil {
		return 0, err
	}
	var id int64
	var count int
	err = tx.QueryRow(ctx, "SELECT count(*),coalesce(max(id) FILTER(WHERE finished IS NULL),0) FROM exam_runs WHERE user_id=$1 AND exam=$2", user, exam).Scan(&count, &id)
	if err != nil || id != 0 {
		return id, err
	}
	if count >= c.Tries {
		return 0, ErrExhausted
	}
	rows, err := tx.Query(ctx, `SELECT body FROM unnest($1::text[]) WITH ORDINALITY AS pool(qid,pos)
 JOIN exam_questions ON id=qid WHERE (body->>'active')::boolean ORDER BY pos`, c.IDs)
	if err != nil {
		return 0, err
	}
	pool, err := pgx.CollectRows(rows, pgx.RowTo[Question])
	if err != nil {
		return 0, err
	}
	if len(pool) == 0 {
		return 0, ErrEmpty
	}
	if c.Shuffle {
		for i := len(pool) - 1; i > 0; i-- {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
			if err != nil {
				return 0, err
			}
			j := int(n.Int64())
			pool[i], pool[j] = pool[j], pool[i]
		}
	}
	c.IDs = nil
	c.Size = min(len(pool), c.Count)
	err = tx.QueryRow(ctx, `INSERT INTO exam_runs(user_id,exam,deadline,config,questions)
 VALUES($1,$2,$3,$4,$5) RETURNING id`, user, exam, time.Now().Unix()+int64(c.Minutes)*60, c, pool[:c.Size]).Scan(&id)
	return id, err
}

func attempt(ctx context.Context, tx pgx.Tx, a Actor, action string, d Run) (any, error) {
	if action == "start" {
		if a.Admin {
			return nil, ErrDenied
		}
		id, err := start(ctx, tx, a.ID, d.ID)
		if err != nil {
			return nil, err
		}
		d.ID = id
	}
	var r Run
	err := tx.QueryRow(ctx, `SELECT id,exam,username,deadline,finished,config,questions,answers,marks,grades
 FROM exam_runs r JOIN public."user" USING(user_id)
 WHERE id=$1 AND (user_id=$2 OR $3) FOR UPDATE OF r`, d.ID, a.ID, a.Admin).Scan(&r.ID, &r.Exam, &r.Name, &r.Deadline, &r.Finished, &r.Config, &r.Questions, &r.Answers, &r.Marks, &r.Grades)
	if err != nil {
		return nil, err
	}
	r.Now = time.Now().Unix()
	dirty := false
	if r.Finished == nil && r.Now >= r.Deadline {
		r.Finished = &r.Deadline
		dirty = true
	}
	switch action {
	case "grade":
		if !a.Admin || r.Finished == nil {
			return nil, ErrDenied
		}
		for _, q := range r.Questions {
			if q.Kind == "essay" {
				value, ok := d.Grades[q.ID]
				if !ok {
					return nil, ErrInvalid
				}
				r.Grades[q.ID] = value
			}
		}
		dirty = true
	case "save", "submit":
		if a.Admin {
			return nil, ErrDenied
		}
		if r.Finished == nil {
			if d.Answers == nil || d.Marks == nil || len(d.Marks) > len(r.Questions) {
				return nil, ErrInvalid
			}
			r.Answers, r.Marks = d.Answers, d.Marks
			if action == "submit" {
				r.Finished = &r.Now
			}
			dirty = true
		}
	}
	if err = r.result(a.Admin); err != nil {
		return nil, err
	}
	if dirty {
		_, err = tx.Exec(ctx, "UPDATE exam_runs SET finished=$2,answers=$3,marks=$4,grades=$5,score=$6 WHERE id=$1", r.ID, r.Finished, r.Answers, r.Marks, r.Grades, r.Score)
	}
	if action == "save" && r.Finished == nil {
		return true, err
	}
	return r, err
}

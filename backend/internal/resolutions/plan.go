// Package resolutions menyimpan satu tahun sekaligus agar progres dan target konsisten.
package resolutions

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Goal struct {
	Events []int64 `json:"events,omitempty"`
	Pages  []int64 `json:"pages,omitempty"`
	Title  string  `json:"title"`
	Area   int     `json:"area"`
	Unit   string  `json:"unit"`
	Start  float64 `json:"start,omitempty"`
	Target float64 `json:"target"`
	Done   float64 `json:"done"`
}
type Plan struct {
	Revision int64  `json:"revision"`
	Goals    []Goal `json:"goals"`
	Letter   string `json:"letter,omitempty"`
	Sealed   bool   `json:"sealed"`
	Open     bool   `json:"open"`
}

func validText(s string, n int) bool {
	return strings.TrimSpace(s) != "" && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= n
}
func validValue(v float64) bool { return v >= 0 && v <= 1000000 }

func validLinks(ids []int64) bool {
	if len(ids) > 100 {
		return false
	}
	seen := map[int64]bool{}
	for _, id := range ids {
		if id < 1 || id > 9007199254740991 || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

func (p Plan) Valid() bool {
	if p.Revision < 0 || p.Goals == nil || len(p.Goals) > 40 || (p.Letter != "" && !validText(p.Letter, 1200)) {
		return false
	}
	for _, g := range p.Goals {
		if !validLinks(g.Events) || !validLinks(g.Pages) || !validText(g.Title, 90) || !validText(g.Unit, 20) || g.Area < 0 || g.Area >= 8 || g.Start == g.Target || !validValue(g.Start) || !validValue(g.Target) || !validValue(g.Done) {
			return false
		}
	}
	return true
}

type Store struct{ DB *pgxpool.Pool }

// Jam server menentukan kapan surat terlihat. Versi lama tidak boleh menimpa perubahan dari tab lain.
func (s Store) Plan(ctx context.Context, uid int64, year int, input *Plan) (Plan, error) {
	const unlocked = "(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Jakarta')::date >= make_date($2,12,31)"
	const fields = "revision,goals,letter<>''," + unlocked + ",CASE WHEN " + unlocked + " THEN letter ELSE '' END"
	args := []any{uid, year}
	query := "SELECT " + fields + " FROM annual_resolutions WHERE user_id=$1 AND year=$2"
	if input != nil {
		args = append(args, input.Goals, input.Letter)
		if input.Revision == 0 {
			query = "INSERT INTO annual_resolutions(user_id,year,goals,letter) SELECT $1,$2,$3,$4 WHERE $4::text='' OR NOT " + unlocked + " ON CONFLICT DO NOTHING RETURNING " + fields
		} else {
			args = append(args, input.Revision)
			query = `UPDATE annual_resolutions SET revision=revision+1,goals=$3,letter=letter || $4
 WHERE user_id=$1 AND year=$2 AND revision=$5 AND ($4='' OR (letter='' AND NOT ` + unlocked + ")) RETURNING " + fields
		}
	}
	var p Plan
	err := s.DB.QueryRow(ctx, query, args...).Scan(&p.Revision, &p.Goals, &p.Sealed, &p.Open, &p.Letter)
	return p, err
}

// Link hanya membawa metadata ringan. Isi dokumen dan lampiran dibuka di fitur asal.
type Link struct {
	ID       int64      `json:"id"`
	Title    string     `json:"title"`
	StartsAt *time.Time `json:"starts_at,omitempty"`
	AllDay   bool       `json:"all_day,omitempty"`
}

func (s Store) Links(ctx context.Context, uid int64, kind string, ids []int64, offset int) ([]Link, error) {
	// Batasi ke akun sendiri, termasuk saat admin memiliki cakupan baca semua.
	query := `SELECT page_id,title,NULL::timestamptz,false FROM public.pages
 WHERE user_id=$1 AND NOT is_deleted AND ($2::bigint[] IS NULL OR page_id=ANY($2))
 ORDER BY updated_at DESC,page_id DESC LIMIT 100 OFFSET $3`
	if kind == "calendar" {
		query = `SELECT event_id,title,starts_at,all_day FROM public.calendar_events
 WHERE user_id=$1 AND NOT is_deleted AND ($2::bigint[] IS NULL OR event_id=ANY($2))
 ORDER BY starts_at DESC,event_id DESC LIMIT 100 OFFSET $3`
	}
	rows, err := s.DB.Query(ctx, query, uid, ids, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Link])
}

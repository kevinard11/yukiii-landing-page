// Package resolutions menyimpan satu tahun sekaligus agar progres dan target konsisten.
package resolutions

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
	"unicode/utf8"
)

type Goal struct {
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

func (p Plan) Valid() bool {
	if p.Revision < 0 || p.Goals == nil || len(p.Goals) > 40 || (p.Letter != "" && !validText(p.Letter, 1200)) {
		return false
	}
	for _, g := range p.Goals {
		if !validText(g.Title, 90) || !validText(g.Unit, 20) || g.Area < 0 || g.Area >= 8 || g.Start == g.Target || !validValue(g.Start) || !validValue(g.Target) || !validValue(g.Done) {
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

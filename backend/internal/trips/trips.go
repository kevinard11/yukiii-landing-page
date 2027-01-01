package trips

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ DB *pgxpool.Pool }
type Trip struct {
	CreatedAt *time.Time `json:"createdAt"`
	ID        int64      `json:"id"`
	Revision  int64      `json:"revision"`
	Plan      Plan       `json:"plan"`
}
type Expense struct {
	Title    string `json:"title"`
	Cost     int64  `json:"cost"`
	Paid     bool   `json:"paid"`
	Activity int    `json:"activity"` // Nomor kegiatan mulai dari 1. Nol untuk biaya umum.
}

type Plan struct {
	Expenses     []Expense `json:"expenses"`
	HideCalendar bool      `json:"hideCalendar"`

	Title       string `json:"title"`
	Destination string `json:"destination"`
	Start       string `json:"start"`
	End         string `json:"end"`
	Budget      int64  `json:"budget"`
	Items       []Item `json:"items"`
}
type Item struct {
	Link      string `json:"link,omitempty"`
	Photo     string `json:"photo,omitempty"`
	Point     *Point `json:"point,omitempty"`
	Pause     string `json:"pause,omitempty"`
	Reason    string `json:"reason,omitempty"`
	Minutes   int    `json:"minutes"`
	Title     string `json:"title"`
	Date      string `json:"date"`
	Clock     string `json:"clock"`
	Category  string `json:"category"`
	Transport string `json:"transport"`
	Place     string `json:"place"`
	Note      string `json:"note"`
	Cost      int64  `json:"cost"`
	Done      bool   `json:"done"`
	Paid      bool   `json:"paid"`
}

func short(s string) bool { return utf8.RuneCountInString(s) <= 120 && !strings.ContainsRune(s, 0) }
func validDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil && s >= "0001-01-01"
}
func money(n int64) bool { return n >= 0 && n <= 1_000_000_000_000 }

func (p Plan) Valid() bool {
	if !short(p.Title) || strings.TrimSpace(p.Title) == "" || !short(p.Destination) ||
		!validDate(p.Start) || !validDate(p.End) || p.Start > p.End ||
		!money(p.Budget) || p.Items == nil || len(p.Items) > 300 || len(p.Expenses) > 600 {
		return false
	}
	for _, e := range p.Expenses {
		if !short(e.Title) || strings.TrimSpace(e.Title) == "" || !money(e.Cost) || e.Activity < 0 || e.Activity > len(p.Items) {
			return false
		}
	}
	for _, i := range p.Items {
		if !i.validAttachments() {
			return false
		}
		// Pertahankan kompatibilitas agenda lama yang hanya menyimpan done.
		if i.Pause == "" {
			if i.Reason != "" {
				return false
			}
		} else if i.Done || (i.Pause != "hold" && i.Pause != "skip") || utf8.RuneCountInString(i.Reason) > 300 || strings.ContainsRune(i.Reason, 0) {
			return false
		}

		if i.Minutes < 0 || i.Minutes > 1440 || (i.Minutes > 0 && i.Clock == "") {
			return false
		}

		switch i.Category {
		case "transport", "stay", "food", "visit", "event", "work", "other":
		default:
			return false
		}
		if !short(i.Title) || strings.TrimSpace(i.Title) == "" || !short(i.Transport) || !short(i.Place) ||
			utf8.RuneCountInString(i.Note) > 500 || strings.ContainsRune(i.Note, 0) ||
			!money(i.Cost) || !validDate(i.Date) || i.Date < p.Start || i.Date > p.End {
			return false
		}
		if i.Clock != "" {
			if _, err := time.Parse("15:04", i.Clock); err != nil || len(i.Clock) != 5 {
				return false
			}
		}
	}
	return true
}

// Daftar hanya memuat identitas perjalanan. Agenda diambil saat pengguna membukanya.
func (s Store) List(ctx context.Context, uid, offset int64) ([]Trip, error) {
	rows, err := s.DB.Query(ctx, "SELECT created_at,id,revision,plan-'items'-'expenses' FROM itineraries WHERE user_id=$1 AND NOT is_deleted ORDER BY id DESC LIMIT 30 OFFSET $2", uid, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Trip])
}

func (s Store) Read(ctx context.Context, uid, id int64) (t Trip, err error) {
	err = s.DB.QueryRow(ctx, "SELECT created_at,id,revision,plan FROM itineraries WHERE user_id=$1 AND id=$2 AND NOT is_deleted", uid, id).Scan(&t.CreatedAt, &t.ID, &t.Revision, &t.Plan)
	return
}

func (s Store) Create(ctx context.Context, uid int64, t *Trip) error {
	return s.DB.QueryRow(ctx, "INSERT INTO itineraries(user_id,plan) VALUES($1,$2) RETURNING created_at,id,revision", uid, t.Plan).Scan(&t.CreatedAt, &t.ID, &t.Revision)
}

// Periksa versi dan pemilik dalam satu operasi agar tab lama tidak menimpa agenda terbaru.
func (s Store) Update(ctx context.Context, uid int64, t *Trip) error {
	return s.DB.QueryRow(ctx, "UPDATE itineraries SET plan=$4,revision=revision+1 WHERE user_id=$1 AND id=$2 AND revision=$3 AND NOT is_deleted RETURNING created_at,revision", uid, t.ID, t.Revision, t.Plan).Scan(&t.CreatedAt, &t.Revision)
}

func (s Store) Delete(ctx context.Context, uid, id, rev int64) error {
	return s.DB.QueryRow(ctx, "UPDATE itineraries SET is_deleted=true WHERE user_id=$1 AND id=$2 AND revision=$3 AND NOT is_deleted RETURNING id", uid, id, rev).Scan(&id)
}

// Agenda hanya mengambil data yang diperlukan kalender, tanpa biaya dan catatan.
type Entry struct {
	Pause    string `json:"pause,omitempty"`
	ID       int64  `json:"id"`
	Position int64  `json:"position"`
	Plan     string `json:"plan"`
	Title    string `json:"title"`
	Date     string `json:"date"`
	Clock    string `json:"clock"`
	Minutes  int    `json:"minutes"`
	Done     bool   `json:"done"`
}

func (s Store) Agenda(ctx context.Context, uid int64, from, until string) ([]Entry, error) {
	rows, err := s.DB.Query(ctx, `
 SELECT COALESCE(a->>'pause',''),t.id,n,plan->>'title',a->>'title',a->>'date',a->>'clock',
 COALESCE((a->>'minutes')::int,0),(a->>'done')::bool
 FROM itineraries t CROSS JOIN LATERAL jsonb_array_elements(plan->'items') WITH ORDINALITY AS activity(a,n)
 WHERE user_id=$1 AND NOT is_deleted AND NOT COALESCE((plan->>'hideCalendar')::bool,false)
 AND plan->>'start'<$3 AND plan->>'end'>=$2
 AND a->>'date'>=$2 AND a->>'date'<$3
 ORDER BY a->>'date',a->>'clock',t.id,n LIMIT 1001`, uid, from, until)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Entry])
}

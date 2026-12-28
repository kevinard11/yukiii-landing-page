// Package exams mengelola bank soal dan percobaan peserta KevInside.
package exams

import (
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"
)

var (
	ErrInvalid   = errors.New("periksa isian, opsi, dan kunci jawaban")
	ErrDenied    = errors.New("akses ujian ditolak")
	ErrExhausted = errors.New("batas percobaan tercapai")
	ErrEmpty     = errors.New("pilih minimal satu soal aktif")
	validID      = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,79}$")
)

type Question struct {
	ID     string   `json:"id"`
	Page   int      `json:"page,omitempty"`
	Kind   string   `json:"kind"`
	Prompt string   `json:"prompt"`
	Active bool     `json:"active"`
	Items  []string `json:"items"`
	Groups []string `json:"groups"`
	Key    []int    `json:"key,omitempty"`
	Images []string `json:"images"`
	Needed int      `json:"needed,omitempty"`
}

type Config struct {
	ID      int64    `json:"id,omitempty"`
	Title   string   `json:"title"`
	Minutes int      `json:"minutes"`
	Count   int      `json:"count"`
	Passing int      `json:"passing"`
	Tries   int      `json:"tries"`
	Shuffle bool     `json:"shuffle"`
	Review  bool     `json:"review"`
	IDs     []string `json:"ids,omitempty"`
	Size    int      `json:"size"`
}

func (c Config) valid() bool {
	return strings.TrimSpace(c.Title) != "" && len(c.Title) <= 300 && c.Minutes >= 1 && c.Minutes <= 720 && c.Passing >= 1 && c.Passing <= 100 && c.Tries >= 1 && c.Tries <= 100 && c.Count >= 1 && c.Count <= 500 && len(c.IDs) <= 5000
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func (q Question) valid() bool {
	if !validID.MatchString(q.ID) || blank(q.Prompt) || len(q.Prompt) > 40000 || len(q.Items) > 100 || len(q.Groups) > 100 || len(q.Images) > 4 {
		return false
	}
	if q.Kind == "essay" {
		return true
	}
	if q.Kind != "choice" && q.Kind != "match" {
		return false
	}
	// Soal impor nonaktif boleh menunggu koreksi kunci oleh admin.
	if !q.Active {
		return true
	}
	if len(q.Items) < 2 || slices.ContainsFunc(q.Items, blank) || len(q.Key) == 0 {
		return false
	}
	if q.Kind == "choice" {
		return options(q.Key, len(q.Items), true)
	}
	return len(q.Items) == len(q.Key) && !slices.ContainsFunc(q.Groups, blank) && options(q.Key, len(q.Groups), false) && slices.Max(q.Key) >= 0
}

func options(indices []int, limit int, choice bool) bool {
	seen := map[int]bool{}
	for _, i := range indices {
		if i >= limit || i < -1 || choice && (i < 0 || seen[i]) {
			return false
		}
		seen[i] = true
	}
	return true
}

type Run struct {
	ID        int64                      `json:"id"`
	Exam      int64                      `json:"exam"`
	Name      string                     `json:"name"`
	Deadline  int64                      `json:"deadline"`
	Finished  *int64                     `json:"finished"`
	Config    Config                     `json:"config"`
	Questions []Question                 `json:"questions"`
	Answers   map[string]json.RawMessage `json:"answers"`
	Marks     []string                   `json:"marks"`
	Grades    map[string]int             `json:"grades"`
	Scores    []*int                     `json:"scores,omitempty"`
	Score     *float64                   `json:"score"`
	Pending   bool                       `json:"pending"`
	Now       int64                      `json:"now"`
}

func (q Question) evaluate(raw json.RawMessage, grades map[string]int) (*int, error) {
	if q.Kind == "essay" {
		var text string
		if raw != nil && (json.Unmarshal(raw, &text) != nil || len([]rune(text)) > 10000) {
			return nil, ErrInvalid
		}
		grade, ok := grades[q.ID]
		if !ok {
			return nil, nil
		}
		if grade != 0 && grade != 1 {
			return nil, ErrInvalid
		}
		return &grade, nil
	}
	var answer []int
	if raw != nil {
		var values []*int
		if json.Unmarshal(raw, &values) != nil {
			return nil, ErrInvalid
		}
		for _, v := range values {
			if v == nil {
				return nil, ErrInvalid
			}
			answer = append(answer, *v)
		}
	}
	key := slices.Clone(q.Key)
	if q.Kind == "choice" {
		if !options(answer, len(q.Items), true) || len(answer) > len(key) {
			return nil, ErrInvalid
		}
		slices.Sort(answer)
		slices.Sort(key)
	} else if len(answer) > 0 && (len(answer) != len(key) || !options(answer, len(q.Groups), false)) {
		return nil, ErrInvalid
	}
	score := 0
	if slices.Equal(answer, key) {
		score = 1
	}
	return &score, nil
}

// Hanya kirim kunci sesudah dikumpulkan dan sesuai kebijakan pembahasan.
func (r *Run) result(admin bool) error {
	reveal := r.Finished != nil && (admin || r.Config.Review)
	total := 0
	known := map[string]bool{}
	for i := range r.Questions {
		q := &r.Questions[i]
		known[q.ID] = true
		score, err := q.evaluate(r.Answers[q.ID], r.Grades)
		if err != nil {
			return err
		}
		if score == nil {
			r.Pending = true
		} else {
			total += *score
		}
		for _, v := range q.Key {
			if v >= 0 {
				q.Needed++
			}
		}
		if reveal {
			r.Scores = append(r.Scores, score)
		} else {
			q.Key = nil
		}
	}
	for id := range r.Answers {
		if !known[id] {
			return ErrInvalid
		}
	}
	for _, id := range r.Marks {
		if !known[id] {
			return ErrInvalid
		}
	}
	if r.Finished != nil && !r.Pending {
		value := math.Round(float64(total)*10000/float64(len(r.Questions))) / 100
		r.Score = &value
	}
	return nil
}

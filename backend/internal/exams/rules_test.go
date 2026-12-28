package exams

import (
	"encoding/json"
	"testing"
)

func TestChoice(t *testing.T) {
	q := Question{Kind: "choice", Items: []string{"A", "B", "C"}, Key: []int{2, 0}}
	for raw, want := range map[string]int{"[0,2]": 1, "[2,0]": 1, "[0]": 0, "[0,1]": 0} {
		value, err := q.evaluate(json.RawMessage(raw), nil)
		if err != nil || value == nil || *value != want {
			t.Fatalf("jawaban %s tidak sesuai", raw)
		}
	}
	for _, raw := range []string{"[0,0]", "[null]", "[3]", "[-1]"} {
		if _, err := q.evaluate(json.RawMessage(raw), nil); err == nil {
			t.Fatalf("jawaban tidak valid diterima %s", raw)
		}
	}
}

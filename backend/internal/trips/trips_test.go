package trips

import "testing"

func TestPlan(t *testing.T) {
	p := Plan{Title: "Solo", Start: "2027-02-27", End: "2027-03-02", Items: []Item{}}
	if !p.Valid() {
		t.Fatal("agenda boleh kosong")
	}
	valid := Item{Title: "Kereta", Category: "transport", Clock: "00:00", Date: p.End}
	p.Items = []Item{valid}
	if !p.Valid() {
		t.Fatal("hari terakhir harus dapat dipilih")
	}
	for name, change := range map[string]func(*Item){
		"tanggal di luar perjalanan": func(i *Item) { i.Date = "2027-02-26" },
		"tanggal tidak ada":          func(i *Item) { i.Date = "2027-02-29" },
		"jam":                        func(i *Item) { i.Clock = "24:01" },
		"biaya":                      func(i *Item) { i.Cost = -1 },
		"nama kosong":                func(i *Item) { i.Title = " " },
		"kategori":                   func(i *Item) { i.Category = "invalid" },
	} {
		p.Items[0] = valid
		change(&p.Items[0])
		if p.Valid() {
			t.Errorf("data seharusnya ditolak: %s", name)
		}
	}
}

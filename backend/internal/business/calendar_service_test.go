package business

import (
	"context"
	"errors"
	"io"
	"net/url"
	"strings"
	"testing"
	"time"

	"example.com/starter/backend/internal/models"
	"example.com/starter/backend/internal/storage"
)

type calendarFixture struct {
	calendarRepository
	from, until time.Time
}

func (f *calendarFixture) Agenda(_ context.Context, _ int64, from, until time.Time) (models.CalendarAgenda, error) {
	f.from, f.until = from, until
	return models.CalendarAgenda{}, nil
}

func TestCalendarAgendaValidatesLocalDayRange(t *testing.T) {
	fixture := &calendarFixture{}
	service := NewCalendarService(fixture, nil)
	from := time.Date(2026, 12, 7, 0, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	until := from.AddDate(0, 0, 42)
	if _, err := service.Agenda(context.Background(), 1, from, until); err != nil || fixture.from != from || fixture.until != until {
		t.Fatalf("rentang valid tidak diteruskan: %v", err)
	}
	for _, invalid := range []time.Time{from, from.Add(time.Hour), from.AddDate(0, 0, 46)} {
		if _, err := service.Agenda(context.Background(), 1, from, invalid); !errors.Is(err, ErrCalendarInput) {
			t.Fatalf("rentang %s seharusnya ditolak: %v", invalid, err)
		}
	}
}

func TestCalendarEventNormalizationAndAttachmentTypes(t *testing.T) {
	start := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	event := models.CalendarInput{Title: " Rapat ", StartsAt: start, EndsAt: start.AddDate(0, 0, 1), AllDay: true, Tags: []string{" Tim ", "tim"}}
	if err := normalizeCalendarInput(&event); err != nil || event.Title != "Rapat" || len(event.Tags) != 1 || event.Tags[0] != "Tim" || event.Color != "blue" {
		t.Fatalf("normalisasi acara: %+v, %v", event, err)
	}
	event.EndsAt = event.EndsAt.Add(time.Hour)
	if err := normalizeCalendarInput(&event); !errors.Is(err, ErrCalendarInput) {
		t.Fatalf("acara seharian dengan akhir selain tengah malam UTC harus ditolak: %v", err)
	}
	if _, mime, err := calendarFileType("agenda.PDF", []byte("%PDF-1.7\n%%EOF\n")); err != nil || mime != "application/pdf" {
		t.Fatalf("PDF tidak dikenali: %q, %v", mime, err)
	}
	for _, name := range []string{"agenda.pdf", "agenda.png", "agenda.svg", "agenda.exe"} {
		if _, _, err := calendarFileType(name, []byte("<html>file palsu</html>")); !errors.Is(err, ErrCalendarFile) {
			t.Fatalf("isi tidak sesuai pada %s: %v", name, err)
		}
	}
}

type calendarFileRepository struct {
	calendarRepository
	file models.CalendarAttachment
	err  error
}

func (r *calendarFileRepository) AddAttachment(_ context.Context, _, _ int64, file models.CalendarAttachment) (models.CalendarAttachment, error) {
	if r.err != nil {
		return models.CalendarAttachment{}, r.err
	}
	file.ID = 3
	r.file = file
	return file, nil
}

func (r *calendarFileRepository) Attachment(_ context.Context, _, _ int64, fileID int64) (models.CalendarAttachment, error) {
	if r.file.ID == 0 || fileID != r.file.ID {
		return models.CalendarAttachment{}, models.ErrCalendarNotFound
	}
	return r.file, nil
}

func (r *calendarFileRepository) DeleteAttachment(_ context.Context, _, _ int64, _ int64) error {
	r.file = models.CalendarAttachment{}
	return nil
}

type calendarObjectStore struct {
	storage.ObjectStore
	key, contents, removed string
	expiry                 time.Duration
}

func (s *calendarObjectStore) Put(_ context.Context, key, _ string, _ int64, body io.Reader) (storage.ObjectInfo, error) {
	data, err := io.ReadAll(body)
	s.key, s.contents = key, string(data)
	return storage.ObjectInfo{ObjectKey: key}, err
}

func (s *calendarObjectStore) Remove(_ context.Context, key string) error {
	s.removed = key
	return nil
}

func (s *calendarObjectStore) PresignGet(_ context.Context, key string, expiry time.Duration) (*url.URL, error) {
	s.expiry = expiry
	return url.Parse("https://storage.test/" + key + "?signature=test")
}

func TestCalendarAttachmentLifecycle(t *testing.T) {
	ctx := context.Background()
	repository, store := &calendarFileRepository{}, &calendarObjectStore{}
	service := NewCalendarService(repository, store)
	pdf := []byte("%PDF-1.7\n%%EOF\n")
	file, err := service.Upload(ctx, 2, 7, "agenda.pdf", pdf)
	if err != nil || string(pdf) != store.contents || file.ObjectKey != store.key ||
		!strings.HasPrefix(store.key, "calendar/7/") || !strings.HasSuffix(store.key, ".pdf") {
		t.Fatalf("metadata dan objek harus cocok: %+v, %v", file, err)
	}
	link, err := service.Access(ctx, 2, 7, file.ID)
	if err != nil || !strings.Contains(link.URL, store.key) || store.expiry != 10*time.Minute {
		t.Fatalf("URL lampiran: %+v, %v", link, err)
	}
	if err := service.DeleteAttachment(ctx, 2, 7, file.ID); err != nil || store.removed != store.key || repository.file.ID != 0 {
		t.Fatalf("objek dan metadata belum terhapus: %v", err)
	}
	repository.err = errors.New("metadata gagal")
	if _, err := service.Upload(ctx, 2, 7, "agenda.pdf", pdf); !errors.Is(err, repository.err) || store.removed != store.key {
		t.Fatalf("objek baru perlu dibersihkan ketika metadata gagal: %v", err)
	}
}

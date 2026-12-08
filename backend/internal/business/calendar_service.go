package business

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/starter/backend/internal/models"
	"example.com/starter/backend/internal/storage"
	"github.com/google/uuid"
)

const MaxCalendarAttachmentBytes = 10 << 20

var (
	ErrCalendarInput   = errors.New("judul, warna, tag, atau rentang tanggal tidak valid")
	ErrCalendarFile    = errors.New("gunakan JPEG, PNG, GIF, WebP, atau PDF yang valid")
	ErrCalendarStorage = errors.New("penyimpanan lampiran tidak tersedia")
)

type calendarRepository interface {
	Agenda(context.Context, int64, time.Time, time.Time) (models.CalendarAgenda, error)
	ListTrash(context.Context, int64, int, int) (models.DeletedCalendarList, error)
	Restore(context.Context, int64, int64) error
	Create(context.Context, int64, models.CalendarInput) (models.CalendarEvent, error)
	Update(context.Context, int64, int64, models.CalendarInput) (models.CalendarEvent, error)
	Delete(context.Context, int64, int64) error
	Attachments(context.Context, int64, int64) ([]models.CalendarAttachment, error)
	Attachment(context.Context, int64, int64, int64) (models.CalendarAttachment, error)
	AddAttachment(context.Context, int64, int64, models.CalendarAttachment) (models.CalendarAttachment, error)
	DeleteAttachment(context.Context, int64, int64, int64) error
}

type CalendarService struct {
	repository calendarRepository
	storage    storage.ObjectStore
}

func NewCalendarService(repository calendarRepository, objectStore storage.ObjectStore) *CalendarService {
	return &CalendarService{repository, objectStore}
}

func (s *CalendarService) Agenda(ctx context.Context, actor int64, from, until time.Time) (models.CalendarAgenda, error) {
	if from.IsZero() || !until.After(from) || until.Sub(from) > 45*24*time.Hour ||
		!calendarMidnight(from) || !calendarMidnight(until) {
		return models.CalendarAgenda{}, ErrCalendarInput
	}
	return s.repository.Agenda(ctx, actor, from, until)
}

func calendarMidnight(t time.Time) bool {
	return t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0
}

func normalizeCalendarInput(e *models.CalendarInput) error {
	e.Title = strings.TrimSpace(e.Title)
	e.Location = strings.TrimSpace(e.Location)
	e.Description = strings.TrimSpace(e.Description)
	if e.Title == "" || utf8.RuneCountInString(e.Title) > 160 || utf8.RuneCountInString(e.Location) > 160 ||
		utf8.RuneCountInString(e.Description) > 4000 || len(e.Tags) > 8 || e.StartsAt.IsZero() ||
		!e.EndsAt.After(e.StartsAt) || e.EndsAt.Sub(e.StartsAt) > 366*24*time.Hour {
		return ErrCalendarInput
	}
	e.StartsAt, e.EndsAt = e.StartsAt.UTC(), e.EndsAt.UTC()
	if e.AllDay && (!calendarMidnight(e.StartsAt) || !calendarMidnight(e.EndsAt)) {
		return ErrCalendarInput
	}
	switch e.Color {
	case "":
		e.Color = "blue"
	case "blue", "teal", "violet", "rose", "amber":
	default:
		return ErrCalendarInput
	}
	tags := make([]string, 0, len(e.Tags))
	seen := make(map[string]bool)
	for _, raw := range e.Tags {
		tag := strings.TrimSpace(raw)
		if tag == "" || utf8.RuneCountInString(tag) > 30 {
			return ErrCalendarInput
		}
		key := strings.ToLower(tag)
		if !seen[key] {
			seen[key] = true
			tags = append(tags, tag)
		}
	}
	e.Tags = tags
	return nil
}

func (s *CalendarService) Create(ctx context.Context, owner int64, e models.CalendarInput) (models.CalendarEvent, error) {
	if err := normalizeCalendarInput(&e); err != nil {
		return models.CalendarEvent{}, err
	}
	return s.repository.Create(ctx, owner, e)
}

func (s *CalendarService) Update(ctx context.Context, owner, id int64, e models.CalendarInput) (models.CalendarEvent, error) {
	if err := normalizeCalendarInput(&e); err != nil {
		return models.CalendarEvent{}, err
	}
	return s.repository.Update(ctx, owner, id, e)
}

func (s *CalendarService) Delete(ctx context.Context, owner, id int64) error {
	// Acara dihapus lunak. Objek privat tetap disimpan; akses baru ditolak oleh pemeriksaan acara.
	return s.repository.Delete(ctx, owner, id)
}

func (s *CalendarService) Attachments(ctx context.Context, owner, id int64) ([]models.CalendarAttachment, error) {
	return s.repository.Attachments(ctx, owner, id)
}

func calendarFileType(filename string, data []byte) (string, string, error) {
	if len(data) == 0 || len(data) > MaxCalendarAttachmentBytes {
		return "", "", ErrCalendarFile
	}
	switch strings.ToLower(path.Ext(filename)) {
	case ".pdf":
		if bytes.HasPrefix(data, []byte("%PDF-")) && bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
			return ".pdf", "application/pdf", nil
		}
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		ext, contentType, err := validatePhotoFile(filename, data)
		if err == nil {
			return ext, contentType, nil
		}
	}
	return "", "", ErrCalendarFile
}

func (s *CalendarService) Upload(ctx context.Context, owner, id int64, filename string, data []byte) (models.CalendarAttachment, error) {
	filename = cleanOriginalFilename(filename)
	ext, contentType, err := calendarFileType(filename, data)
	if err != nil {
		return models.CalendarAttachment{}, err
	}
	if s.storage == nil {
		return models.CalendarAttachment{}, ErrCalendarStorage
	}
	random, err := uuid.NewRandom()
	if err != nil {
		return models.CalendarAttachment{}, err
	}
	key := fmt.Sprintf("calendar/%d/%s%s", id, random, ext)
	size := int64(len(data))
	if _, err := s.storage.Put(ctx, key, contentType, size, bytes.NewReader(data)); err != nil {
		return models.CalendarAttachment{}, fmt.Errorf("%w: %v", ErrCalendarStorage, err)
	}
	a, err := s.repository.AddAttachment(ctx, owner, id, models.CalendarAttachment{
		Filename: filename, ContentType: contentType, Size: size, ObjectKey: key,
	})
	if err != nil {
		// Jika metadata gagal disimpan, bersihkan objek walaupun request sudah dibatalkan.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if removeErr := s.storage.Remove(cleanup, key); removeErr != nil {
			return a, fmt.Errorf("gagal menyimpan metadata (%v) dan membersihkan objek: %w", err, removeErr)
		}
	}
	return a, err
}

func (s *CalendarService) Access(ctx context.Context, owner, id, attachmentID int64) (models.CalendarAttachmentAccess, error) {
	a, err := s.repository.Attachment(ctx, owner, id, attachmentID)
	if err != nil {
		return models.CalendarAttachmentAccess{}, err
	}
	if s.storage == nil {
		return models.CalendarAttachmentAccess{}, ErrCalendarStorage
	}
	link, err := s.storage.PresignGet(ctx, a.ObjectKey, 10*time.Minute)
	if err != nil {
		return models.CalendarAttachmentAccess{}, fmt.Errorf("%w: %v", ErrCalendarStorage, err)
	}
	return models.CalendarAttachmentAccess{URL: link.String()}, nil
}

func (s *CalendarService) DeleteAttachment(ctx context.Context, owner, id, attachmentID int64) error {
	a, err := s.repository.Attachment(ctx, owner, id, attachmentID)
	if err != nil {
		return err
	}
	if s.storage == nil {
		return ErrCalendarStorage
	}
	if err := s.storage.Remove(ctx, a.ObjectKey); err != nil {
		return fmt.Errorf("%w: %v", ErrCalendarStorage, err)
	}
	return s.repository.DeleteAttachment(ctx, owner, id, attachmentID)
}

// DashboardAgenda membatasi data widget pada tiga hari kalender setempat, termasuk saat offset DST berubah.
func (s *CalendarService) DashboardAgenda(ctx context.Context, actor int64, from, until time.Time) (models.CalendarAgenda, error) {
	if from.AddDate(0, 0, 3).Format(time.DateOnly) != until.Format(time.DateOnly) {
		return models.CalendarAgenda{}, ErrCalendarInput
	}
	return s.Agenda(ctx, actor, from, until)
}

func (s *CalendarService) ListTrash(ctx context.Context, actor int64, limit, offset int) (models.DeletedCalendarList, error) {
	return s.repository.ListTrash(ctx, actor, limit, offset)
}

func (s *CalendarService) Restore(ctx context.Context, owner, id int64) error {
	return s.repository.Restore(ctx, owner, id)
}

package api

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
)

type CalendarHandler struct{ calendar *business.CalendarService }

func NewCalendarHandler(calendar *business.CalendarService) *CalendarHandler {
	return &CalendarHandler{calendar}
}

func calendarIdentity(r *http.Request) (int64, int64) {
	principal, _ := AuthenticatedPrincipal(r.Context())
	eventID, _ := strconv.ParseInt(r.PathValue("event_id"), 10, 64)
	return resourceOwnerID(r.Context(), principal.UserID), eventID
}

func respondCalendar(w http.ResponseWriter, status int, payload any, err error) {
	if err == nil {
		if status == http.StatusNoContent {
			w.WriteHeader(status)
			return
		}
		writeJSON(w, status, payload)
		return
	}
	switch {
	case errors.Is(err, business.ErrCalendarInput), errors.Is(err, business.ErrCalendarFile):
		writeJSON(w, 400, ErrorResponse{Error: err.Error()})
	case errors.Is(err, models.ErrCalendarNotFound):
		writeJSON(w, 404, ErrorResponse{Error: models.ErrCalendarNotFound.Error()})
	case errors.Is(err, business.ErrCalendarStorage):
		writeJSON(w, 503, ErrorResponse{Error: business.ErrCalendarStorage.Error()})
	default:
		log.Printf("kalender: %v", err)
		writeJSON(w, 500, ErrorResponse{Error: "Operasi kalender gagal"})
	}
}

// @Summary List events and To-Do deadlines
// @Tags Calendar
// @Security BearerAuth
// @Param from query string true "Local midnight with RFC3339 offset"
// @Param until query string true "Exclusive local midnight with RFC3339 offset; range at most 45 days"
// @Success 200 {object} models.CalendarAgenda
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/calendar [get]
func (h *CalendarHandler) Agenda(w http.ResponseWriter, r *http.Request) {
	readCalendarAgenda(w, r, h.calendar.Agenda)
}

// @Summary Get three calendar days for the dashboard
// @Tags Calendar
// @Security BearerAuth
// @Param from query string true "Start of yesterday, with a local RFC3339 offset"
// @Param until query string true "Exclusive end, three local dates after from"
// @Success 200 {object} models.CalendarAgenda
// @Failure 400 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/dashboard/calendar [get]
func (h *CalendarHandler) DashboardAgenda(w http.ResponseWriter, r *http.Request) {
	readCalendarAgenda(w, r, h.calendar.DashboardAgenda)
}

func readCalendarAgenda(w http.ResponseWriter, r *http.Request, read func(context.Context, int64, time.Time, time.Time) (models.CalendarAgenda, error)) {
	from, errFrom := time.Parse(time.RFC3339, r.URL.Query().Get("from"))
	until, errUntil := time.Parse(time.RFC3339, r.URL.Query().Get("until"))
	if errFrom != nil || errUntil != nil {
		respondCalendar(w, 0, nil, business.ErrCalendarInput)
		return
	}
	owner, _ := calendarIdentity(r)
	result, err := read(r.Context(), owner, from, until)
	respondCalendar(w, 200, result, err)
}

// @Summary Create a calendar event
// @Tags Calendar
// @Security BearerAuth
// @Param event body models.CalendarInput true "Event. For all-day events use midnight UTC dates and an exclusive end."
// @Success 201 {object} models.CalendarEvent
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/calendar/events [post]
func (h *CalendarHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input models.CalendarInput
	if !decodeJSONBody(w, r, &input) {
		return
	}
	owner, _ := calendarIdentity(r)
	event, err := h.calendar.Create(r.Context(), owner, input)
	respondCalendar(w, 201, event, err)
}

// @Summary Replace a calendar event
// @Tags Calendar
// @Security BearerAuth
// @Param event_id path int true "Event ID"
// @Param event body models.CalendarInput true "Event fields"
// @Success 200 {object} models.CalendarEvent
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/calendar/events/{event_id} [put]
func (h *CalendarHandler) Update(w http.ResponseWriter, r *http.Request) {
	var input models.CalendarInput
	if !decodeJSONBody(w, r, &input) {
		return
	}
	owner, id := calendarIdentity(r)
	event, err := h.calendar.Update(r.Context(), owner, id, input)
	respondCalendar(w, 200, event, err)
}

// @Summary Soft-delete a calendar event
// @Tags Calendar
// @Security BearerAuth
// @Param event_id path int true "Event ID"
// @Success 204
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/calendar/events/{event_id} [delete]
func (h *CalendarHandler) Delete(w http.ResponseWriter, r *http.Request) {
	owner, id := calendarIdentity(r)
	respondCalendar(w, 204, nil, h.calendar.Delete(r.Context(), owner, id))
}

// @Summary List attachments for an event
// @Tags Calendar
// @Security BearerAuth
// @Param event_id path int true "Event ID"
// @Success 200 {array} models.CalendarAttachment
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/calendar/events/{event_id}/attachments [get]
func (h *CalendarHandler) Attachments(w http.ResponseWriter, r *http.Request) {
	owner, id := calendarIdentity(r)
	attachments, err := h.calendar.Attachments(r.Context(), owner, id)
	respondCalendar(w, 200, attachments, err)
}

// @Summary Upload a private event attachment
// @Tags Calendar
// @Security BearerAuth
// @Accept multipart/form-data
// @Param event_id path int true "Event ID"
// @Param file formData file true "JPEG, PNG, GIF, WebP or PDF, maximum 10 MiB"
// @Success 201 {object} models.CalendarAttachment
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 413 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// @Router /api/calendar/events/{event_id}/attachments [post]
func (h *CalendarHandler) Upload(w http.ResponseWriter, r *http.Request) {
	const max = business.MaxCalendarAttachmentBytes
	r.Body = http.MaxBytesReader(w, r.Body, max+(64<<10))
	if err := r.ParseMultipartForm(max); err != nil {
		writeMultipartError(w, err)
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("file")
	if err != nil {
		respondCalendar(w, 0, nil, business.ErrCalendarFile)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, max+1))
	if err != nil {
		respondCalendar(w, 0, nil, business.ErrCalendarFile)
		return
	}
	if len(data) > max {
		writeJSON(w, 413, ErrorResponse{Error: "Ukuran lampiran maksimal 10 MiB"})
		return
	}
	owner, id := calendarIdentity(r)
	attachment, err := h.calendar.Upload(r.Context(), owner, id, header.Filename, data)
	respondCalendar(w, 201, attachment, err)
}

// @Summary Get temporary access to an attachment
// @Tags Calendar
// @Security BearerAuth
// @Param event_id path int true "Event ID"
// @Param attachment_id path int true "Attachment ID"
// @Success 200 {object} models.CalendarAttachmentAccess
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// @Router /api/calendar/events/{event_id}/attachments/{attachment_id} [get]
func (h *CalendarHandler) Access(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	owner, id := calendarIdentity(r)
	attachmentID, parseErr := strconv.ParseInt(r.PathValue("attachment_id"), 10, 64)
	if parseErr != nil || attachmentID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "ID lampiran tidak valid"})
		return
	}
	link, err := h.calendar.Access(r.Context(), owner, id, attachmentID)
	respondCalendar(w, 200, link, err)
}

// @Summary Remove an attachment
// @Tags Calendar
// @Security BearerAuth
// @Param event_id path int true "Event ID"
// @Param attachment_id path int true "Attachment ID"
// @Success 204
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// @Router /api/calendar/events/{event_id}/attachments/{attachment_id} [delete]
func (h *CalendarHandler) DeleteAttachment(w http.ResponseWriter, r *http.Request) {
	owner, id := calendarIdentity(r)
	attachmentID, parseErr := strconv.ParseInt(r.PathValue("attachment_id"), 10, 64)
	if parseErr != nil || attachmentID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "ID lampiran tidak valid"})
		return
	}
	respondCalendar(w, 204, nil, h.calendar.DeleteAttachment(r.Context(), owner, id, attachmentID))
}

// @Summary List deleted calendar events
// @Tags Trash
// @Security BearerAuth
// @Param limit query int false "Page size"
// @Param offset query int false "Page offset"
// @Success 200 {object} models.DeletedCalendarList
// @Failure 403 {object} ErrorResponse
// @Router /trash/calendar [get]
func (h *CalendarHandler) ListTrash(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := parseTrashPagination(w, r)
	if !ok {
		return
	}
	owner, _ := calendarIdentity(r)
	result, err := h.calendar.ListTrash(r.Context(), owner, limit, offset)
	respondCalendar(w, 200, result, err)
}

// @Summary Restore a calendar event and its existing attachments
// @Tags Trash
// @Security BearerAuth
// @Param event_id path int true "Event ID"
// @Success 204
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /trash/calendar/{event_id}/restore [post]
func (h *CalendarHandler) Restore(w http.ResponseWriter, r *http.Request) {
	owner, id := calendarIdentity(r)
	respondCalendar(w, 204, nil, h.calendar.Restore(r.Context(), owner, id))
}

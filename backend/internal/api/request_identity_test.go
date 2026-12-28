package api

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/starter/backend/internal/models"
)

func TestNestedRequestIdentity(t *testing.T) {
	for _, tc := range []struct {
		name        string
		user        int64
		page, image string
		status      int
		message     string
	}{
		{"missing session", -1, "", "", 401, "Token tidak valid"},
		{"invalid user", 0, "1", "2", 401, "Token tidak valid"},
		{"missing parent", 1, "", "2", 400, "page_id"},
		{"negative child", 1, "3", "-1", 400, "image_id"},
		{"overflow", 1, "3", "9223372036854775808", 400, "image_id"},
		{"valid", 1, "3", "2", 200, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			if tc.user >= 0 {
				r = r.WithContext(context.WithValue(r.Context(), principalContextKey{}, models.AuthPrincipal{UserID: tc.user}))
			}
			r.SetPathValue("page_id", tc.page)
			r.SetPathValue("image_id", tc.image)
			w := httptest.NewRecorder()
			user, page, image, ok := nestedRequestIdentity(w, r, "page_id", "image_id")
			if w.Code != tc.status || ok != (tc.status == 200) || !strings.Contains(w.Body.String(), tc.message) {
				t.Fatalf("unexpected response %d %s", w.Code, w.Body.String())
			}
			if ok && (user.UserID != 1 || page != 3 || image != 2) {
				t.Fatal("identitas atau ID berubah")
			}
		})
	}
}

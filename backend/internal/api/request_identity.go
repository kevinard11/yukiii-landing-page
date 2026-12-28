package api

import (
	"net/http"
	"strconv"

	"example.com/starter/backend/internal/models"
)

// Endpoint milik pengguna memerlukan ID positif, termasuk saat memakai token development.
func requireUserPrincipal(w http.ResponseWriter, r *http.Request) (models.AuthPrincipal, bool) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.UserID <= 0 {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return models.AuthPrincipal{}, false
	}
	return principal, true
}

func positivePathID(w http.ResponseWriter, r *http.Request, key string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(key), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: key + " harus berupa bilangan bulat positif"})
		return 0, false
	}
	return id, true
}

func requestIdentity(w http.ResponseWriter, r *http.Request, key string) (models.AuthPrincipal, int64, bool) {
	principal, ok := requireUserPrincipal(w, r)
	if !ok {
		return models.AuthPrincipal{}, 0, false
	}
	id, ok := positivePathID(w, r, key)
	if !ok {
		return models.AuthPrincipal{}, 0, false
	}
	return principal, id, true
}

func nestedRequestIdentity(w http.ResponseWriter, r *http.Request, parentKey, childKey string) (models.AuthPrincipal, int64, int64, bool) {
	principal, parent, ok := requestIdentity(w, r, parentKey)
	if !ok {
		return models.AuthPrincipal{}, 0, 0, false
	}
	child, ok := positivePathID(w, r, childKey)
	if !ok {
		return models.AuthPrincipal{}, 0, 0, false
	}
	return principal, parent, child, true
}

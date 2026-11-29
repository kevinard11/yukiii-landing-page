package audit

import (
	"context"
	"strings"
	"sync"
	"unicode/utf8"
)

type requestContextKey struct{}

// requestIdentity menyimpan identitas yang handler autentikasi temukan untuk request aktif.
type requestIdentity struct {
	mu         sync.RWMutex
	userID     *int64
	username   string
	identifier string
}

// withRequestIdentity membuat state bersama middleware dan handler untuk menyusun audit event.
func withRequestIdentity(ctx context.Context) context.Context {
	return context.WithValue(ctx, requestContextKey{}, &requestIdentity{})
}

// SetAuthenticatedActor mencatat akun yang sudah diverifikasi, tanpa menyimpan token sesi.
func SetAuthenticatedActor(ctx context.Context, userID int64, username string) {
	identity := identityFromContext(ctx)
	if identity == nil || userID <= 0 {
		return
	}
	identity.mu.Lock()
	defer identity.mu.Unlock()
	identity.userID = &userID
	identity.username = cleanIdentity(username)
	identity.identifier = ""
}

// SetLoginIdentifier menyimpan username/email login yang dicoba tanpa membaca atau menyimpan password.
func SetLoginIdentifier(ctx context.Context, identifier string) {
	identity := identityFromContext(ctx)
	if identity == nil {
		return
	}
	identity.mu.Lock()
	defer identity.mu.Unlock()
	if identity.userID == nil {
		identity.identifier = cleanIdentity(identifier)
	}
}

// identityFromContext mengambil state yang dibuat middleware audit untuk satu request.
func identityFromContext(ctx context.Context) *requestIdentity {
	identity, _ := ctx.Value(requestContextKey{}).(*requestIdentity)
	return identity
}

// cleanIdentity menghapus karakter kontrol dan membatasi data identitas yang masuk ke audit log.
func cleanIdentity(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Map(func(character rune) rune {
		if character < 0x20 || character == 0x7f {
			return -1
		}
		return character
	}, value)
	if utf8.RuneCountInString(value) > 160 {
		value = string([]rune(value)[:160])
	}
	return value
}

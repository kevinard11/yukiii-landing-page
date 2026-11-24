package logging

import (
	"context"
	"strconv"
	"strings"
	"sync"
)

type auditContextKey struct{}

type requestAudit struct {
	mu    sync.RWMutex
	actor string
}

func withRequestAudit(ctx context.Context) (context.Context, *requestAudit) {
	audit := &requestAudit{}
	return context.WithValue(ctx, auditContextKey{}, audit), audit
}

// SetUsername attaches an authenticated username to the current request log.
func SetUsername(ctx context.Context, username string) {
	setActor(ctx, username)
}

// SetLoginIdentifier records only the login identity field, never credentials.
func SetLoginIdentifier(ctx context.Context, identifier string) {
	setActor(ctx, "user "+strconv.Quote(safeActor(identifier)))
}

func setActor(ctx context.Context, actor string) {
	audit, ok := ctx.Value(auditContextKey{}).(*requestAudit)
	if !ok {
		return
	}
	audit.mu.Lock()
	audit.actor = strings.TrimSpace(actor)
	audit.mu.Unlock()
}

func (a *requestAudit) Actor() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.actor
}

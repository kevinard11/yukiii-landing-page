package models

import "context"

type accessKey struct{}

// AccessScope menyimpan izin yang dipilih untuk satu endpoint dan identitas pelakunya.
type AccessScope struct {
	Permission
	ActorID       int64
	OwnerID       int64
	Permissions   []Permission
	WorkspaceRead []string
}

func WithAccessScope(ctx context.Context, scope AccessScope) context.Context {
	return context.WithValue(ctx, accessKey{}, scope)
}

func RequestAccessScope(ctx context.Context) AccessScope {
	scope, _ := ctx.Value(accessKey{}).(AccessScope)
	return scope
}

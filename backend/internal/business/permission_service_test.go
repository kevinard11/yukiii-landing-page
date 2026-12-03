package business

import (
	"testing"

	"example.com/starter/backend/internal/models"
)

func TestAllowedScopes(t *testing.T) {
	cases := []struct {
		name         string
		permission   models.Permission
		actor, owner int64
		role         int16
		allowed      bool
	}{
		{"own data", models.Permission{Feature: "todos", Action: "read", Scope: "own"}, 1, 1, 2, true},
		{"other data", models.Permission{Feature: "todos", Action: "read", Scope: "own"}, 1, 2, 2, false},
		{"all data", models.Permission{Feature: "todos", Action: "read", Scope: "all"}, 1, 2, 2, true},
		{"allowed role", models.Permission{Feature: "todos", Action: "read", Scope: "role", TargetRoleIDs: []int16{2}}, 1, 2, 2, true},
		{"other role", models.Permission{Feature: "todos", Action: "read", Scope: "role", TargetRoleIDs: []int16{3}}, 1, 2, 2, false},
		{"wrong action", models.Permission{Feature: "todos", Action: "edit", Scope: "all"}, 1, 2, 2, false},
		{"unknown scope", models.Permission{Feature: "todos", Action: "read", Scope: "unknown"}, 1, 2, 2, false},
		{"invalid actor", models.Permission{Feature: "todos", Action: "read", Scope: "all"}, 0, 2, 2, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Allowed([]models.Permission{tc.permission}, "todos", "read", tc.actor, tc.owner, tc.role); got != tc.allowed {
				t.Fatalf("Allowed() = %v, want %v", got, tc.allowed)
			}
		})
	}
}

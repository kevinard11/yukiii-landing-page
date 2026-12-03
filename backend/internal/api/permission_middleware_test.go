package api

import "testing"

func TestFeaturePermission(t *testing.T) {
	cases := []struct{ method, path, feature, action string }{
		{"GET", "/todos/1", "todos", "read"},
		{"POST", "/todos", "todos", "create"},
		{"DELETE", "/pages/1/favorite", "pages", "edit"},
		{"POST", "/trash/pages/1/restore", "trash", "restore"},
		{"GET", "/api/health/minio", "healthcheck_minio", "read"},
		{"PATCH", "/admin/login-security/config", "system", "edit"},
		{"POST", "/login", "", ""},
	}
	for _, tc := range cases {
		feature, action := featurePermission(tc.method, tc.path)
		if feature != tc.feature || action != tc.action {
			t.Errorf("%s %s: got %s:%s, want %s:%s", tc.method, tc.path, feature, action, tc.feature, tc.action)
		}
	}
}

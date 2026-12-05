package main

import "testing"

func TestDevelopmentCredentialsRequireDevelopmentEnvironment(t *testing.T) {
	for _, tc := range []struct {
		env, configured string
		want            bool
	}{
		{"development", "", true},
		{"development", "true", true},
		{"development", "false", false},
		{"production", "true", false},
		{"", "true", false},
	} {
		t.Setenv("APP_ENV", tc.env)
		t.Setenv("DEV_TOKENS_ENABLED", tc.configured)
		enabled, err := developmentTokensEnabled()
		if err != nil || enabled != tc.want {
			t.Errorf("env=%q flag=%q: enabled=%t err=%v; ingin %t", tc.env, tc.configured, enabled, err, tc.want)
		}
	}
}

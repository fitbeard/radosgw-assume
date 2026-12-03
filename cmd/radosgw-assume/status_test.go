package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestInspectAndPrintSessionStatus(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)

	envLookup := func(values map[string]string) func(string) string {
		return func(key string) string { return values[key] }
	}

	t.Run("active managed shell session redacts all secrets", func(t *testing.T) {
		env := map[string]string{
			"AWS_ACCESS_KEY_ID":         "AKIASECRETACCESSKEYID",
			"AWS_SECRET_ACCESS_KEY":     "super-secret-access-key-value",
			"AWS_SESSION_TOKEN":         "super-secret-session-token-value",
			"AWS_CREDENTIAL_EXPIRATION": "2026-12-03T09:45:30Z",
			"AWS_ENDPOINT_URL":          "https://rgw.example.com",
			"AWS_CA_BUNDLE":             "/etc/ssl/rgw-ca.pem",
			"AWS_PROFILE":               "fallback-profile",
			"RADOSGW_ASSUME_PROFILE":    "prod",
			"RADOSGW_ASSUME_SHELL":      "1",
		}
		status := inspectSessionStatus(envLookup(env), now)
		if !status.valid() {
			t.Fatalf("expected valid status, got %+v", status)
		}

		var out bytes.Buffer
		fprintSessionStatus(&out, status)
		rendered := out.String()
		for _, want := range []string{
			"Session status: active",
			"Profile: prod",
			"Shell: radosgw-assume shell",
			"Endpoint: https://rgw.example.com",
			"CA bundle: /etc/ssl/rgw-ca.pem",
			"Credentials: present (access key, secret key, session token)",
			"Expires: 2026-12-03T09:45:30Z (in 45m 30s)",
		} {
			if !strings.Contains(rendered, want) {
				t.Errorf("rendered status missing %q:\n%s", want, rendered)
			}
		}
		for _, secret := range []string{
			env["AWS_ACCESS_KEY_ID"],
			env["AWS_SECRET_ACCESS_KEY"],
			env["AWS_SESSION_TOKEN"],
		} {
			if strings.Contains(rendered, secret) {
				t.Fatalf("status output leaked secret %q:\n%s", secret, rendered)
			}
		}
	})

	t.Run("expired session using AWS_SESSION_EXPIRATION fallback", func(t *testing.T) {
		env := map[string]string{
			"AWS_ACCESS_KEY_ID":      "ak",
			"AWS_SECRET_ACCESS_KEY":  "sk",
			"AWS_SESSION_TOKEN":      "st",
			"AWS_SESSION_EXPIRATION": "2026-12-03T08:45:00Z",
			"AWS_PROFILE":            "staging",
		}
		status := inspectSessionStatus(envLookup(env), now)
		if status.valid() || status.state != sessionStateExpired {
			t.Fatalf("expected expired status, got %+v", status)
		}

		var out bytes.Buffer
		fprintSessionStatus(&out, status)
		if !strings.Contains(out.String(), "Session status: expired") ||
			!strings.Contains(out.String(), "Profile: staging") ||
			!strings.Contains(out.String(), "Expires: 2026-12-03T08:45:00Z (expired 15m ago)") {
			t.Errorf("unexpected expired output:\n%s", out.String())
		}
	})

	t.Run("inactive when no credentials set", func(t *testing.T) {
		status := inspectSessionStatus(envLookup(map[string]string{}), now)
		if status.valid() || status.state != sessionStateInactive {
			t.Fatalf("expected inactive status, got %+v", status)
		}

		var out bytes.Buffer
		fprintSessionStatus(&out, status)
		if !strings.Contains(out.String(), "Session status: inactive") ||
			!strings.Contains(out.String(), "Credentials: not set") {
			t.Errorf("unexpected inactive output:\n%s", out.String())
		}
	})

	t.Run("incomplete when session token missing", func(t *testing.T) {
		env := map[string]string{
			"AWS_ACCESS_KEY_ID":     "ak",
			"AWS_SECRET_ACCESS_KEY": "sk",
		}
		status := inspectSessionStatus(envLookup(env), now)
		if status.valid() || status.state != sessionStateIncomplete {
			t.Fatalf("expected incomplete status, got %+v", status)
		}

		var out bytes.Buffer
		fprintSessionStatus(&out, status)
		if !strings.Contains(out.String(), "Session status: incomplete") ||
			!strings.Contains(out.String(), "Credentials: incomplete (missing AWS_SESSION_TOKEN)") {
			t.Errorf("unexpected incomplete output:\n%s", out.String())
		}
	})

	t.Run("active without expiration timestamp", func(t *testing.T) {
		env := map[string]string{
			"AWS_ACCESS_KEY_ID":     "ak",
			"AWS_SECRET_ACCESS_KEY": "sk",
			"AWS_SESSION_TOKEN":     "st",
		}
		status := inspectSessionStatus(envLookup(env), now)
		if !status.valid() {
			t.Fatalf("expected valid status without expiration, got %+v", status)
		}

		var out bytes.Buffer
		fprintSessionStatus(&out, status)
		if !strings.Contains(out.String(), "Session status: active (expiration unknown)") {
			t.Errorf("unexpected output:\n%s", out.String())
		}
	})

	t.Run("invalid expiration timestamp", func(t *testing.T) {
		env := map[string]string{
			"AWS_ACCESS_KEY_ID":         "ak",
			"AWS_SECRET_ACCESS_KEY":     "sk",
			"AWS_SESSION_TOKEN":         "st",
			"AWS_CREDENTIAL_EXPIRATION": "not-a-timestamp",
		}
		status := inspectSessionStatus(envLookup(env), now)
		if status.valid() || status.state != sessionStateInvalid {
			t.Fatalf("expected invalid status, got %+v", status)
		}

		var out bytes.Buffer
		fprintSessionStatus(&out, status)
		if !strings.Contains(out.String(), "Session status: invalid") ||
			!strings.Contains(out.String(), "Expires: invalid timestamp (not-a-timestamp)") {
			t.Errorf("unexpected invalid expiration output:\n%s", out.String())
		}
	})
}

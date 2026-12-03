package main

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/fitbeard/radosgw-assume/pkg/duration"
)

type sessionState string

const (
	sessionStateActive     sessionState = "active"
	sessionStateExpired    sessionState = "expired"
	sessionStateInactive   sessionState = "inactive"
	sessionStateIncomplete sessionState = "incomplete"
	sessionStateInvalid    sessionState = "invalid"
)

type sessionStatus struct {
	state             sessionState
	profile           string
	inManagedShell    bool
	endpointURL       string
	caBundle          string
	missingCredVars   []string
	presentCredCount  int
	hasExpiration     bool
	expirationRaw     string
	expirationTime    time.Time
	expirationInvalid bool
	remaining         time.Duration
}

func inspectSessionStatus(getenv func(string) string, now time.Time) sessionStatus {
	status := sessionStatus{
		profile:        getenv("RADOSGW_ASSUME_PROFILE"),
		inManagedShell: getenv("RADOSGW_ASSUME_SHELL") == "1",
		endpointURL:    getenv("AWS_ENDPOINT_URL"),
		caBundle:       getenv("AWS_CA_BUNDLE"),
	}
	if status.profile == "" {
		status.profile = getenv("AWS_PROFILE")
	}

	credVars := []string{
		"AWS_ACCESS_KEY_ID",
		"AWS_SECRET_ACCESS_KEY",
		"AWS_SESSION_TOKEN",
	}
	for _, name := range credVars {
		if getenv(name) != "" {
			status.presentCredCount++
		} else {
			status.missingCredVars = append(status.missingCredVars, name)
		}
	}

	expirationRaw := strings.TrimSpace(getenv("AWS_CREDENTIAL_EXPIRATION"))
	if expirationRaw == "" {
		expirationRaw = strings.TrimSpace(getenv("AWS_SESSION_EXPIRATION"))
	}
	if expirationRaw != "" {
		status.hasExpiration = true
		status.expirationRaw = expirationRaw
		parsed, err := time.Parse(time.RFC3339Nano, expirationRaw)
		if err != nil {
			status.expirationInvalid = true
		} else {
			status.expirationTime = parsed.UTC()
			status.remaining = status.expirationTime.Sub(now.UTC())
		}
	}

	switch {
	case status.presentCredCount == 0:
		status.state = sessionStateInactive
	case len(status.missingCredVars) > 0:
		status.state = sessionStateIncomplete
	case status.expirationInvalid:
		status.state = sessionStateInvalid
	case status.hasExpiration && status.remaining <= 0:
		status.state = sessionStateExpired
	default:
		status.state = sessionStateActive
	}

	return status
}

func (s sessionStatus) valid() bool {
	return s.state == sessionStateActive
}

func fprintSessionStatus(w io.Writer, status sessionStatus) {
	stateLabel := string(status.state)
	if status.state == sessionStateActive && !status.hasExpiration {
		stateLabel = "active (expiration unknown)"
	}
	_, _ = fmt.Fprintf(w, "Session status: %s\n", stateLabel)

	if status.profile != "" {
		_, _ = fmt.Fprintf(w, "Profile: %s\n", status.profile)
	}
	if status.inManagedShell {
		_, _ = fmt.Fprintln(w, "Shell: radosgw-assume shell")
	}
	if status.endpointURL != "" {
		_, _ = fmt.Fprintf(w, "Endpoint: %s\n", status.endpointURL)
	}
	if status.caBundle != "" {
		_, _ = fmt.Fprintf(w, "CA bundle: %s\n", status.caBundle)
	}

	switch {
	case status.presentCredCount == 0:
		_, _ = fmt.Fprintln(w, "Credentials: not set")
	case len(status.missingCredVars) > 0:
		_, _ = fmt.Fprintf(w, "Credentials: incomplete (missing %s)\n", strings.Join(status.missingCredVars, ", "))
	default:
		_, _ = fmt.Fprintln(w, "Credentials: present (access key, secret key, session token)")
	}

	if status.hasExpiration {
		switch {
		case status.expirationInvalid:
			_, _ = fmt.Fprintf(w, "Expires: invalid timestamp (%s)\n", status.expirationRaw)
		case status.remaining <= 0:
			elapsed := (-status.remaining).Truncate(time.Second)
			if elapsed <= 0 {
				_, _ = fmt.Fprintf(w, "Expires: %s (expired just now)\n", status.expirationTime.Format(time.RFC3339))
			} else {
				_, _ = fmt.Fprintf(w, "Expires: %s (expired %s ago)\n", status.expirationTime.Format(time.RFC3339), duration.Format(elapsed))
			}
		default:
			remaining := status.remaining.Truncate(time.Second)
			if remaining <= 0 {
				_, _ = fmt.Fprintf(w, "Expires: %s (in <1s)\n", status.expirationTime.Format(time.RFC3339))
			} else {
				_, _ = fmt.Fprintf(w, "Expires: %s (in %s)\n", status.expirationTime.Format(time.RFC3339), duration.Format(remaining))
			}
		}
	}
}

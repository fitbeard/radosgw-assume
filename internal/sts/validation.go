package sts

import "github.com/fitbeard/radosgw-assume/internal/config"

// ValidateSessionName validates that the session name contains only alphanumeric
// characters and dashes, and doesn't start or end with a dash
func ValidateSessionName(name string) error {
	return config.ValidateSessionName(name)
}

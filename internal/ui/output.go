package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fitbeard/radosgw-assume/internal/config"
)

// ExportFormat identifies the output format for exported temporary credentials.
type ExportFormat string

const (
	// ExportFormatPOSIX emits POSIX shell `export KEY='value'` statements.
	ExportFormatPOSIX ExportFormat = "posix"
	// ExportFormatFish emits Fish shell `set -gx KEY 'value'` statements.
	ExportFormatFish ExportFormat = "fish"
	// ExportFormatDotenv emits `KEY=value` lines suitable for .env files and GITHUB_ENV.
	ExportFormatDotenv ExportFormat = "dotenv"
	// ExportFormatJSON emits a JSON object containing temporary credentials and metadata.
	ExportFormatJSON ExportFormat = "json"
)

// ParseExportFormat validates and normalizes an export format string.
// Empty defaults to ExportFormatPOSIX.
func ParseExportFormat(value string) (ExportFormat, error) {
	switch ExportFormat(value) {
	case "", ExportFormatPOSIX:
		return ExportFormatPOSIX, nil
	case ExportFormatFish:
		return ExportFormatFish, nil
	case ExportFormatDotenv:
		return ExportFormatDotenv, nil
	case ExportFormatJSON:
		return ExportFormatJSON, nil
	default:
		return "", fmt.Errorf("invalid format %q (supported: %s, %s, %s, %s)",
			value, ExportFormatPOSIX, ExportFormatFish, ExportFormatDotenv, ExportFormatJSON)
	}
}

type exportEnvVar struct {
	name  string
	value string
}

type exportJSONDocument struct {
	AccessKeyID     string `json:"AccessKeyId"`
	SecretAccessKey string `json:"SecretAccessKey"`
	SessionToken    string `json:"SessionToken"`
	Expiration      string `json:"Expiration"`
	ProfileName     string `json:"ProfileName,omitempty"`
	EndpointURL     string `json:"EndpointURL,omitempty"`
	AssumedRoleArn  string `json:"AssumedRoleArn,omitempty"`
}

// ShellQuote returns a value that can be safely evaluated by a POSIX shell.
func ShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

// FishQuote returns a value that can be safely evaluated by the Fish shell.
func FishQuote(value string) string {
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `\'`)
	return "'" + escaped + "'"
}

func exportEnvVars(result *config.AssumeRoleResult) []exportEnvVar {
	vars := []exportEnvVar{
		{name: "AWS_ACCESS_KEY_ID", value: result.AccessKeyID},
		{name: "AWS_SECRET_ACCESS_KEY", value: result.SecretAccessKey},
		{name: "AWS_SESSION_TOKEN", value: result.SessionToken},
	}
	// Don't export fake AWS_PROFILE when using environment variables.
	if result.ProfileName != "" && result.ProfileName != "env" {
		vars = append(vars, exportEnvVar{name: "AWS_PROFILE", value: result.ProfileName})
	}
	vars = append(vars,
		exportEnvVar{name: "AWS_CREDENTIAL_EXPIRATION", value: result.Expiration},
		exportEnvVar{name: "AWS_SESSION_EXPIRATION", value: result.Expiration},
	)
	return vars
}

// FprintCredentialsFormat writes temporary credentials to stdout in the
// requested format and optional verbose hints to stderr.
func FprintCredentialsFormat(stdout, stderr io.Writer, result *config.AssumeRoleResult, format ExportFormat, verbose bool) error {
	if result == nil {
		return fmt.Errorf("credentials are missing")
	}
	if format == "" {
		format = ExportFormatPOSIX
	}

	switch format {
	case ExportFormatPOSIX:
		for _, v := range exportEnvVars(result) {
			_, _ = fmt.Fprintf(stdout, "export %s=%s\n", v.name, ShellQuote(v.value))
		}
	case ExportFormatFish:
		for _, v := range exportEnvVars(result) {
			_, _ = fmt.Fprintf(stdout, "set -gx %s %s\n", v.name, FishQuote(v.value))
		}
	case ExportFormatDotenv:
		for _, v := range exportEnvVars(result) {
			if strings.ContainsAny(v.value, "\r\n") {
				return fmt.Errorf("dotenv value for %s cannot contain newline characters", v.name)
			}
			_, _ = fmt.Fprintf(stdout, "%s=%s\n", v.name, v.value)
		}
	case ExportFormatJSON:
		doc := exportJSONDocument{
			AccessKeyID:     result.AccessKeyID,
			SecretAccessKey: result.SecretAccessKey,
			SessionToken:    result.SessionToken,
			Expiration:      result.Expiration,
			EndpointURL:     result.EndpointURL,
			AssumedRoleArn:  result.AssumedRoleArn,
		}
		if result.ProfileName != "" && result.ProfileName != "env" {
			doc.ProfileName = result.ProfileName
		}
		encoded, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return fmt.Errorf("encode credentials JSON: %w", err)
		}
		_, _ = fmt.Fprintf(stdout, "%s\n", encoded)
	default:
		return fmt.Errorf("invalid format %q (supported: %s, %s, %s, %s)",
			format, ExportFormatPOSIX, ExportFormatFish, ExportFormatDotenv, ExportFormatJSON)
	}

	if verbose && stderr != nil {
		fprintExportHints(stderr, result, format)
	}
	return nil
}

func fprintExportHints(stderr io.Writer, result *config.AssumeRoleResult, format ExportFormat) {
	_, _ = fmt.Fprintf(stderr, "# Credentials exported for profile: %s\n", result.ProfileName)
	_, _ = fmt.Fprintf(stderr, "# Valid until: %s\n", result.Expiration)
	switch format {
	case ExportFormatFish:
		if result.ProfileName != "env" {
			_, _ = fmt.Fprintf(stderr, "# Export in fish: radosgw-assume -f fish -p %s | source\n", FishQuote(result.ProfileName))
		} else {
			_, _ = fmt.Fprintln(stderr, "# Export in fish: radosgw-assume -f fish --env | source")
		}
	case ExportFormatPOSIX:
		if result.ProfileName != "env" {
			_, _ = fmt.Fprintf(stderr, "# Export with eval: eval \"$(radosgw-assume -p %s)\"\n", ShellQuote(result.ProfileName))
			_, _ = fmt.Fprintf(stderr, "# Export with source: source <(radosgw-assume -p %s)\n", ShellQuote(result.ProfileName))
		} else {
			_, _ = fmt.Fprintln(stderr, "# Export with eval: eval \"$(radosgw-assume --env)\"")
			_, _ = fmt.Fprintln(stderr, "# Export with source: source <(radosgw-assume --env)")
		}
	}
	if result.EndpointURL != "" {
		_, _ = fmt.Fprintf(stderr, "# Test with: aws s3 ls --endpoint-url=%s\n", result.EndpointURL)
	}
}

// PrintCredentials prints credentials with usage hints (verbose mode)
func PrintCredentials(result *config.AssumeRoleResult) {
	FprintCredentials(os.Stdout, os.Stderr, result)
}

// FprintCredentials writes POSIX credentials to stdout and usage hints to stderr.
func FprintCredentials(stdout, stderr io.Writer, result *config.AssumeRoleResult) {
	_ = FprintCredentialsFormat(stdout, stderr, result, ExportFormatPOSIX, true)
}

// PrintCredentialsOnly prints credentials without hints (clean mode)
func PrintCredentialsOnly(result *config.AssumeRoleResult) {
	FprintCredentialsOnly(os.Stdout, result)
}

// FprintCredentialsOnly writes POSIX credentials without usage hints.
func FprintCredentialsOnly(w io.Writer, result *config.AssumeRoleResult) {
	_ = FprintCredentialsFormat(w, nil, result, ExportFormatPOSIX, false)
}

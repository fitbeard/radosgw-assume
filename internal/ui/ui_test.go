package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/config"

	"charm.land/huh/v2"
)

func TestShellQuote(t *testing.T) {
	tests := map[string]string{
		"":                    "''",
		"plain":               "'plain'",
		"profile with spaces": "'profile with spaces'",
		"$(touch unsafe)":     "'$(touch unsafe)'",
		"single'quote":        "'single'\"'\"'quote'",
	}

	for input, expected := range tests {
		t.Run(input, func(t *testing.T) {
			if result := ShellQuote(input); result != expected {
				t.Errorf("ShellQuote(%q) = %q, want %q", input, result, expected)
			}
		})
	}
}

func TestPrintUsage(t *testing.T) {
	// Test that PrintUsage doesn't panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("PrintUsage() panicked: %v", r)
		}
	}()

	PrintUsage()
}

func TestFprintUsageRequiresProfileFlag(t *testing.T) {
	var output bytes.Buffer
	FprintUsage(&output)

	for _, want := range []string{
		"Usage: radosgw-assume [OPTIONS]",
		"radosgw-assume exec [OPTIONS] -- COMMAND [ARG...]",
		"radosgw-assume shell [OPTIONS]",
		"radosgw-assume credential-process (-p PROFILE | --env) [OPTIONS]",
		"radosgw-assume cache <status|clear>",
		"-p, --profile PROFILE",
		"-c, --config FILE",
		"-f, --format FORMAT",
		"-V, --version",
		"exec                      Run a command with temporary credentials",
		"shell                     Start an interactive shell with temporary credentials",
		"credential-process        Emit AWS process credential provider JSON",
		"cache status              Show a non-secret credential cache summary",
		"cache clear [-p PROFILE]  Remove cached temporary credentials (all or one profile)",
		"--no-cache            Bypass the credential cache",
		"--show-credentials    Allow credential exports to be printed to a terminal",
		"--qr                  Display a QR code during device authentication",
		"--no-prompt",
		"radosgw-assume exec -p myprofile -- aws s3 ls",
		"radosgw-assume shell -p myprofile",
		"radosgw-assume credential-process -p myprofile",
		"radosgw-assume credential-process -d 12h -p myprofile",
		"radosgw-assume cache status",
		"radosgw-assume cache clear",
		"radosgw-assume cache clear -p myprofile",
		"eval \"$(radosgw-assume)\"",
		"eval \"$(radosgw-assume -p myprofile)\"",
		"source <(radosgw-assume)",
		"radosgw-assume --show-credentials -p myprofile",
		"radosgw-assume --show-credentials --env",
		"RADOSGW_OIDC_TOKEN_FILE",
		"RADOSGW_SESSION_DURATION",
		"RADOSGW_OIDC_TOKEN_TYPE",
		"RADOSGW_OIDC_CALLBACK_PORT",
		"RADOSGW_OIDC_AUTH_TIMEOUT",
		"RADOSGW_OIDC_DEVICE_QR",
		"Direct terminal credential exports are skipped",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("FprintUsage() output missing %q", want)
		}
	}
	for _, unwanted := range []string{"[PROFILE]", "radosgw-assume myprofile"} {
		if strings.Contains(output.String(), unwanted) {
			t.Errorf("FprintUsage() output contains obsolete positional usage %q", unwanted)
		}
	}
}

func TestSelectProfileInteractively(t *testing.T) {
	// Test with empty profiles list
	_, err := SelectProfileInteractively([]string{})
	if err == nil {
		t.Error("SelectProfileInteractively() with empty slice should return error")
	}

	// Test error message content
	if !strings.Contains(err.Error(), "no profiles found") {
		t.Errorf("Error message should mention 'no profiles found', got: %s", err.Error())
	}
}

func TestBuildProfileSelectOptions(t *testing.T) {
	t.Run("plain names omit trailing padding", func(t *testing.T) {
		opts := buildProfileSelectOptions([]ProfileOption{
			{Name: "dev"},
			{Name: "production"},
		})
		if len(opts) != 2 {
			t.Fatalf("len(opts) = %d, want 2", len(opts))
		}
		if opts[0].Key != "dev" || opts[0].Value != "dev" {
			t.Errorf("opts[0] = %+v, want plain dev", opts[0])
		}
		if opts[1].Key != "production" || opts[1].Value != "production" {
			t.Errorf("opts[1] = %+v, want plain production", opts[1])
		}
	})

	t.Run("aligned metadata keeps plain profile name as value", func(t *testing.T) {
		opts := buildProfileSelectOptions([]ProfileOption{
			{
				Name:         "dev",
				AuthType:     "device",
				EndpointHost: "rgw-dev.example.com",
				RoleName:     "ReadOnly",
			},
			{
				Name:           "prod-admin",
				AuthType:       "browser",
				EndpointHost:   "rgw.example.com",
				RoleName:       "examples/Admin",
				CacheRemaining: 72*time.Minute + 15*time.Second,
			},
			{
				Name:           "ci",
				AuthType:       "token",
				EndpointHost:   "rgw.example.com",
				RoleName:       "Deploy",
				CacheRemaining: 30 * time.Second,
			},
		})
		if opts[0].Value != "dev" || opts[1].Value != "prod-admin" || opts[2].Value != "ci" {
			t.Fatalf("values should remain plain profile names: %+v", opts)
		}

		want0 := "dev         device   rgw-dev.example.com  ReadOnly"
		want1 := "prod-admin  browser  rgw.example.com      examples/Admin  [cached 1h 12m]"
		want2 := "ci          token    rgw.example.com      Deploy          [cached <1m]"
		if opts[0].Key != want0 {
			t.Errorf("opts[0].Key = %q, want %q", opts[0].Key, want0)
		}
		if opts[1].Key != want1 {
			t.Errorf("opts[1].Key = %q, want %q", opts[1].Key, want1)
		}
		if opts[2].Key != want2 {
			t.Errorf("opts[2].Key = %q, want %q", opts[2].Key, want2)
		}
	})
}

func TestNormalizeSelectionError(t *testing.T) {
	if err := normalizeSelectionError(huh.ErrUserAborted); !errors.Is(err, ErrSelectionCancelled) {
		t.Errorf("normalizeSelectionError() = %v, want ErrSelectionCancelled", err)
	}

	want := errors.New("selection failure")
	if err := normalizeSelectionError(want); !errors.Is(err, want) {
		t.Errorf("normalizeSelectionError() = %v, want original error", err)
	}
}

func TestProfileSelectorCancellationKeys(t *testing.T) {
	keys := newProfileSelectorKeyMap().Quit.Keys()
	for _, want := range []string{"ctrl+c", "esc"} {
		if !slices.Contains(keys, want) {
			t.Errorf("selector quit keys = %v, want %q", keys, want)
		}
	}
}

func TestProfileSelectorHeight(t *testing.T) {
	tests := []struct {
		name         string
		profileCount int
		wantHeight   int
	}{
		{name: "one profile", profileCount: 1, wantHeight: 3},
		{name: "seven profiles", profileCount: 7, wantHeight: 9},
		{name: "ten profiles", profileCount: 10, wantHeight: 12},
		{name: "more than ten profiles", profileCount: 15, wantHeight: 12},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := profileSelectorHeight(test.profileCount); got != test.wantHeight {
				t.Errorf("profileSelectorHeight(%d) = %d, want %d", test.profileCount, got, test.wantHeight)
			}
		})
	}
}

func TestPrintCredentials(t *testing.T) {
	// Test that PrintCredentials doesn't panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("PrintCredentials() panicked: %v", r)
		}
	}()

	result := &config.AssumeRoleResult{
		AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		SessionToken:    "AQoDYXdzEPT//////////wEXAMPLEtc764bNrC9SAPBSM22wDOk4x4HIZ8j4FZTwdQWLWsKWHGBuFqwAeMicRXmxfpSPfIeoIYRqTflfKD8YUuwthAx7mSEI/qkPpKPi/kMcGdQrmGdeehM4IC1NtBmUpp2wUE8phUZampKsburEDy0KPkyQDYwT7WZ0wq5VSXDvp75YU9HFvlRd8Tx6q6fE8YQcHNVXAkiY9q6d+xo0rKwT38xVqr7ZD0u0iPPkUL64lIZbqBAz+scqKmlzm8FDrypNC9Yjc8fPOLn9FX9KSYvKTr4rvx3iSIlTJabIQwj2ICCR/oLxBA==",
		Expiration:      "2023-01-01T12:00:00Z",
		ProfileName:     "test-profile",
		EndpointURL:     "https://test.example.com",
	}

	PrintCredentials(result)
}

func TestFprintCredentialsUsesProfileFlag(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	result := &config.AssumeRoleResult{
		AccessKeyID:     "access-key",
		SecretAccessKey: "secret-key",
		SessionToken:    "session-token",
		Expiration:      "2030-01-01T00:00:00Z",
		ProfileName:     "profile with spaces",
		EndpointURL:     "https://storage.example.com",
	}

	FprintCredentials(&stdout, &stderr, result)
	for _, want := range []string{
		"# Export with eval: eval \"$(radosgw-assume -p 'profile with spaces')\"",
		"# Export with source: source <(radosgw-assume -p 'profile with spaces')",
	} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("FprintCredentials() stderr = %q, want usage hint %q", stderr.String(), want)
		}
	}
}

func TestPrintCredentialsOnly(t *testing.T) {
	// Test that PrintCredentialsOnly doesn't panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("PrintCredentialsOnly() panicked: %v", r)
		}
	}()

	result := &config.AssumeRoleResult{
		AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		SessionToken:    "short-token",
		Expiration:      "2023-01-01T12:00:00Z",
		ProfileName:     "test",
		EndpointURL:     "https://test.example.com",
	}

	PrintCredentialsOnly(result)
}

func TestPrintCredentials_EnvProfile(t *testing.T) {
	// Test behavior when ProfileName is "env"
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("PrintCredentials() with env profile panicked: %v", r)
		}
	}()

	result := &config.AssumeRoleResult{
		AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		SessionToken:    "env-token",
		Expiration:      "2023-01-01T12:00:00Z",
		ProfileName:     "env",
		EndpointURL:     "https://env.example.com",
	}

	PrintCredentials(result)
}

func TestPrintCredentialsOnly_EnvProfile(t *testing.T) {
	// Test behavior when ProfileName is "env"
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("PrintCredentialsOnly() with env profile panicked: %v", r)
		}
	}()

	result := &config.AssumeRoleResult{
		AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		SessionToken:    "env-token",
		Expiration:      "2023-01-01T12:00:00Z",
		ProfileName:     "env",
		EndpointURL:     "https://env.example.com",
	}

	PrintCredentialsOnly(result)
}

func TestFishQuote(t *testing.T) {
	tests := map[string]string{
		"":              "''",
		"plain":         "'plain'",
		"single'quote":  `'single\'quote'`,
		`back\slash`:    `'back\\slash'`,
		`both\'escaped`: `'both\\\'escaped'`,
	}
	for input, want := range tests {
		if got := FishQuote(input); got != want {
			t.Errorf("FishQuote(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestParseExportFormat(t *testing.T) {
	for _, test := range []struct {
		input   string
		want    ExportFormat
		wantErr bool
	}{
		{input: "", want: ExportFormatPOSIX},
		{input: "posix", want: ExportFormatPOSIX},
		{input: "fish", want: ExportFormatFish},
		{input: "dotenv", want: ExportFormatDotenv},
		{input: "json", want: ExportFormatJSON},
		{input: "yaml", wantErr: true},
	} {
		got, err := ParseExportFormat(test.input)
		if (err != nil) != test.wantErr {
			t.Errorf("ParseExportFormat(%q) error = %v, wantErr %v", test.input, err, test.wantErr)
		}
		if got != test.want {
			t.Errorf("ParseExportFormat(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestFprintCredentialsFormat(t *testing.T) {
	result := &config.AssumeRoleResult{
		AccessKeyID:     "AKIA123",
		SecretAccessKey: "secret'\\key",
		SessionToken:    "tok-456",
		Expiration:      "2030-01-01T00:00:00Z",
		ProfileName:     "prod",
		EndpointURL:     "https://storage.example.com",
		AssumedRoleArn:  "arn:aws:sts::123456789012:assumed-role/Role/sess",
	}

	t.Run("fish format escapes quotes and backslashes", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if err := FprintCredentialsFormat(&stdout, &stderr, result, ExportFormatFish, true); err != nil {
			t.Fatalf("FprintCredentialsFormat(fish) error = %v", err)
		}
		for _, want := range []string{
			"set -gx AWS_ACCESS_KEY_ID 'AKIA123'\n",
			`set -gx AWS_SECRET_ACCESS_KEY 'secret\'\\key'` + "\n",
			"set -gx AWS_SESSION_TOKEN 'tok-456'\n",
			"set -gx AWS_PROFILE 'prod'\n",
			"set -gx AWS_CREDENTIAL_EXPIRATION '2030-01-01T00:00:00Z'\n",
			"set -gx AWS_SESSION_EXPIRATION '2030-01-01T00:00:00Z'\n",
		} {
			if !strings.Contains(stdout.String(), want) {
				t.Errorf("fish stdout missing %q:\n%s", want, stdout.String())
			}
		}
		if !strings.Contains(stderr.String(), "# Export in fish: radosgw-assume -f fish -p 'prod' | source") {
			t.Errorf("fish stderr = %q, want fish source hint", stderr.String())
		}
	})

	t.Run("dotenv format emits KEY=VALUE lines without export", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if err := FprintCredentialsFormat(&stdout, &stderr, result, ExportFormatDotenv, false); err != nil {
			t.Fatalf("FprintCredentialsFormat(dotenv) error = %v", err)
		}
		for _, want := range []string{
			"AWS_ACCESS_KEY_ID=AKIA123\n",
			"AWS_SECRET_ACCESS_KEY=secret'\\key\n",
			"AWS_SESSION_TOKEN=tok-456\n",
			"AWS_PROFILE=prod\n",
			"AWS_CREDENTIAL_EXPIRATION=2030-01-01T00:00:00Z\n",
			"AWS_SESSION_EXPIRATION=2030-01-01T00:00:00Z\n",
		} {
			if !strings.Contains(stdout.String(), want) {
				t.Errorf("dotenv stdout missing %q:\n%s", want, stdout.String())
			}
		}
		if strings.Contains(stdout.String(), "export ") {
			t.Errorf("dotenv stdout unexpectedly contains export:\n%s", stdout.String())
		}
		if stderr.Len() != 0 {
			t.Errorf("non-verbose dotenv stderr = %q, want empty", stderr.String())
		}
	})

	t.Run("dotenv rejects values containing newlines", func(t *testing.T) {
		bad := *result
		bad.SessionToken = "line1\nAWS_ADMIN=1"
		var stdout bytes.Buffer
		if err := FprintCredentialsFormat(&stdout, nil, &bad, ExportFormatDotenv, false); err == nil {
			t.Fatal("expected error for newline in dotenv value")
		}
	})

	t.Run("json format emits structured credentials without env ProfileName", func(t *testing.T) {
		envResult := *result
		envResult.ProfileName = "env"
		var stdout bytes.Buffer
		if err := FprintCredentialsFormat(&stdout, nil, &envResult, ExportFormatJSON, false); err != nil {
			t.Fatalf("FprintCredentialsFormat(json) error = %v", err)
		}
		var parsed map[string]any
		if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
			t.Fatalf("invalid JSON output: %v\n%s", err, stdout.String())
		}
		if parsed["AccessKeyId"] != "AKIA123" || parsed["EndpointURL"] != "https://storage.example.com" {
			t.Errorf("unexpected JSON payload: %+v", parsed)
		}
		if _, hasProfile := parsed["ProfileName"]; hasProfile {
			t.Errorf("env JSON payload should omit fake ProfileName: %+v", parsed)
		}
	})
}

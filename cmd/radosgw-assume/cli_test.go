package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/config"
	"github.com/fitbeard/radosgw-assume/internal/credentialcache"
	"github.com/fitbeard/radosgw-assume/internal/credentials"
	"github.com/fitbeard/radosgw-assume/internal/doctor"
	"github.com/fitbeard/radosgw-assume/internal/ui"

	"gopkg.in/ini.v1"
)

func TestCLIRunnerCacheActions(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		configure  func(*cliRunner)
		wantOutput []string
	}{
		{
			name: "status",
			args: []string{"cache", "status"},
			configure: func(runner *cliRunner) {
				runner.inspectCache = func() (credentialcache.Summary, error) {
					return credentialcache.Summary{
						Directory: "/cache/credentials-v1",
						Valid:     2,
						Expired:   1,
						Invalid:   1,
					}, nil
				}
			},
			wantOutput: []string{
				"Credential cache: /cache/credentials-v1",
				"Entries: 4",
				"Valid: 2",
				"Expired: 1",
				"Invalid: 1",
			},
		},
		{
			name: "empty status",
			args: []string{"cache", "status"},
			configure: func(runner *cliRunner) {
				runner.inspectCache = func() (credentialcache.Summary, error) {
					return credentialcache.Summary{Directory: "/cache/credentials-v1"}, nil
				}
			},
			wantOutput: []string{"Credential cache: /cache/credentials-v1", "Entries: 0"},
		},
		{
			name: "status with entry details",
			args: []string{"cache", "status"},
			configure: func(runner *cliRunner) {
				runner.inspectCache = func() (credentialcache.Summary, error) {
					return credentialcache.Summary{
						Directory: "/cache/credentials-v1",
						Valid:     1,
						Expired:   1,
						Entries: []credentialcache.EntrySummary{
							{
								ProfileName: "prod",
								EndpointURL: "https://storage.example.com",
								Expiration:  time.Date(2030, time.January, 1, 0, 45, 0, 0, time.UTC),
								Remaining:   45 * time.Minute,
							},
							{
								ProfileName: "staging",
								EndpointURL: "https://staging.example.com",
								Expiration:  time.Date(2029, time.December, 31, 23, 55, 0, 0, time.UTC),
								Expired:     true,
							},
						},
					}, nil
				}
			},
			wantOutput: []string{
				"Cached profiles:",
				"prod: valid (expires in 45m, 2030-01-01T00:45:00Z) [https://storage.example.com]",
				"staging: expired (at 2029-12-31T23:55:00Z) [https://staging.example.com]",
			},
		},
		{
			name: "clear",
			args: []string{"cache", "clear"},
			configure: func(runner *cliRunner) {
				runner.clearCache = func() (credentialcache.ClearResult, error) {
					return credentialcache.ClearResult{Directory: "/cache/credentials-v1", Removed: 3}, nil
				}
			},
			wantOutput: []string{"Cleared 3 credential cache entries from /cache/credentials-v1"},
		},
		{
			name: "clear profile",
			args: []string{"cache", "clear", "-p", "prod"},
			configure: func(runner *cliRunner) {
				runner.clearCacheProfile = func(profileName string) (credentialcache.ClearResult, error) {
					if profileName != "prod" {
						t.Errorf("clearCacheProfile() profile = %q, want prod", profileName)
					}
					return credentialcache.ClearResult{Directory: "/cache/credentials-v1", Removed: 2}, nil
				}
			},
			wantOutput: []string{"Cleared 2 credential cache entries for profile 'prod' from /cache/credentials-v1"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runner, stdout, stderr := newTestCLIRunner(t)
			test.configure(runner)
			if exitCode := runner.run("radosgw-assume", test.args); exitCode != 0 {
				t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
			}
			for _, want := range test.wantOutput {
				if !strings.Contains(stdout.String(), want) {
					t.Errorf("run() output = %q, want it to contain %q", stdout.String(), want)
				}
			}
			if stderr.Len() != 0 {
				t.Errorf("run() stderr = %q, want empty", stderr.String())
			}
		})
	}
}

func TestCLIRunnerCacheErrors(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		configure func(*cliRunner)
		want      string
	}{
		{
			name: "inspect",
			args: []string{"cache", "status"},
			configure: func(runner *cliRunner) {
				runner.inspectCache = func() (credentialcache.Summary, error) {
					return credentialcache.Summary{}, errors.New("inspect failure")
				}
			},
			want: "Error inspecting credential cache: inspect failure",
		},
		{
			name: "clear",
			args: []string{"cache", "clear"},
			configure: func(runner *cliRunner) {
				runner.clearCache = func() (credentialcache.ClearResult, error) {
					return credentialcache.ClearResult{}, errors.New("clear failure")
				}
			},
			want: "Error clearing credential cache: clear failure",
		},
		{
			name: "clear profile",
			args: []string{"cache", "clear", "-p", "prod"},
			configure: func(runner *cliRunner) {
				runner.clearCacheProfile = func(string) (credentialcache.ClearResult, error) {
					return credentialcache.ClearResult{}, errors.New("profile clear failure")
				}
			},
			want: "Error clearing credential cache: profile clear failure",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runner, stdout, stderr := newTestCLIRunner(t)
			test.configure(runner)
			if exitCode := runner.run("radosgw-assume", test.args); exitCode != 1 {
				t.Errorf("run() exit code = %d, want 1", exitCode)
			}
			if stdout.Len() != 0 {
				t.Errorf("run() stdout = %q, want empty", stdout.String())
			}
			if !strings.Contains(stderr.String(), test.want) {
				t.Errorf("run() stderr = %q, want it to contain %q", stderr.String(), test.want)
			}
		})
	}
}

func TestCLIRunnerInformationalActions(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantOutput string
	}{
		{name: "help", args: []string{"--help"}, wantOutput: "Usage: radosgw-assume"},
		{name: "version", args: []string{"version"}, wantOutput: "Version "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}
			runner := newCLIRunner(stdout, stderr)
			runner.stdoutIsTerminal = true
			if exitCode := runner.run("radosgw-assume", tt.args); exitCode != 0 {
				t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
			}
			if !strings.Contains(stdout.String(), tt.wantOutput) {
				t.Errorf("run() stdout = %q, want it to contain %q", stdout.String(), tt.wantOutput)
			}
			if stderr.Len() != 0 {
				t.Errorf("run() stderr = %q, want empty", stderr.String())
			}
		})
	}
}

func TestCLIRunnerSkipsTerminalCredentialExport(t *testing.T) {
	tests := []struct {
		name        string
		program     string
		args        []string
		wantCommand string
	}{
		{
			name:        "interactive profile",
			program:     "radosgw-assume",
			wantCommand: "'radosgw-assume'",
		},
		{
			name:        "named profile with options",
			program:     "/path/radosgw assume",
			args:        []string{"--verbose", "--profile", "profile with spaces"},
			wantCommand: "'/path/radosgw assume' '--verbose' '--profile' 'profile with spaces'",
		},
		{
			name:        "environment configuration",
			program:     "radosgw-assume",
			args:        []string{"--env"},
			wantCommand: "'radosgw-assume' '--env'",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runner, stdout, stderr := newTestCLIRunner(t)
			runner.stdoutIsTerminal = true

			if exitCode := runner.run(test.program, test.args); exitCode != 1 {
				t.Errorf("run() exit code = %d, want 1", exitCode)
			}
			if stdout.Len() != 0 {
				t.Errorf("run() stdout = %q, want no credential output", stdout.String())
			}
			for _, want := range []string{
				"Credential export skipped to avoid displaying temporary credentials in the terminal.",
				"add --show-credentials",
				"eval \"$(" + test.wantCommand + ")\"",
				"source <(" + test.wantCommand + ")",
				"radosgw-assume exec [OPTIONS] -- COMMAND [ARG...]",
				"radosgw-assume shell [OPTIONS]",
			} {
				if !strings.Contains(stderr.String(), want) {
					t.Errorf("run() stderr = %q, want it to contain %q", stderr.String(), want)
				}
			}
		})
	}
}

func TestCLIRunnerAllowsExplicitTerminalEnvironmentExport(t *testing.T) {
	tests := []struct {
		name    string
		envFlag string
	}{
		{name: "short environment flag", envFlag: "-e"},
		{name: "long environment flag", envFlag: "--env"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runner, stdout, stderr := newTestCLIRunner(t)
			runner.stdoutIsTerminal = true
			profileConfig := &config.ProfileConfig{}
			runner.loadEnvConfig = func() (*config.ProfileConfig, error) {
				return profileConfig, nil
			}
			runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
				if options.ProfileName != "env" || options.ProfileConfig != profileConfig || options.AWSConfig != nil {
					t.Error("getCredentials() received unexpected environment configuration")
				}
				return testAssumeRoleResult("env"), nil
			}

			if exitCode := runner.run("radosgw-assume", []string{test.envFlag, "--show-credentials"}); exitCode != 0 {
				t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
			}
			if !strings.Contains(stdout.String(), "export AWS_ACCESS_KEY_ID='access-key'") {
				t.Errorf("run() stdout = %q, want credential export", stdout.String())
			}
			if strings.Contains(stdout.String(), "AWS_PROFILE") {
				t.Errorf("run() stdout = %q, must not export a synthetic environment profile", stdout.String())
			}
			if stderr.Len() != 0 {
				t.Errorf("run() stderr = %q, want empty", stderr.String())
			}
		})
	}
}

func TestCLIRunnerDefersInteractiveExportFromBackgroundPipe(t *testing.T) {
	runner, stdout, stderr := newTestCLIRunner(t)
	runner.deferInteractiveExport = true

	exitCode := runner.run("/path/radosgw assume", []string{"--verbose", "--duration", "2h"})
	if exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
	}
	want := "eval \"$(RADOSGW_ASSUME_FOREGROUND_EXPORT=1 '/path/radosgw assume' '--verbose' '--duration' '2h')\"\n"
	if stdout.String() != want {
		t.Errorf("run() stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Errorf("run() stderr = %q, want empty", stderr.String())
	}
}

func TestShouldDeferInteractiveExport(t *testing.T) {
	t.Setenv(foregroundExportEnvironment, "")
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	t.Cleanup(func() {
		_ = reader.Close()
		_ = writer.Close()
	})

	if !shouldDeferInteractiveExport(writer, false) {
		t.Error("background named-pipe output should defer interactive export")
	}
	if shouldDeferInteractiveExport(writer, true) {
		t.Error("foreground named-pipe output should not defer interactive export")
	}

	t.Setenv(foregroundExportEnvironment, "1")
	if shouldDeferInteractiveExport(writer, false) {
		t.Error("foreground-export child should not defer recursively")
	}
}

func TestIsTerminalOutputRejectsNonTerminalWriters(t *testing.T) {
	if isTerminalOutput(&bytes.Buffer{}) {
		t.Error("buffer output must not be treated as a terminal")
	}

	nullOutput, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("open null output: %v", err)
	}
	t.Cleanup(func() { _ = nullOutput.Close() })
	if isTerminalOutput(nullOutput) {
		t.Error("null character device must not be treated as a terminal")
	}
}

func TestForegroundExportCanBeSourcedFromZshProcessSubstitution(t *testing.T) {
	exporter := filepath.Join(t.TempDir(), "radosgw-assume-test-exporter")
	exporterScript := "#!/bin/sh\n" +
		"test \"$RADOSGW_ASSUME_FOREGROUND_EXPORT\" = 1 || exit 9\n" +
		"printf \"export RADOSGW_SOURCE_TEST='works'\\n\"\n"
	if err := os.WriteFile(exporter, []byte(exporterScript), 0o700); err != nil {
		t.Fatalf("write exporter: %v", err)
	}

	var wrapper bytes.Buffer
	fprintForegroundExport(&wrapper, exporter, nil)

	shellPath, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh is unavailable")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, shellPath, "-c", `source <(printf '%s\n' "$RADOSGW_TEST_WRAPPER"); printf '%s\n' "$RADOSGW_SOURCE_TEST"`)
	command.Env = append(os.Environ(), "RADOSGW_TEST_WRAPPER="+wrapper.String())
	output, err := command.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("source process substitution did not exit: %v", ctx.Err())
	}
	if err != nil {
		t.Fatalf("source process substitution failed: %v; output: %s", err, output)
	}
	if string(output) != "works\n" {
		t.Errorf("source process substitution output = %q, want works", output)
	}
}

func TestCLIRunnerNamedProfile(t *testing.T) {
	runner, stdout, stderr := newTestCLIRunner(t)
	runner.stdoutIsTerminal = true
	awsConfig := ini.Empty()
	profileConfig := &config.ProfileConfig{RoleSessionName: "config-session"}

	runner.loadAWSConfig = func() (*ini.File, error) {
		return awsConfig, nil
	}
	runner.getProfile = func(profileName string, gotConfig *ini.File) (*config.ProfileConfig, error) {
		if profileName != "version" {
			t.Errorf("getProfile() name = %q, want version", profileName)
		}
		if gotConfig != awsConfig {
			t.Error("getProfile() received a different AWS config")
		}
		return profileConfig, nil
	}
	runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
		if options.ProfileName != "version" {
			t.Errorf("getCredentials() profile = %q, want version", options.ProfileName)
		}
		if options.ProfileConfig != profileConfig || options.AWSConfig != awsConfig {
			t.Error("getCredentials() received unexpected configuration")
		}
		if !options.Verbose {
			t.Error("getCredentials() verbose = false, want true")
		}
		if options.SessionDuration != 2*time.Hour {
			t.Errorf("getCredentials() duration = %v, want 2h", options.SessionDuration)
		}
		if options.ProfileConfig.RoleSessionName != "cli-session" {
			t.Errorf("session name = %q, want CLI override", options.ProfileConfig.RoleSessionName)
		}
		return testAssumeRoleResult("version"), nil
	}

	exitCode := runner.run("radosgw-assume", []string{"--show-credentials", "--verbose", "--duration", "2h", "--session", "cli-session", "--profile", "version"})
	if exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "export AWS_PROFILE='version'") {
		t.Errorf("run() stdout = %q, want profile export", stdout.String())
	}
	if !strings.Contains(stderr.String(), "# Credentials exported for profile: version") {
		t.Errorf("run() stderr = %q, want verbose credential hint", stderr.String())
	}
}

func TestCLIRunnerEnvironmentConfiguration(t *testing.T) {
	runner, stdout, stderr := newTestCLIRunner(t)
	profileConfig := &config.ProfileConfig{}
	wantVerbose := false

	runner.loadEnvConfig = func() (*config.ProfileConfig, error) {
		return profileConfig, nil
	}
	runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
		if options.ProfileName != "env" || options.ProfileConfig != profileConfig || options.AWSConfig != nil {
			t.Error("getCredentials() received unexpected environment configuration")
		}
		if options.Verbose != wantVerbose {
			t.Errorf("getCredentials() verbose = %v, want %v", options.Verbose, wantVerbose)
		}
		if options.SessionDuration != time.Hour {
			t.Errorf("getCredentials() duration = %v, want 1h", options.SessionDuration)
		}
		return testAssumeRoleResult("env"), nil
	}

	if exitCode := runner.run("radosgw-assume", []string{"--env"}); exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
	}
	if strings.Contains(stdout.String(), "AWS_PROFILE") {
		t.Errorf("run() stdout = %q, must not export a synthetic environment profile", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("run() stderr = %q, want empty", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	wantVerbose = true
	if exitCode := runner.run("radosgw-assume", []string{"--env", "--verbose"}); exitCode != 0 {
		t.Fatalf("verbose run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
	}
	if !strings.Contains(stderr.String(), "# Using configuration from environment variables") {
		t.Errorf("verbose run() stderr = %q, want environment configuration message", stderr.String())
	}
}

func TestCLIRunnerCancellation(t *testing.T) {
	runner, stdout, stderr := newTestCLIRunner(t)
	awsConfig := ini.Empty()
	profileConfig := &config.ProfileConfig{}
	runner.loadAWSConfig = func() (*ini.File, error) { return awsConfig, nil }
	runner.getProfile = func(string, *ini.File) (*config.ProfileConfig, error) { return profileConfig, nil }

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	runner.getCredentials = func(gotContext context.Context, _ credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
		if gotContext != ctx {
			t.Error("getCredentials() did not receive the caller context")
		}
		return nil, gotContext.Err()
	}

	if exitCode := runner.runContext(ctx, "radosgw-assume", []string{"--profile", "profile"}); exitCode != 130 {
		t.Errorf("runContext() exit code = %d, want 130", exitCode)
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("cancellation output = (stdout %q, stderr %q), want no output", stdout.String(), stderr.String())
	}
}

func TestCLIRunnerExecCommand(t *testing.T) {
	runner, stdout, stderr := newTestCLIRunner(t)
	runner.stdoutIsTerminal = true
	awsConfig := ini.Empty()
	profileConfig := &config.ProfileConfig{}
	wantResult := testAssumeRoleResult("profile")
	baseEnvironment := []string{
		"PATH=/test/bin",
		"UNRELATED=value",
		"AWS_ACCESS_KEY_ID=stale-access-key",
		"AWS_PROFILE=stale-profile",
		"AWS_ENDPOINT_URL=https://stale.example.com",
		"RADOSGW_OIDC_TOKEN=source-token",
	}

	runner.loadAWSConfig = func() (*ini.File, error) { return awsConfig, nil }
	runner.getProfile = func(profileName string, gotConfig *ini.File) (*config.ProfileConfig, error) {
		if profileName != "profile" || gotConfig != awsConfig {
			t.Errorf("getProfile() = (%q, %p), want profile and test config", profileName, gotConfig)
		}
		return profileConfig, nil
	}
	runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
		if options.ProfileName != "profile" || options.ProfileConfig != profileConfig || options.AWSConfig != awsConfig {
			t.Error("getCredentials() received unexpected configuration")
		}
		if options.Verbose || options.SessionDuration != time.Hour {
			t.Errorf("getCredentials() options = (verbose %v, duration %v)", options.Verbose, options.SessionDuration)
		}
		return wantResult, nil
	}
	runner.environ = func() []string { return baseEnvironment }
	runner.execCommand = func(command, environment []string) error {
		if !reflect.DeepEqual(command, []string{"aws", "s3", "ls", "--recursive"}) {
			t.Errorf("execCommand() command = %v", command)
		}
		assertCommandEnvironment(t, environment, map[string]string{
			"PATH":                      "/test/bin",
			"UNRELATED":                 "value",
			"AWS_ACCESS_KEY_ID":         wantResult.AccessKeyID,
			"AWS_SECRET_ACCESS_KEY":     wantResult.SecretAccessKey,
			"AWS_SESSION_TOKEN":         wantResult.SessionToken,
			"AWS_PROFILE":               wantResult.ProfileName,
			"AWS_ENDPOINT_URL":          wantResult.EndpointURL,
			"AWS_CREDENTIAL_EXPIRATION": wantResult.Expiration,
			"AWS_SESSION_EXPIRATION":    wantResult.Expiration,
		})
		assertEnvironmentMissing(t, environment, "RADOSGW_OIDC_TOKEN")
		return nil
	}

	exitCode := runner.run("radosgw-assume", []string{"exec", "--profile", "profile", "--", "aws", "s3", "ls", "--recursive"})
	if exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("run() stdout = %q, must not print credential exports", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("run() stderr = %q, want empty", stderr.String())
	}
}

func TestCLIRunnerCredentialProcess(t *testing.T) {
	runner, stdout, stderr := newTestCLIRunner(t)
	runner.stdoutIsTerminal = true
	awsConfig := ini.Empty()
	profileConfig := &config.ProfileConfig{RoleSessionName: "config-session"}
	wantResult := testAssumeRoleResult("profile")
	wantNoCache := false
	var authenticationOutput bytes.Buffer
	runner.openTerminal = func() (io.WriteCloser, error) {
		return testWriteCloser{Writer: &authenticationOutput}, nil
	}

	runner.loadAWSConfig = func() (*ini.File, error) { return awsConfig, nil }
	runner.getProfile = func(profileName string, gotConfig *ini.File) (*config.ProfileConfig, error) {
		if profileName != "profile" || gotConfig != awsConfig {
			t.Errorf("getProfile() = (%q, %p), want profile and test config", profileName, gotConfig)
		}
		return profileConfig, nil
	}
	runner.getProcessCredentials = func(_ context.Context, options credentials.ProcessRequestOptions) (*config.AssumeRoleResult, error) {
		if options.ProfileName != "profile" || options.ProfileConfig != profileConfig || options.AWSConfig != awsConfig {
			t.Error("getProcessCredentials() received unexpected configuration")
		}
		if !options.Verbose || options.SessionDuration != 2*time.Hour {
			t.Errorf("getCredentials() options = (verbose %v, duration %v), want true and 2h", options.Verbose, options.SessionDuration)
		}
		if options.ProfileConfig.RoleSessionName != "process-session" {
			t.Errorf("session name = %q, want process-session", options.ProfileConfig.RoleSessionName)
		}
		if options.NoCache != wantNoCache {
			t.Errorf("getProcessCredentials() noCache = %v, want %v", options.NoCache, wantNoCache)
		}
		_, _ = fmt.Fprint(options.Output, "authentication interaction")
		return wantResult, nil
	}

	exitCode := runner.run("radosgw-assume", []string{
		"credential-process", "--profile", "profile", "--verbose", "--duration", "2h", "--session", "process-session",
	})
	if exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("run() stderr = %q, want empty", stderr.String())
	}
	if authenticationOutput.String() != "authentication interaction" {
		t.Errorf("authentication output = %q, want terminal interaction", authenticationOutput.String())
	}

	var output map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &output); err != nil {
		t.Fatalf("credential-process stdout is not valid JSON: %v; output: %s", err, stdout.String())
	}
	want := map[string]any{
		"Version":         float64(1),
		"AccessKeyId":     wantResult.AccessKeyID,
		"SecretAccessKey": wantResult.SecretAccessKey,
		"SessionToken":    wantResult.SessionToken,
		"Expiration":      wantResult.Expiration,
	}
	if !reflect.DeepEqual(output, want) {
		t.Errorf("credential-process output = %#v, want %#v", output, want)
	}

	runner.stdout = cliErrorWriter{}
	stderr.Reset()
	wantNoCache = true
	exitCode = runner.run("radosgw-assume", []string{"credential-process", "--profile", "profile", "--verbose", "--duration", "2h", "--session", "process-session", "--no-cache"})
	if exitCode != 1 {
		t.Errorf("run() with output failure exit code = %d, want 1", exitCode)
	}
	if !strings.Contains(stderr.String(), "Error: write credential process output: write failed") {
		t.Errorf("run() stderr = %q, want output failure", stderr.String())
	}
}

func TestCLIRunnerCredentialProcessFallsBackToStderr(t *testing.T) {
	runner, stdout, stderr := newTestCLIRunner(t)
	runner.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
	runner.getProfile = func(string, *ini.File) (*config.ProfileConfig, error) {
		return &config.ProfileConfig{}, nil
	}
	runner.openTerminal = func() (io.WriteCloser, error) {
		return nil, errors.New("no controlling terminal")
	}
	runner.getProcessCredentials = func(_ context.Context, options credentials.ProcessRequestOptions) (*config.AssumeRoleResult, error) {
		_, _ = fmt.Fprint(options.Output, "authentication interaction")
		return testAssumeRoleResult("profile"), nil
	}

	exitCode := runner.run("radosgw-assume", []string{"credential-process", "--profile", "profile"})
	if exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
	}
	if stderr.String() != "authentication interaction" {
		t.Errorf("run() stderr = %q, want fallback interaction", stderr.String())
	}
	if !json.Valid(stdout.Bytes()) {
		t.Errorf("run() stdout = %q, want valid credential JSON", stdout.String())
	}
}

type cliErrorWriter struct{}

func (cliErrorWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

type testWriteCloser struct {
	io.Writer
}

func (testWriteCloser) Close() error {
	return nil
}

func TestCLIRunnerShell(t *testing.T) {
	runner, stdout, stderr := newTestCLIRunner(t)
	runner.stdoutIsTerminal = true
	awsConfig := ini.Empty()
	profileConfig := &config.ProfileConfig{}
	wantResult := testAssumeRoleResult("profile")
	baseEnvironment := []string{
		"PATH=/test/bin",
		"SHELL=/test/bin/zsh",
		"AWS_PROFILE=stale-profile",
		"RADOSGW_ASSUME_SHELL=stale",
		"RADOSGW_ASSUME_PROFILE=stale-profile",
		"RADOSGW_OIDC_TOKEN=source-token",
	}

	runner.loadAWSConfig = func() (*ini.File, error) { return awsConfig, nil }
	runner.getProfile = func(profileName string, gotConfig *ini.File) (*config.ProfileConfig, error) {
		if profileName != "profile" || gotConfig != awsConfig {
			t.Errorf("getProfile() = (%q, %p), want profile and test config", profileName, gotConfig)
		}
		return profileConfig, nil
	}
	runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
		if options.ProfileName != "profile" || options.ProfileConfig != profileConfig || options.AWSConfig != awsConfig {
			t.Error("getCredentials() received unexpected configuration")
		}
		if options.Verbose || options.SessionDuration != time.Hour {
			t.Errorf("getCredentials() options = (verbose %v, duration %v)", options.Verbose, options.SessionDuration)
		}
		return wantResult, nil
	}
	runner.environ = func() []string { return baseEnvironment }
	runner.execCommand = func(command, environment []string) error {
		if !reflect.DeepEqual(command, []string{"/test/bin/zsh", "-i"}) {
			t.Errorf("execCommand() command = %v", command)
		}
		assertCommandEnvironment(t, environment, map[string]string{
			"PATH":                        "/test/bin",
			"SHELL":                       "/test/bin/zsh",
			"AWS_ACCESS_KEY_ID":           wantResult.AccessKeyID,
			"AWS_SECRET_ACCESS_KEY":       wantResult.SecretAccessKey,
			"AWS_SESSION_TOKEN":           wantResult.SessionToken,
			"AWS_PROFILE":                 wantResult.ProfileName,
			"AWS_ENDPOINT_URL":            wantResult.EndpointURL,
			"AWS_CREDENTIAL_EXPIRATION":   wantResult.Expiration,
			"AWS_SESSION_EXPIRATION":      wantResult.Expiration,
			"RADOSGW_ASSUME_SHELL":        "1",
			"RADOSGW_ASSUME_PROFILE":      wantResult.ProfileName,
			"RADOSGW_ASSUME_PROMPT_LABEL": "rgw:profile",
		})
		assertEnvironmentMissing(t, environment, "RADOSGW_OIDC_TOKEN")
		return nil
	}

	exitCode := runner.run("radosgw-assume", []string{"shell", "--profile", "profile"})
	if exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("run() stdout = %q, must not print credential exports", stdout.String())
	}
	for _, want := range []string{
		"# Entering RadosGW shell for profile: profile",
		"# Credentials valid until: " + wantResult.Expiration,
		"# Prompt marker: [rgw:profile]",
		"# Type 'exit' or press Ctrl+D to return.",
	} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("run() stderr = %q, want it to contain %q", stderr.String(), want)
		}
	}
}

func TestCredentialEnvironmentKeepsRealEnvironmentProfile(t *testing.T) {
	result := testAssumeRoleResult("env")
	environment := credentialEnvironment([]string{
		"AWS_PROFILE=existing-profile",
		"AWS_ACCESS_KEY_ID=stale-access-key",
		"RADOSGW_OIDC_TOKEN=source-token",
		"RADOSGW_OIDC_TOKEN_FILE=/var/run/secrets/token",
	}, result)

	assertCommandEnvironment(t, environment, map[string]string{
		"AWS_PROFILE":               "existing-profile",
		"AWS_ACCESS_KEY_ID":         result.AccessKeyID,
		"AWS_SECRET_ACCESS_KEY":     result.SecretAccessKey,
		"AWS_SESSION_TOKEN":         result.SessionToken,
		"AWS_ENDPOINT_URL":          result.EndpointURL,
		"AWS_CREDENTIAL_EXPIRATION": result.Expiration,
		"AWS_SESSION_EXPIRATION":    result.Expiration,
	})
	assertEnvironmentMissing(t, environment, "RADOSGW_OIDC_TOKEN")
	assertEnvironmentMissing(t, environment, "RADOSGW_OIDC_TOKEN_FILE")
}

func assertCommandEnvironment(t *testing.T, environment []string, want map[string]string) {
	t.Helper()

	values := make(map[string]string, len(environment))
	counts := make(map[string]int, len(environment))
	for _, variable := range environment {
		name, value, found := strings.Cut(variable, "=")
		if !found {
			t.Errorf("environment entry %q has no '='", variable)
			continue
		}
		values[name] = value
		counts[name]++
	}
	for name, wantValue := range want {
		if values[name] != wantValue {
			t.Errorf("environment %s = %q, want %q", name, values[name], wantValue)
		}
		if counts[name] != 1 {
			t.Errorf("environment contains %d entries for %s, want 1", counts[name], name)
		}
	}
}

func assertEnvironmentMissing(t *testing.T, environment []string, name string) {
	t.Helper()

	for _, variable := range environment {
		variableName, _, _ := strings.Cut(variable, "=")
		if variableName == name {
			t.Errorf("environment unexpectedly contains %s", name)
		}
	}
}

func TestCLIRunnerInteractiveProfile(t *testing.T) {
	runner, _, stderr := newTestCLIRunner(t)
	awsConfig := ini.Empty()
	profileConfig := &config.ProfileConfig{}

	runner.loadAWSConfig = func() (*ini.File, error) { return awsConfig, nil }
	runner.getProfiles = func(gotConfig *ini.File) []string {
		if gotConfig != awsConfig {
			t.Error("getProfiles() received a different AWS config")
		}
		return []string{"first", "selected"}
	}
	runner.inspectCache = func() (credentialcache.Summary, error) { return credentialcache.Summary{}, nil }
	runner.selectProfile = func(options []ui.ProfileOption) (string, error) {
		var names []string
		for _, opt := range options {
			names = append(names, opt.Name)
		}
		if strings.Join(names, ",") != "first,selected" {
			t.Errorf("selectProfile() profiles = %v", names)
		}
		return "selected", nil
	}
	runner.getProfile = func(profileName string, _ *ini.File) (*config.ProfileConfig, error) {
		if profileName != "selected" {
			t.Errorf("getProfile() name = %q, want selected", profileName)
		}
		return profileConfig, nil
	}
	runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
		return testAssumeRoleResult(options.ProfileName), nil
	}

	if exitCode := runner.run("radosgw-assume", nil); exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
	}
}

func TestCLIRunnerInteractiveCancellation(t *testing.T) {
	runner, stdout, stderr := newTestCLIRunner(t)
	runner.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
	runner.getProfiles = func(*ini.File) []string { return []string{"profile"} }
	runner.inspectCache = func() (credentialcache.Summary, error) { return credentialcache.Summary{}, nil }
	runner.selectProfile = func([]ui.ProfileOption) (string, error) { return "", ui.ErrSelectionCancelled }

	if exitCode := runner.run("radosgw-assume", nil); exitCode != 0 {
		t.Errorf("run() exit code = %d, want 0", exitCode)
	}
	if stdout.Len() != 0 {
		t.Errorf("run() stdout = %q, want empty", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("run() stderr = %q, want empty", stderr.String())
	}
}

func TestCLIRunnerFailures(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		configure   func(*cliRunner)
		wantMessage string
	}{
		{
			name:        "argument parsing",
			args:        []string{"--unknown"},
			configure:   func(_ *cliRunner) {},
			wantMessage: "Error: unknown flag '--unknown'",
		},
		{
			name: "environment config",
			args: []string{"--env"},
			configure: func(r *cliRunner) {
				r.loadEnvConfig = func() (*config.ProfileConfig, error) { return nil, errors.New("env failure") }
			},
			wantMessage: "Error loading configuration from environment variables: env failure",
		},
		{
			name: "AWS config",
			configure: func(r *cliRunner) {
				r.loadAWSConfig = func() (*ini.File, error) { return nil, errors.New("config failure") }
			},
			wantMessage: "Error loading AWS config: config failure",
		},
		{
			name: "no profiles",
			configure: func(r *cliRunner) {
				r.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
				r.getProfiles = func(*ini.File) []string { return nil }
			},
			wantMessage: "No RadosGW profiles found in AWS config file",
		},
		{
			name: "interactive selector",
			configure: func(r *cliRunner) {
				r.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
				r.getProfiles = func(*ini.File) []string { return []string{"profile"} }
				r.inspectCache = func() (credentialcache.Summary, error) { return credentialcache.Summary{}, nil }
				r.selectProfile = func([]ui.ProfileOption) (string, error) { return "", errors.New("selection failure") }
			},
			wantMessage: "Error: selection failure",
		},
		{
			name: "named profile",
			args: []string{"--profile", "missing"},
			configure: func(r *cliRunner) {
				r.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
				r.getProfile = func(string, *ini.File) (*config.ProfileConfig, error) { return nil, errors.New("profile failure") }
			},
			wantMessage: "Error: profile failure",
		},
		{
			name: "credential acquisition",
			args: []string{"--profile", "profile"},
			configure: func(r *cliRunner) {
				r.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
				r.getProfile = func(string, *ini.File) (*config.ProfileConfig, error) { return &config.ProfileConfig{}, nil }
				r.getCredentials = func(context.Context, credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
					return nil, errors.New("credential failure")
				}
			},
			wantMessage: "Error: credential failure",
		},
		{
			name: "command execution",
			args: []string{"exec", "--profile", "profile", "--", "command"},
			configure: func(r *cliRunner) {
				r.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
				r.getProfile = func(string, *ini.File) (*config.ProfileConfig, error) { return &config.ProfileConfig{}, nil }
				r.getCredentials = func(context.Context, credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
					return testAssumeRoleResult("profile"), nil
				}
				r.environ = func() []string { return nil }
				r.execCommand = func([]string, []string) error { return errors.New("execution failure") }
			},
			wantMessage: "Error: execution failure",
		},
		{
			name: "shell execution",
			args: []string{"shell", "--profile", "profile"},
			configure: func(r *cliRunner) {
				r.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
				r.getProfile = func(string, *ini.File) (*config.ProfileConfig, error) { return &config.ProfileConfig{}, nil }
				r.getCredentials = func(context.Context, credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
					return testAssumeRoleResult("profile"), nil
				}
				r.environ = func() []string { return []string{"SHELL=/bin/sh"} }
				r.execCommand = func([]string, []string) error { return errors.New("shell failure") }
			},
			wantMessage: "Error: shell failure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner, stdout, stderr := newTestCLIRunner(t)
			tt.configure(runner)
			if exitCode := runner.run("radosgw-assume", tt.args); exitCode != 1 {
				t.Errorf("run() exit code = %d, want 1", exitCode)
			}
			if stdout.Len() != 0 {
				t.Errorf("run() stdout = %q, want empty", stdout.String())
			}
			if !strings.Contains(stderr.String(), tt.wantMessage) {
				t.Errorf("run() stderr = %q, want it to contain %q", stderr.String(), tt.wantMessage)
			}
		})
	}
}

func TestCLIRunnerExplicitConfigFile(t *testing.T) {
	runner, _, stderr := newTestCLIRunner(t)
	awsConfig := ini.Empty()
	profileConfig := &config.ProfileConfig{EndpointURL: "https://storage.example.com", RoleArn: "arn:role"}
	var loadedPath string
	var executedEnv []string

	runner.loadAWSConfigFromPath = func(path string) (*ini.File, error) {
		loadedPath = path
		return awsConfig, nil
	}
	runner.getProfile = func(name string, gotConfig *ini.File) (*config.ProfileConfig, error) {
		if name != "myprofile" || gotConfig != awsConfig {
			t.Errorf("getProfile(%q, %p) unexpected", name, gotConfig)
		}
		return profileConfig, nil
	}
	runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
		return testAssumeRoleResult(options.ProfileName), nil
	}
	runner.environ = func() []string { return []string{"PATH=/usr/bin"} }
	runner.execCommand = func(command, environment []string) error {
		executedEnv = environment
		return nil
	}

	exitCode := runner.run("radosgw-assume", []string{"exec", "--config", "/tmp/custom-aws.ini", "-p", "myprofile", "--", "aws", "s3", "ls"})
	if exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
	}
	if loadedPath != "/tmp/custom-aws.ini" {
		t.Errorf("loadAWSConfigFromPath() path = %q, want /tmp/custom-aws.ini", loadedPath)
	}
	if got := environmentValue(executedEnv, "AWS_CONFIG_FILE"); got != "/tmp/custom-aws.ini" {
		t.Errorf("exec child AWS_CONFIG_FILE = %q, want /tmp/custom-aws.ini", got)
	}
}

func TestCLIRunnerCABundleOverrideAndPropagation(t *testing.T) {
	runner, _, stderr := newTestCLIRunner(t)
	awsConfig := ini.Empty()
	profileConfig := &config.ProfileConfig{
		EndpointURL: "https://storage.example.com",
		RoleArn:     "arn:role",
		CABundle:    "/etc/ssl/profile-ca.pem",
	}
	var requestedCABundle string
	var executedEnv []string

	runner.getenv = func(key string) string {
		if key == "AWS_CA_BUNDLE" {
			return "/etc/ssl/env-ca.pem"
		}
		return ""
	}
	runner.loadAWSConfig = func() (*ini.File, error) { return awsConfig, nil }
	runner.getProfile = func(string, *ini.File) (*config.ProfileConfig, error) { return profileConfig, nil }
	runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
		requestedCABundle = options.ProfileConfig.CABundle
		result := testAssumeRoleResult(options.ProfileName)
		result.CABundle = options.ProfileConfig.CABundle
		return result, nil
	}
	runner.environ = func() []string { return []string{"PATH=/usr/bin"} }
	runner.execCommand = func(_, environment []string) error {
		executedEnv = environment
		return nil
	}

	exitCode := runner.run("radosgw-assume", []string{"exec", "-p", "myprofile", "--", "aws", "s3", "ls"})
	if exitCode != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr: %s", exitCode, stderr.String())
	}
	if requestedCABundle != "/etc/ssl/env-ca.pem" {
		t.Errorf("ProfileConfig.CABundle = %q, want /etc/ssl/env-ca.pem", requestedCABundle)
	}
	if got := environmentValue(executedEnv, "AWS_CA_BUNDLE"); got != "/etc/ssl/env-ca.pem" {
		t.Errorf("exec child AWS_CA_BUNDLE = %q, want /etc/ssl/env-ca.pem", got)
	}
}

func newTestCLIRunner(t *testing.T) (*cliRunner, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	runner := &cliRunner{
		stdout: stdout,
		stderr: stderr,
		getenv: func(string) string { return "" },
		loadAWSConfig: func() (*ini.File, error) {
			t.Fatal("unexpected loadAWSConfig() call")
			return nil, nil
		},
		loadAWSConfigFromPath: func(string) (*ini.File, error) {
			t.Fatal("unexpected loadAWSConfigFromPath() call")
			return nil, nil
		},
		loadEnvConfig: func() (*config.ProfileConfig, error) {
			t.Fatal("unexpected loadEnvConfig() call")
			return nil, nil
		},
		getProfiles: func(*ini.File) []string {
			t.Fatal("unexpected getProfiles() call")
			return nil
		},
		getProfile: func(string, *ini.File) (*config.ProfileConfig, error) {
			t.Fatal("unexpected getProfile() call")
			return nil, nil
		},
		selectProfile: func([]ui.ProfileOption) (string, error) {
			t.Fatal("unexpected selectProfile() call")
			return "", nil
		},
		getCredentials: func(context.Context, credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
			t.Fatal("unexpected getCredentials() call")
			return nil, nil
		},
		getProcessCredentials: func(context.Context, credentials.ProcessRequestOptions) (*config.AssumeRoleResult, error) {
			t.Fatal("unexpected getProcessCredentials() call")
			return nil, nil
		},
		inspectCache: func() (credentialcache.Summary, error) {
			t.Fatal("unexpected inspectCache() call")
			return credentialcache.Summary{}, nil
		},
		clearCache: func() (credentialcache.ClearResult, error) {
			t.Fatal("unexpected clearCache() call")
			return credentialcache.ClearResult{}, nil
		},
		clearCacheProfile: func(string) (credentialcache.ClearResult, error) {
			t.Fatal("unexpected clearCacheProfile() call")
			return credentialcache.ClearResult{}, nil
		},
		openTerminal: func() (io.WriteCloser, error) {
			t.Fatal("unexpected openTerminal() call")
			return nil, nil
		},
		environ: func() []string {
			t.Fatal("unexpected environ() call")
			return nil
		},
		execCommand: func([]string, []string) error {
			t.Fatal("unexpected execCommand() call")
			return nil
		},
	}
	return runner, stdout, stderr
}

func TestCLIRunnerQRFlagEnablesDeviceQR(t *testing.T) {
	runner, stdout, stderr := newTestCLIRunner(t)
	awsConfig := ini.Empty()
	runner.loadAWSConfig = func() (*ini.File, error) { return awsConfig, nil }
	runner.getProfile = func(profileName string, _ *ini.File) (*config.ProfileConfig, error) {
		if profileName != "device" {
			t.Errorf("profile = %q, want device", profileName)
		}
		return &config.ProfileConfig{
			EndpointURL:         "https://storage.example.com",
			RoleArn:             "arn:aws:iam::123456789012:role/TestRole",
			RadosGWOIDCDeviceQR: config.DeviceQRFalse,
		}, nil
	}
	var gotDeviceQR config.DeviceQR
	runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
		gotDeviceQR = options.ProfileConfig.RadosGWOIDCDeviceQR
		return testAssumeRoleResult(options.ProfileName), nil
	}

	exitCode := runner.run("radosgw-assume", []string{"-p", "device", "--qr"})
	if exitCode != 0 {
		t.Fatalf("run() exitCode = %d, want 0 (stderr=%q)", exitCode, stderr.String())
	}
	if gotDeviceQR != config.DeviceQRTrue {
		t.Errorf("ProfileConfig.RadosGWOIDCDeviceQR = %q, want %q", gotDeviceQR, config.DeviceQRTrue)
	}
	if !strings.Contains(stdout.String(), "export AWS_ACCESS_KEY_ID=") {
		t.Errorf("stdout = %q, want credential exports", stdout.String())
	}
}

func TestCLIRunnerSessionDurationPrecedence(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		profile      *config.ProfileConfig
		wantDuration time.Duration
	}{
		{
			name: "uses profile duration_seconds when -d omitted",
			args: []string{"-p", "prod"},
			profile: &config.ProfileConfig{
				EndpointURL:     "https://storage.example.com",
				RoleArn:         "arn:aws:iam::123456789012:role/TestRole",
				DurationSeconds: "7200",
			},
			wantDuration: 2 * time.Hour,
		},
		{
			name: "explicit -d 1h overrides profile duration_seconds",
			args: []string{"-p", "prod", "-d", "1h"},
			profile: &config.ProfileConfig{
				EndpointURL:     "https://storage.example.com",
				RoleArn:         "arn:aws:iam::123456789012:role/TestRole",
				DurationSeconds: "7200",
			},
			wantDuration: time.Hour,
		},
		{
			name: "defers to source_profile inheritance when unset on child",
			args: []string{"-p", "derived"},
			profile: &config.ProfileConfig{
				RoleArn:       "arn:aws:iam::123456789012:role/TestRole",
				SourceProfile: "base",
			},
			wantDuration: 0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runner, _, stderr := newTestCLIRunner(t)
			runner.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
			runner.getProfile = func(string, *ini.File) (*config.ProfileConfig, error) { return test.profile, nil }
			var gotDuration time.Duration
			runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
				gotDuration = options.SessionDuration
				return testAssumeRoleResult(options.ProfileName), nil
			}

			exitCode := runner.run("radosgw-assume", test.args)
			if exitCode != 0 {
				t.Fatalf("run() exitCode = %d, want 0 (stderr=%q)", exitCode, stderr.String())
			}
			if gotDuration != test.wantDuration {
				t.Errorf("SessionDuration = %v, want %v", gotDuration, test.wantDuration)
			}
		})
	}
}

func TestCLIRunnerSharedCacheOptions(t *testing.T) {
	tests := []struct {
		name            string
		args            []string
		useEnv          bool
		wantNoCache     bool
		wantFallbackErr bool
	}{
		{
			name:            "profile export uses shared cache by default",
			args:            []string{"-p", "prod"},
			wantNoCache:     false,
			wantFallbackErr: true,
		},
		{
			name:            "profile export honors --no-cache",
			args:            []string{"-p", "prod", "--no-cache"},
			wantNoCache:     true,
			wantFallbackErr: true,
		},
		{
			name:            "exec uses shared cache by default",
			args:            []string{"exec", "-p", "prod", "--", "aws", "s3", "ls"},
			wantNoCache:     false,
			wantFallbackErr: true,
		},
		{
			name:            "exec honors --no-cache",
			args:            []string{"exec", "-p", "prod", "--no-cache", "--", "aws", "s3", "ls"},
			wantNoCache:     true,
			wantFallbackErr: true,
		},
		{
			name:            "env export disables disk cache by default",
			args:            []string{"--env"},
			useEnv:          true,
			wantNoCache:     true,
			wantFallbackErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runner, _, stderr := newTestCLIRunner(t)
			profile := &config.ProfileConfig{
				EndpointURL: "https://storage.example.com",
				RoleArn:     "arn:aws:iam::123456789012:role/TestRole",
			}
			if test.useEnv {
				runner.loadEnvConfig = func() (*config.ProfileConfig, error) { return profile, nil }
			} else {
				runner.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
				runner.getProfile = func(string, *ini.File) (*config.ProfileConfig, error) { return profile, nil }
			}
			runner.environ = func() []string { return nil }
			runner.execCommand = func([]string, []string) error { return nil }

			var got credentials.CachedRequestOptions
			runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
				got = options
				return testAssumeRoleResult(options.ProfileName), nil
			}

			exitCode := runner.run("radosgw-assume", test.args)
			if exitCode != 0 {
				t.Fatalf("run() exitCode = %d, want 0 (stderr=%q)", exitCode, stderr.String())
			}
			if got.NoCache != test.wantNoCache {
				t.Errorf("NoCache = %v, want %v", got.NoCache, test.wantNoCache)
			}
			if got.FallbackOnError != test.wantFallbackErr {
				t.Errorf("FallbackOnError = %v, want %v", got.FallbackOnError, test.wantFallbackErr)
			}
		})
	}
}

func TestCLIRunnerExportFormatsAndTerminalGuard(t *testing.T) {
	t.Run("fish format guarded on terminal without --show-credentials", func(t *testing.T) {
		runner, stdout, stderr := newTestCLIRunner(t)
		runner.stdoutIsTerminal = true

		exitCode := runner.run("radosgw-assume", []string{"-p", "prod", "-f", "fish"})
		if exitCode != 1 {
			t.Fatalf("run() exitCode = %d, want 1", exitCode)
		}
		if stdout.Len() != 0 {
			t.Errorf("stdout = %q, want empty on terminal guard", stdout.String())
		}
		if !strings.Contains(stderr.String(), "| source") {
			t.Errorf("stderr = %q, want fish source hint", stderr.String())
		}
	})

	t.Run("json format guarded on terminal without --show-credentials", func(t *testing.T) {
		runner, stdout, stderr := newTestCLIRunner(t)
		runner.stdoutIsTerminal = true

		exitCode := runner.run("radosgw-assume", []string{"-p", "prod", "--format", "json"})
		if exitCode != 1 {
			t.Fatalf("run() exitCode = %d, want 1", exitCode)
		}
		if stdout.Len() != 0 {
			t.Errorf("stdout = %q, want empty on terminal guard", stdout.String())
		}
		if !strings.Contains(stderr.String(), "--show-credentials") {
			t.Errorf("stderr = %q, want --show-credentials hint", stderr.String())
		}
	})

	t.Run("non-posix interactive export does not emit POSIX eval deferral", func(t *testing.T) {
		runner, stdout, stderr := newTestCLIRunner(t)
		runner.deferInteractiveExport = true
		runner.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
		runner.getProfiles = func(*ini.File) []string { return []string{"prod"} }
		runner.inspectCache = func() (credentialcache.Summary, error) { return credentialcache.Summary{}, nil }
		runner.selectProfile = func([]ui.ProfileOption) (string, error) { return "prod", nil }
		runner.getProfile = func(string, *ini.File) (*config.ProfileConfig, error) {
			return &config.ProfileConfig{
				EndpointURL: "https://storage.example.com",
				RoleArn:     "arn:aws:iam::123456789012:role/TestRole",
			}, nil
		}
		runner.getCredentials = func(_ context.Context, options credentials.CachedRequestOptions) (*config.AssumeRoleResult, error) {
			return testAssumeRoleResult(options.ProfileName), nil
		}

		exitCode := runner.run("radosgw-assume", []string{"-f", "fish"})
		if exitCode != 0 {
			t.Fatalf("run() exitCode = %d, want 0 (stderr=%q)", exitCode, stderr.String())
		}
		if !strings.Contains(stdout.String(), "set -gx AWS_ACCESS_KEY_ID 'access-key'") {
			t.Errorf("stdout = %q, want fish set -gx output", stdout.String())
		}
		if strings.Contains(stdout.String(), "eval ") {
			t.Errorf("stdout = %q, must not emit POSIX eval deferral for fish format", stdout.String())
		}
	})
}

func TestCLIRunnerDoctorAction(t *testing.T) {
	t.Run("passing doctor report exits 0", func(t *testing.T) {
		runner, stdout, stderr := newTestCLIRunner(t)
		runner.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
		runner.getProfile = func(name string, _ *ini.File) (*config.ProfileConfig, error) {
			return &config.ProfileConfig{
				EndpointURL: "https://storage.example.com",
				RoleArn:     "arn:aws:iam:::role/ReadOnly",
			}, nil
		}
		var gotOptions doctor.Options
		runner.runDoctor = func(_ context.Context, options doctor.Options) doctor.Report {
			gotOptions = options
			return doctor.Report{
				Target: "profile 'prod'",
				Checks: []doctor.CheckResult{
					{Name: "config", Status: doctor.StatusPass, Summary: "ok", Details: []string{"detail=1"}},
				},
			}
		}

		exitCode := runner.run("radosgw-assume", []string{"doctor", "-p", "prod", "-v"})
		if exitCode != 0 {
			t.Fatalf("run() exitCode = %d, want 0 (stderr=%q)", exitCode, stderr.String())
		}
		if gotOptions.ProfileName != "prod" || gotOptions.UseEnv {
			t.Errorf("unexpected doctor options: %+v", gotOptions)
		}
		if !strings.Contains(stdout.String(), "[PASS] config: ok") || !strings.Contains(stdout.String(), "detail=1") {
			t.Errorf("unexpected doctor stdout:\n%s", stdout.String())
		}
	})

	t.Run("failing doctor report exits 1", func(t *testing.T) {
		runner, stdout, stderr := newTestCLIRunner(t)
		runner.loadEnvConfig = func() (*config.ProfileConfig, error) {
			return &config.ProfileConfig{EndpointURL: "https://storage.example.com", RoleArn: "arn:aws:iam:::role/ReadOnly"}, nil
		}
		runner.runDoctor = func(_ context.Context, options doctor.Options) doctor.Report {
			if !options.UseEnv || options.ProfileName != "env" {
				t.Errorf("unexpected env doctor options: %+v", options)
			}
			return doctor.Report{
				Target: "environment configuration (--env)",
				Checks: []doctor.CheckResult{
					{Name: "endpoint", Status: doctor.StatusFail, Summary: "connection refused"},
				},
			}
		}

		exitCode := runner.run("radosgw-assume", []string{"doctor", "--env"})
		if exitCode != 1 {
			t.Fatalf("run() exitCode = %d, want 1 (stderr=%q)", exitCode, stderr.String())
		}
		if !strings.Contains(stdout.String(), "[FAIL] endpoint: connection refused") {
			t.Errorf("unexpected doctor stdout:\n%s", stdout.String())
		}
	})
}

func TestCLIRunnerStatusAction(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)

	t.Run("active session exits 0", func(t *testing.T) {
		runner, stdout, stderr := newTestCLIRunner(t)
		runner.now = func() time.Time { return now }
		env := map[string]string{
			"AWS_ACCESS_KEY_ID":         "AKIA123",
			"AWS_SECRET_ACCESS_KEY":     "secret-key",
			"AWS_SESSION_TOKEN":         "session-token",
			"AWS_CREDENTIAL_EXPIRATION": "2026-12-03T10:00:00Z",
			"AWS_PROFILE":               "prod",
		}
		runner.getenv = func(key string) string { return env[key] }

		exitCode := runner.run("radosgw-assume", []string{"status"})
		if exitCode != 0 {
			t.Fatalf("run() exitCode = %d, want 0 (stderr=%q)", exitCode, stderr.String())
		}
		if !strings.Contains(stdout.String(), "Session status: active") ||
			!strings.Contains(stdout.String(), "Expires: 2026-12-03T10:00:00Z (in 1h)") {
			t.Errorf("unexpected status stdout:\n%s", stdout.String())
		}
	})

	t.Run("missing or expired session exits 1", func(t *testing.T) {
		runner, stdout, stderr := newTestCLIRunner(t)
		runner.now = func() time.Time { return now }
		runner.getenv = func(string) string { return "" }

		exitCode := runner.run("radosgw-assume", []string{"status"})
		if exitCode != 1 {
			t.Fatalf("run() exitCode = %d, want 1 (stderr=%q)", exitCode, stderr.String())
		}
		if !strings.Contains(stdout.String(), "Session status: inactive") {
			t.Errorf("unexpected inactive stdout:\n%s", stdout.String())
		}
	})
}

func TestCLIRunnerCompletionActions(t *testing.T) {
	t.Run("completion emits script for shell", func(t *testing.T) {
		runner, stdout, stderr := newTestCLIRunner(t)
		exitCode := runner.run("radosgw-assume", []string{"completion", "zsh"})
		if exitCode != 0 {
			t.Fatalf("run() exitCode = %d, want 0 (stderr=%q)", exitCode, stderr.String())
		}
		if !strings.Contains(stdout.String(), "#compdef radosgw-assume") {
			t.Errorf("unexpected zsh completion output:\n%s", stdout.String())
		}
	})

	t.Run("__complete-profiles lists sorted profiles from default config", func(t *testing.T) {
		runner, stdout, stderr := newTestCLIRunner(t)
		runner.loadAWSConfig = func() (*ini.File, error) { return ini.Empty(), nil }
		runner.getProfiles = func(*ini.File) []string { return []string{"dev", "prod"} }

		exitCode := runner.run("radosgw-assume", []string{"__complete-profiles"})
		if exitCode != 0 {
			t.Fatalf("run() exitCode = %d, want 0 (stderr=%q)", exitCode, stderr.String())
		}
		if stdout.String() != "dev\nprod\n" {
			t.Errorf("stdout = %q, want %q", stdout.String(), "dev\nprod\n")
		}
	})

	t.Run("__complete-profiles respects -c config path and fails silently on error", func(t *testing.T) {
		runner, stdout, stderr := newTestCLIRunner(t)
		var loadedPath string
		runner.loadAWSConfigFromPath = func(path string) (*ini.File, error) {
			loadedPath = path
			return nil, errors.New("missing file")
		}

		exitCode := runner.run("radosgw-assume", []string{"__complete-profiles", "-c", "/tmp/missing.ini"})
		if exitCode != 0 {
			t.Fatalf("run() exitCode = %d, want 0 on silent completion fallback", exitCode)
		}
		if loadedPath != "/tmp/missing.ini" {
			t.Errorf("loadedPath = %q, want /tmp/missing.ini", loadedPath)
		}
		if stdout.Len() != 0 || stderr.Len() != 0 {
			t.Errorf("expected silent completion fallback, got stdout=%q stderr=%q", stdout.String(), stderr.String())
		}
	})
}

func testAssumeRoleResult(profileName string) *config.AssumeRoleResult {
	return &config.AssumeRoleResult{
		AccessKeyID:     "access-key",
		SecretAccessKey: "secret-key",
		SessionToken:    "session-token",
		Expiration:      "2030-01-01T00:00:00Z",
		ProfileName:     profileName,
		EndpointURL:     "https://storage.example.com",
	}
}

package main

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/ui"
)

func TestParseCLIArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want cliOptions
	}{
		{
			name: "defaults",
			want: cliOptions{sessionDuration: time.Hour},
		},
		{
			name: "all run options",
			args: []string{"--profile", "profile", "--config", "/tmp/aws-config", "--verbose", "--qr", "--duration", "2h", "--session", "test-session"},
			want: cliOptions{
				profileName:        "profile",
				configFile:         "/tmp/aws-config",
				verbose:            true,
				deviceQR:           true,
				sessionDuration:    2 * time.Hour,
				sessionDurationSet: true,
				sessionName:        "test-session",
			},
		},
		{
			name: "short options",
			args: []string{"-p", "profile", "-c", "/tmp/aws-config", "-v", "-d", "3600", "-s", "test-session"},
			want: cliOptions{
				profileName:        "profile",
				configFile:         "/tmp/aws-config",
				verbose:            true,
				sessionDuration:    time.Hour,
				sessionDurationSet: true,
				sessionName:        "test-session",
			},
		},
		{
			name: "inline equals options",
			args: []string{"--profile=profile", "--config=/tmp/aws-config", "--duration=2h", "--session=test-session"},
			want: cliOptions{
				profileName:        "profile",
				configFile:         "/tmp/aws-config",
				sessionDuration:    2 * time.Hour,
				sessionDurationSet: true,
				sessionName:        "test-session",
			},
		},
		{
			name: "short inline equals options",
			args: []string{"-p=profile", "-c=/tmp/aws-config", "-d=3600", "-s=test-session"},
			want: cliOptions{
				profileName:        "profile",
				configFile:         "/tmp/aws-config",
				sessionDuration:    time.Hour,
				sessionDurationSet: true,
				sessionName:        "test-session",
			},
		},
		{
			name: "environment options",
			args: []string{"-v", "-e", "--show-credentials"},
			want: cliOptions{verbose: true, useEnv: true, showCredentials: true, sessionDuration: time.Hour},
		},
		{
			name: "help",
			args: []string{"--help"},
			want: cliOptions{action: actionHelp, sessionDuration: time.Hour},
		},
		{
			name: "version",
			args: []string{"version"},
			want: cliOptions{action: actionVersion, sessionDuration: time.Hour},
		},
		{
			name: "version help",
			args: []string{"version", "--help"},
			want: cliOptions{action: actionHelp, sessionDuration: time.Hour},
		},
		{
			name: "short version flag",
			args: []string{"-V"},
			want: cliOptions{action: actionVersion, sessionDuration: time.Hour},
		},
		{
			name: "long version flag",
			args: []string{"--version"},
			want: cliOptions{action: actionVersion, sessionDuration: time.Hour},
		},
		{
			name: "version flag help",
			args: []string{"--version", "-h"},
			want: cliOptions{action: actionHelp, sessionDuration: time.Hour},
		},
		{
			name: "profile named version",
			args: []string{"--profile", "version"},
			want: cliOptions{profileName: "version", sessionDuration: time.Hour},
		},
		{
			name: "exec with profile",
			args: []string{"exec", "--profile", "profile", "--", "aws", "s3", "ls", "--recursive"},
			want: cliOptions{
				action:          actionExec,
				profileName:     "profile",
				sessionDuration: time.Hour,
				command:         []string{"aws", "s3", "ls", "--recursive"},
			},
		},
		{
			name: "exec with interactive profile",
			args: []string{"exec", "--", "version"},
			want: cliOptions{action: actionExec, sessionDuration: time.Hour, command: []string{"version"}},
		},
		{
			name: "exec with environment configuration",
			args: []string{"exec", "--env", "--verbose", "--", "command", "--command-flag"},
			want: cliOptions{
				action:          actionExec,
				verbose:         true,
				useEnv:          true,
				sessionDuration: time.Hour,
				command:         []string{"command", "--command-flag"},
			},
		},
		{
			name: "exec help",
			args: []string{"exec", "--help"},
			want: cliOptions{action: actionHelp, sessionDuration: time.Hour},
		},
		{
			name: "shell with profile",
			args: []string{"shell", "--profile", "profile", "--duration", "2h"},
			want: cliOptions{
				action:             actionShell,
				profileName:        "profile",
				sessionDuration:    2 * time.Hour,
				sessionDurationSet: true,
			},
		},
		{
			name: "shell with interactive profile",
			args: []string{"shell"},
			want: cliOptions{action: actionShell, sessionDuration: time.Hour},
		},
		{
			name: "shell with environment configuration",
			args: []string{"shell", "--env", "--verbose", "--no-prompt"},
			want: cliOptions{
				action:          actionShell,
				verbose:         true,
				useEnv:          true,
				noPrompt:        true,
				sessionDuration: time.Hour,
			},
		},
		{
			name: "shell help",
			args: []string{"shell", "--help"},
			want: cliOptions{action: actionHelp, sessionDuration: time.Hour},
		},
		{
			name: "credential process with profile",
			args: []string{"credential-process", "--profile", "profile", "--duration", "2h", "--verbose"},
			want: cliOptions{
				action:             actionCredentialProcess,
				profileName:        "profile",
				verbose:            true,
				sessionDuration:    2 * time.Hour,
				sessionDurationSet: true,
			},
		},
		{
			name: "credential process with environment configuration",
			args: []string{"credential-process", "--env"},
			want: cliOptions{action: actionCredentialProcess, useEnv: true, sessionDuration: time.Hour},
		},
		{
			name: "run without cache",
			args: []string{"--profile", "profile", "--no-cache"},
			want: cliOptions{profileName: "profile", noCache: true, sessionDuration: time.Hour},
		},
		{
			name: "run with fish format",
			args: []string{"-p", "profile", "-f", "fish"},
			want: cliOptions{profileName: "profile", exportFormat: ui.ExportFormatFish, sessionDuration: time.Hour},
		},
		{
			name: "run with inline json format",
			args: []string{"-p", "profile", "--format=json"},
			want: cliOptions{profileName: "profile", exportFormat: ui.ExportFormatJSON, sessionDuration: time.Hour},
		},
		{
			name: "exec without cache",
			args: []string{"exec", "--profile", "profile", "--no-cache", "--", "aws", "s3", "ls"},
			want: cliOptions{
				action:          actionExec,
				profileName:     "profile",
				noCache:         true,
				sessionDuration: time.Hour,
				command:         []string{"aws", "s3", "ls"},
			},
		},
		{
			name: "shell without cache",
			args: []string{"shell", "--profile", "profile", "--no-cache"},
			want: cliOptions{
				action:          actionShell,
				profileName:     "profile",
				noCache:         true,
				sessionDuration: time.Hour,
			},
		},
		{
			name: "credential process without cache",
			args: []string{"credential-process", "--profile", "profile", "--no-cache"},
			want: cliOptions{action: actionCredentialProcess, profileName: "profile", noCache: true, sessionDuration: time.Hour},
		},
		{
			name: "credential process help",
			args: []string{"credential-process", "--help"},
			want: cliOptions{action: actionHelp, sessionDuration: time.Hour},
		},
		{
			name: "cache status",
			args: []string{"cache", "status"},
			want: cliOptions{action: actionCacheStatus, sessionDuration: time.Hour},
		},
		{
			name: "cache clear",
			args: []string{"cache", "clear"},
			want: cliOptions{action: actionCacheClear, sessionDuration: time.Hour},
		},
		{
			name: "cache clear with profile",
			args: []string{"cache", "clear", "-p", "prod"},
			want: cliOptions{action: actionCacheClear, profileName: "prod", sessionDuration: time.Hour},
		},
		{
			name: "cache clear with inline profile",
			args: []string{"cache", "clear", "--profile=prod"},
			want: cliOptions{action: actionCacheClear, profileName: "prod", sessionDuration: time.Hour},
		},
		{
			name: "cache help",
			args: []string{"cache", "--help"},
			want: cliOptions{action: actionHelp, sessionDuration: time.Hour},
		},
		{
			name: "cache subcommand help",
			args: []string{"cache", "status", "--help"},
			want: cliOptions{action: actionHelp, sessionDuration: time.Hour},
		},
		{
			name: "doctor default",
			args: []string{"doctor"},
			want: cliOptions{action: actionDoctor, sessionDuration: time.Hour},
		},
		{
			name: "doctor profile verbose config",
			args: []string{"doctor", "-p", "prod", "-c", "/tmp/aws.ini", "-v"},
			want: cliOptions{action: actionDoctor, profileName: "prod", configFile: "/tmp/aws.ini", verbose: true, sessionDuration: time.Hour},
		},
		{
			name: "doctor env",
			args: []string{"doctor", "--env", "--verbose"},
			want: cliOptions{action: actionDoctor, useEnv: true, verbose: true, sessionDuration: time.Hour},
		},
		{
			name: "doctor help",
			args: []string{"doctor", "--help"},
			want: cliOptions{action: actionHelp, sessionDuration: time.Hour},
		},
		{
			name: "status",
			args: []string{"status"},
			want: cliOptions{action: actionStatus, sessionDuration: time.Hour},
		},
		{
			name: "status help",
			args: []string{"status", "--help"},
			want: cliOptions{action: actionHelp, sessionDuration: time.Hour},
		},
		{
			name: "completion bash",
			args: []string{"completion", "bash"},
			want: cliOptions{action: actionCompletion, completionShell: completionShellBash, sessionDuration: time.Hour},
		},
		{
			name: "completion zsh",
			args: []string{"completion", "zsh"},
			want: cliOptions{action: actionCompletion, completionShell: completionShellZsh, sessionDuration: time.Hour},
		},
		{
			name: "completion fish",
			args: []string{"completion", "fish"},
			want: cliOptions{action: actionCompletion, completionShell: completionShellFish, sessionDuration: time.Hour},
		},
		{
			name: "completion help",
			args: []string{"completion", "--help"},
			want: cliOptions{action: actionHelp, sessionDuration: time.Hour},
		},
		{
			name: "complete profiles default",
			args: []string{"__complete-profiles"},
			want: cliOptions{action: actionCompleteProfiles, sessionDuration: time.Hour},
		},
		{
			name: "complete profiles with config",
			args: []string{"__complete-profiles", "-c", "/tmp/aws.ini"},
			want: cliOptions{action: actionCompleteProfiles, configFile: "/tmp/aws.ini", sessionDuration: time.Hour},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCLIArguments("radosgw-assume", tt.args)
			if err != nil {
				t.Fatalf("parseCLIArguments() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseCLIArguments() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseCLIArgumentsErrors(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantMessage string
	}{
		{name: "duration value missing", args: []string{"--duration"}, wantMessage: "duration flag requires a value\nUsage: custom-name -d 1h [-p PROFILE]"},
		{name: "qr flag rejects inline value", args: []string{"--qr=true"}, wantMessage: "flag '--qr' does not accept a value"},
		{name: "cache clear missing profile value", args: []string{"cache", "clear", "-p"}, wantMessage: "profile flag requires a value"},
		{name: "cache clear empty profile value", args: []string{"cache", "clear", "--profile="}, wantMessage: "profile name cannot be empty"},
		{name: "cache clear duplicate profile", args: []string{"cache", "clear", "-p", "a", "-p", "b"}, wantMessage: "profile flag specified more than once"},
		{name: "duration malformed", args: []string{"--duration", "tomorrow"}, wantMessage: "invalid duration 'tomorrow'"},
		{name: "duration too short", args: []string{"--duration", "1m"}, wantMessage: "duration cannot be less than 15 minutes"},
		{name: "session value missing", args: []string{"--session"}, wantMessage: "session name flag requires a value\nUsage: custom-name -s my-session [-p PROFILE]"},
		{name: "session invalid", args: []string{"--session", "not_valid"}, wantMessage: "invalid session name 'not_valid'"},
		{name: "profile value missing", args: []string{"--profile"}, wantMessage: "profile flag requires a value"},
		{name: "profile value is another flag", args: []string{"--profile", "--verbose"}, wantMessage: "profile flag requires a value"},
		{name: "profile empty", args: []string{"--profile", ""}, wantMessage: "profile name cannot be empty"},
		{name: "profile repeated", args: []string{"--profile", "first", "-p", "second"}, wantMessage: "profile flag specified more than once"},
		{name: "profile and environment", args: []string{"--profile", "profile", "--env"}, wantMessage: "--env and --profile cannot be used together"},
		{name: "config value missing", args: []string{"--config"}, wantMessage: "config flag requires a value"},
		{name: "config value is another flag", args: []string{"--config", "--verbose"}, wantMessage: "config flag requires a value"},
		{name: "config empty", args: []string{"--config", ""}, wantMessage: "config file path cannot be empty"},
		{name: "config repeated", args: []string{"--config", "/first", "-c", "/second"}, wantMessage: "config flag specified more than once"},
		{name: "config and environment", args: []string{"--config", "/tmp/aws.ini", "--env"}, wantMessage: "--env and --config cannot be used together"},
		{name: "unknown flag", args: []string{"--unknown"}, wantMessage: "unknown flag '--unknown'"},
		{name: "positional profile", args: []string{"profile"}, wantMessage: "unexpected argument 'profile': select a profile with -p or --profile"},
		{name: "version with options", args: []string{"version", "--verbose"}, wantMessage: "unexpected argument 'version'"},
		{name: "version flag with extra arg", args: []string{"--version", "--verbose"}, wantMessage: "unexpected argument '--verbose'"},
		{name: "inline empty profile", args: []string{"--profile="}, wantMessage: "profile name cannot be empty"},
		{name: "inline empty config", args: []string{"--config="}, wantMessage: "config file path cannot be empty"},
		{name: "inline empty duration", args: []string{"--duration="}, wantMessage: "duration flag requires a value"},
		{name: "inline empty session", args: []string{"--session="}, wantMessage: "invalid session name ''"},
		{name: "boolean flag with inline value", args: []string{"--verbose=true"}, wantMessage: "flag '--verbose' does not accept a value"},
		{name: "exec missing delimiter and command", args: []string{"exec", "--profile", "profile"}, wantMessage: "exec requires a command after '--'"},
		{name: "exec missing command", args: []string{"exec", "--profile", "profile", "--"}, wantMessage: "exec requires a command after '--'"},
		{name: "exec command without delimiter", args: []string{"exec", "--profile", "profile", "aws", "s3", "ls"}, wantMessage: "unexpected exec argument 'aws': command must follow '--'"},
		{name: "delimiter without exec", args: []string{"--profile", "profile", "--", "aws"}, wantMessage: "unexpected argument '--'"},
		{name: "exec profile and environment", args: []string{"exec", "--profile", "profile", "--env", "--", "aws"}, wantMessage: "--env and --profile cannot be used together"},
		{name: "shell positional argument", args: []string{"shell", "command"}, wantMessage: "unexpected shell argument 'command'"},
		{name: "shell delimiter", args: []string{"shell", "--"}, wantMessage: "unexpected argument '--'"},
		{name: "shell profile and environment", args: []string{"shell", "--profile", "profile", "--env"}, wantMessage: "--env and --profile cannot be used together"},
		{name: "prompt option without shell", args: []string{"--no-prompt"}, wantMessage: "--no-prompt can only be used with the shell command"},
		{name: "prompt option with exec", args: []string{"exec", "--no-prompt", "--", "aws"}, wantMessage: "--no-prompt can only be used with the shell command"},
		{name: "show credentials with exec", args: []string{"exec", "--show-credentials", "--", "aws"}, wantMessage: "--show-credentials can only be used with the default export action"},
		{name: "format with exec", args: []string{"exec", "-f", "json", "--", "aws"}, wantMessage: "--format can only be used with the default export action"},
		{name: "format with shell", args: []string{"shell", "--format", "fish"}, wantMessage: "--format can only be used with the default export action"},
		{name: "format with credential process", args: []string{"credential-process", "-p", "profile", "-f", "dotenv"}, wantMessage: "--format can only be used with the default export action"},
		{name: "format value missing", args: []string{"--format"}, wantMessage: "format flag requires a value"},
		{name: "format unsupported", args: []string{"--format", "yaml"}, wantMessage: "invalid format \"yaml\""},
		{name: "show credentials with shell", args: []string{"shell", "--show-credentials"}, wantMessage: "--show-credentials can only be used with the default export action"},
		{name: "credential process missing configuration", args: []string{"credential-process"}, wantMessage: "credential-process requires -p/--profile or --env"},
		{name: "credential process positional profile", args: []string{"credential-process", "profile"}, wantMessage: "unexpected credential-process argument 'profile'"},
		{name: "credential process delimiter", args: []string{"credential-process", "--"}, wantMessage: "unexpected argument '--'"},
		{name: "credential process prompt option", args: []string{"credential-process", "-p", "profile", "--no-prompt"}, wantMessage: "--no-prompt can only be used with the shell command"},
		{name: "credential process show credentials option", args: []string{"credential-process", "-p", "profile", "--show-credentials"}, wantMessage: "--show-credentials can only be used with the default export action"},
		{name: "cache command missing", args: []string{"cache"}, wantMessage: "cache requires 'status' or 'clear'"},
		{name: "cache command unknown", args: []string{"cache", "prune"}, wantMessage: "unknown cache command 'prune'"},
		{name: "cache status argument", args: []string{"cache", "status", "extra"}, wantMessage: "unexpected cache argument 'extra'"},
		{name: "cache clear flag", args: []string{"cache", "clear", "--verbose"}, wantMessage: "unexpected cache argument '--verbose'"},
		{name: "doctor env and profile", args: []string{"doctor", "--env", "-p", "prod"}, wantMessage: "--env and --profile cannot be used together"},
		{name: "doctor env and config", args: []string{"doctor", "--env", "-c", "/tmp/aws.ini"}, wantMessage: "--env and --config cannot be used together"},
		{name: "doctor duplicate profile", args: []string{"doctor", "-p", "a", "-p", "b"}, wantMessage: "profile flag specified more than once"},
		{name: "doctor unknown flag", args: []string{"doctor", "--format", "json"}, wantMessage: "unexpected doctor argument '--format'"},
		{name: "doctor positional arg", args: []string{"doctor", "prod"}, wantMessage: "unexpected doctor argument 'prod'"},
		{name: "status unexpected argument", args: []string{"status", "-p", "prod"}, wantMessage: "unexpected status argument '-p'"},
		{name: "completion missing shell", args: []string{"completion"}, wantMessage: "completion requires a shell name"},
		{name: "completion unknown shell", args: []string{"completion", "tcsh"}, wantMessage: "unsupported shell \"tcsh\""},
		{name: "completion extra arg", args: []string{"completion", "bash", "extra"}, wantMessage: "unexpected completion argument 'extra'"},
		{name: "complete profiles unknown flag", args: []string{"__complete-profiles", "-p", "prod"}, wantMessage: "unexpected __complete-profiles argument '-p'"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCLIArguments("custom-name", tt.args)
			if err == nil {
				t.Fatal("parseCLIArguments() expected an error")
			}
			if !reflect.DeepEqual(got, cliOptions{}) {
				t.Errorf("parseCLIArguments() options = %+v on error, want zero value", got)
			}
			if !strings.Contains(err.Error(), tt.wantMessage) {
				t.Errorf("parseCLIArguments() error = %q, want it to contain %q", err, tt.wantMessage)
			}
		})
	}
}

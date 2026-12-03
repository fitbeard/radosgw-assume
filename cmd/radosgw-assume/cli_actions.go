package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/config"
	"github.com/fitbeard/radosgw-assume/internal/credentialcache"
	"github.com/fitbeard/radosgw-assume/internal/credentials"
	"github.com/fitbeard/radosgw-assume/internal/doctor"
	"github.com/fitbeard/radosgw-assume/internal/ui"
	"github.com/fitbeard/radosgw-assume/internal/version"
	"github.com/fitbeard/radosgw-assume/pkg/duration"

	"gopkg.in/ini.v1"
)

type cliProfile struct {
	name          string
	profileConfig *config.ProfileConfig
	awsConfig     *ini.File
}

func (r *cliRunner) runStandaloneAction(options cliOptions) (int, bool) {
	switch options.action {
	case actionHelp:
		ui.FprintUsage(r.stdout)
		return 0, true
	case actionVersion:
		version.FprintVersion(r.stdout)
		return 0, true
	case actionCacheStatus:
		summary, err := r.inspectCache()
		if err != nil {
			_, _ = fmt.Fprintf(r.stderr, "Error inspecting credential cache: %v\n", err)
			return 1, true
		}
		fprintCacheStatus(r.stdout, summary)
		return 0, true
	case actionCacheClear:
		var result credentialcache.ClearResult
		var err error
		if options.profileName != "" {
			result, err = r.clearCacheProfile(options.profileName)
		} else {
			result, err = r.clearCache()
		}
		if err != nil {
			_, _ = fmt.Fprintf(r.stderr, "Error clearing credential cache: %v\n", err)
			return 1, true
		}
		if options.profileName != "" {
			_, _ = fmt.Fprintf(r.stdout, "Cleared %d credential cache entries for profile '%s' from %s\n", result.Removed, options.profileName, result.Directory)
		} else {
			_, _ = fmt.Fprintf(r.stdout, "Cleared %d credential cache entries from %s\n", result.Removed, result.Directory)
		}
		return 0, true
	case actionStatus:
		nowFn := r.now
		if nowFn == nil {
			nowFn = time.Now
		}
		status := inspectSessionStatus(r.getenv, nowFn())
		fprintSessionStatus(r.stdout, status)
		if !status.valid() {
			return 1, true
		}
		return 0, true
	case actionCompletion:
		if err := fprintCompletionScript(r.stdout, options.completionShell); err != nil {
			_, _ = fmt.Fprintf(r.stderr, "Error generating completion script: %v\n", err)
			return 1, true
		}
		return 0, true
	case actionCompleteProfiles:
		var awsConfig *ini.File
		var err error
		if options.configFile != "" {
			awsConfig, err = r.loadAWSConfigFromPath(options.configFile)
		} else {
			awsConfig, err = r.loadAWSConfig()
		}
		if err != nil {
			// Silently emit no completions so tab-completion never corrupts
			// an interactive shell prompt when AWS config is missing/unreadable.
			return 0, true
		}
		for _, name := range r.getProfiles(awsConfig) {
			_, _ = fmt.Fprintln(r.stdout, name)
		}
		return 0, true
	default:
		return 0, false
	}
}

func (r *cliRunner) loadCLIProfile(options cliOptions) (*cliProfile, int) {
	profileName := options.profileName
	var profileConfig *config.ProfileConfig
	var awsConfig *ini.File
	var err error

	if options.useEnv {
		profileConfig, err = r.loadEnvConfig()
		if err != nil {
			_, _ = fmt.Fprintf(r.stderr, "Error loading configuration from environment variables: %v\n", err)
			return nil, 1
		}
		profileName = "env"
		if options.verbose {
			_, _ = fmt.Fprintln(r.stderr, "# Using configuration from environment variables")
		}
	} else {
		if options.configFile != "" {
			awsConfig, err = r.loadAWSConfigFromPath(options.configFile)
		} else {
			awsConfig, err = r.loadAWSConfig()
		}
		if err != nil {
			_, _ = fmt.Fprintf(r.stderr, "Error loading AWS config: %v\n", err)
			return nil, 1
		}

		if profileName == "" {
			profiles := r.getProfiles(awsConfig)
			if len(profiles) == 0 {
				_, _ = fmt.Fprintln(r.stderr, "No RadosGW profiles found in AWS config file")
				return nil, 1
			}

			profileOptions := buildProfileOptions(profiles, awsConfig, !options.noCache, r.inspectCache)
			profileName, err = r.selectProfile(profileOptions)
			if err != nil {
				if errors.Is(err, ui.ErrSelectionCancelled) {
					return nil, 0
				}
				_, _ = fmt.Fprintf(r.stderr, "Error: %v\n", err)
				return nil, 1
			}
		}

		profileConfig, err = r.getProfile(profileName, awsConfig)
		if err != nil {
			_, _ = fmt.Fprintf(r.stderr, "Error: %v\n", err)
			return nil, 1
		}
	}

	if options.sessionName != "" {
		profileConfig.RoleSessionName = options.sessionName
	}
	if options.deviceQR {
		profileConfig.RadosGWOIDCDeviceQR = config.DeviceQRTrue
	}
	if caBundle := r.getenv("AWS_CA_BUNDLE"); caBundle != "" {
		profileConfig.CABundle = caBundle
	}

	return &cliProfile{name: profileName, profileConfig: profileConfig, awsConfig: awsConfig}, 0
}

func (r *cliRunner) runDoctorAction(ctx context.Context, options cliOptions, profile *cliProfile) int {
	report := r.runDoctor(ctx, doctor.Options{
		ProfileName:   profile.name,
		ProfileConfig: profile.profileConfig,
		AWSConfig:     profile.awsConfig,
		UseEnv:        options.useEnv,
	})
	if errors.Is(ctx.Err(), context.Canceled) {
		return 130
	}
	doctor.FprintReport(r.stdout, report, options.verbose)
	if !report.OK() {
		return 1
	}
	return 0
}

func (r *cliRunner) acquireCredentials(ctx context.Context, options cliOptions, profile *cliProfile) (*config.AssumeRoleResult, error) {
	sessionDuration := options.sessionDuration
	if !options.sessionDurationSet {
		if configured := profile.profileConfig.EffectiveSessionDuration(); configured != "" {
			parsed, err := config.ParseSessionDuration(configured)
			if err != nil {
				return nil, err
			}
			sessionDuration = parsed
		} else if profile.profileConfig.SourceProfile != "" {
			sessionDuration = 0
		}
	}

	if options.action == actionCredentialProcess {
		authenticationOutput := r.stderr
		terminal, terminalErr := r.openTerminal()
		if terminalErr == nil && terminal != nil {
			defer func() { _ = terminal.Close() }()
			authenticationOutput = terminal
		}
		return r.getProcessCredentials(ctx, credentials.ProcessRequestOptions{
			RequestOptions: credentials.RequestOptions{
				ProfileName:     profile.name,
				ProfileConfig:   profile.profileConfig,
				AWSConfig:       profile.awsConfig,
				Verbose:         options.verbose,
				SessionDuration: sessionDuration,
				Output:          authenticationOutput,
			},
			NoCache: options.noCache,
		})
	}
	return r.getCredentials(ctx, credentials.CachedRequestOptions{
		RequestOptions: credentials.RequestOptions{
			ProfileName:     profile.name,
			ProfileConfig:   profile.profileConfig,
			AWSConfig:       profile.awsConfig,
			Verbose:         options.verbose,
			SessionDuration: sessionDuration,
			Output:          r.stderr,
		},
		NoCache:         options.noCache || options.useEnv,
		FallbackOnError: true,
	})
}

func (r *cliRunner) reportCredentialError(err error) int {
	if errors.Is(err, context.Canceled) {
		return 130
	}
	_, _ = fmt.Fprintf(r.stderr, "Error: %v\n", err)
	return 1
}

func (r *cliRunner) runCredentialAction(options cliOptions, result *config.AssumeRoleResult) int {
	switch options.action {
	case actionExec:
		return r.runExecAction(options, result)
	case actionShell:
		return r.runShellAction(options, result)
	case actionCredentialProcess:
		if err := ui.FprintCredentialProcess(r.stdout, result); err != nil {
			_, _ = fmt.Fprintf(r.stderr, "Error: %v\n", err)
			return 1
		}
		return 0
	default:
		if err := ui.FprintCredentialsFormat(r.stdout, r.stderr, result, options.exportFormat, options.verbose); err != nil {
			_, _ = fmt.Fprintf(r.stderr, "Error: %v\n", err)
			return 1
		}
		return 0
	}
}

func (r *cliRunner) runExecAction(options cliOptions, result *config.AssumeRoleResult) int {
	environment := credentialEnvironment(r.environ(), result)
	if options.configFile != "" {
		environment = environmentWithOverrides(environment, []string{"AWS_CONFIG_FILE=" + options.configFile})
	}
	if err := r.execCommand(options.command, environment); err != nil {
		_, _ = fmt.Fprintf(r.stderr, "Error: %v\n", err)
		return 1
	}
	return 0
}

func (r *cliRunner) runShellAction(options cliOptions, result *config.AssumeRoleResult) int {
	environment := shellEnvironment(r.environ(), result)
	if options.configFile != "" {
		environment = environmentWithOverrides(environment, []string{"AWS_CONFIG_FILE=" + options.configFile})
	}
	launch, err := prepareInteractiveShell(environment, !options.noPrompt)
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr, "Error preparing interactive shell: %v\n", err)
		return 1
	}
	defer launch.cleanup()

	_, _ = fmt.Fprintf(r.stderr, "# Entering RadosGW shell for profile: %s\n", result.ProfileName)
	_, _ = fmt.Fprintf(r.stderr, "# Credentials valid until: %s\n", result.Expiration)
	if launch.promptModified {
		_, _ = fmt.Fprintf(r.stderr, "# Prompt marker: [%s]\n", promptLabel(result.ProfileName))
	}
	_, _ = fmt.Fprintln(r.stderr, "# Type 'exit' or press Ctrl+D to return.")
	if err := r.execCommand(launch.command, launch.environment); err != nil {
		_, _ = fmt.Fprintf(r.stderr, "Error: %v\n", err)
		return 1
	}
	return 0
}

func fprintCacheStatus(w io.Writer, summary credentialcache.Summary) {
	_, _ = fmt.Fprintf(w, "Credential cache: %s\n", summary.Directory)
	_, _ = fmt.Fprintf(w, "Entries: %d\n", summary.Total())
	if summary.Total() > 0 {
		_, _ = fmt.Fprintf(w, "  Valid: %d\n", summary.Valid)
		_, _ = fmt.Fprintf(w, "  Expired: %d\n", summary.Expired)
		_, _ = fmt.Fprintf(w, "  Invalid: %d\n", summary.Invalid)
	}
	if len(summary.Entries) > 0 {
		_, _ = fmt.Fprintln(w, "Cached profiles:")
		for _, entry := range summary.Entries {
			profileName := entry.ProfileName
			if profileName == "" {
				profileName = "(unknown)"
			}
			expiration := entry.Expiration.UTC().Format(time.RFC3339)
			var status string
			if entry.Expired {
				status = fmt.Sprintf("expired (at %s)", expiration)
			} else {
				remaining := entry.Remaining.Truncate(time.Second)
				if remaining <= 0 {
					status = fmt.Sprintf("valid (expires in <1s, %s)", expiration)
				} else {
					status = fmt.Sprintf("valid (expires in %s, %s)", duration.Format(remaining), expiration)
				}
			}
			if entry.EndpointURL != "" {
				_, _ = fmt.Fprintf(w, "  %s: %s [%s]\n", profileName, status, entry.EndpointURL)
			} else {
				_, _ = fmt.Fprintf(w, "  %s: %s\n", profileName, status)
			}
		}
	}
}

package credentials

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/auth"
	"github.com/fitbeard/radosgw-assume/internal/config"
	"github.com/fitbeard/radosgw-assume/internal/sts"

	"gopkg.in/ini.v1"
)

func TestGetCredentials_AuthFlows(t *testing.T) {
	tests := []struct {
		name               string
		authType           config.AuthType
		resolvedAuthType   config.AuthType
		wantVerboseMessage string
	}{
		{
			name:               "default device flow",
			resolvedAuthType:   config.AuthTypeDevice,
			wantVerboseMessage: "# Starting device authentication flow",
		},
		{
			name:               "browser flow",
			authType:           config.AuthTypeBrowser,
			resolvedAuthType:   config.AuthTypeBrowser,
			wantVerboseMessage: "# Starting browser authentication flow",
		},
		{
			name:               "token flow",
			authType:           config.AuthTypeToken,
			resolvedAuthType:   config.AuthTypeToken,
			wantVerboseMessage: "# Using pre-existing OIDC token",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stderr := &bytes.Buffer{}
			dependencies := newTestCredentialDependencies(t, stderr)
			expectedAccessToken := string(test.resolvedAuthType) + "-token"
			profileConfig := &config.ProfileConfig{
				EndpointURL:             "https://storage.example.com",
				RoleArn:                 "arn:aws:iam::123456789012:role/TestRole",
				RadosGWOIDCProvider:     "https://oidc.example.com",
				RadosGWOIDCClientID:     "test-client",
				RadosGWOIDCAuthType:     test.authType,
				RadosGWOIDCTokenType:    config.TokenTypeID,
				RadosGWOIDCScope:        "openid groups",
				RadosGWOIDCPKCEMethod:   "plain",
				RadosGWOIDCCallbackPort: "9400",
				RadosGWOIDCAuthTimeout:  "2m",
				RadosGWOIDCDeviceQR:     config.DeviceQRTrue,
				RadosGWSSLVerify:        "false",
			}

			switch test.resolvedAuthType {
			case config.AuthTypeDevice:
				dependencies.authenticateDevice = func(_ context.Context, options auth.OIDCOptions) (string, error) {
					assertAuthenticationOptions(t, options)
					return "device-token", nil
				}
			case config.AuthTypeBrowser:
				dependencies.authenticateBrowser = func(_ context.Context, options auth.OIDCOptions) (string, error) {
					assertAuthenticationOptions(t, options)
					return "browser-token", nil
				}
			case config.AuthTypeToken:
				expectedAccessToken = "environment-token"
				dependencies.getenv = func(name string) string {
					switch name {
					case "RADOSGW_OIDC_TOKEN":
						return "environment-token"
					case "RADOSGW_OIDC_TOKEN_FILE":
						return ""
					default:
						t.Errorf("getenv() unexpected name = %q", name)
						return ""
					}
				}
			}

			dependencies.assumeRole = func(_ context.Context, options sts.AssumeRoleOptions) (*config.AssumeRoleResult, error) {
				if options.EndpointURL != profileConfig.EndpointURL {
					t.Errorf("assumeRole() endpoint = %q, want %q", options.EndpointURL, profileConfig.EndpointURL)
				}
				if options.RoleARN != profileConfig.RoleArn {
					t.Errorf("assumeRole() role ARN = %q, want %q", options.RoleARN, profileConfig.RoleArn)
				}
				if options.WebIdentityToken != expectedAccessToken {
					t.Errorf("assumeRole() access token = %q, want %q", options.WebIdentityToken, expectedAccessToken)
				}
				if options.RoleSessionName != "radosgw-assume-20300102T030405Z" {
					t.Errorf("assumeRole() session name = %q, want deterministic default", options.RoleSessionName)
				}
				if options.SSLVerify {
					t.Error("assumeRole() SSL verification = true, want false")
				}
				if options.SessionDuration != 2*time.Hour {
					t.Errorf("assumeRole() duration = %v, want 2h", options.SessionDuration)
				}
				return &config.AssumeRoleResult{
					AssumedRoleArn: "arn:aws:sts::123456789012:assumed-role/TestRole/test-session",
					EndpointURL:    options.EndpointURL,
				}, nil
			}

			result, err := getCredentials(t.Context(), RequestOptions{
				ProfileName:     "test-profile",
				ProfileConfig:   profileConfig,
				AWSConfig:       ini.Empty(),
				Verbose:         true,
				SessionDuration: 2 * time.Hour,
				Output:          stderr,
			}, dependencies)
			if err != nil {
				t.Fatalf("getCredentials() error = %v", err)
			}
			if result.ProfileName != "test-profile" {
				t.Errorf("ProfileName = %q, want test-profile", result.ProfileName)
			}

			verboseOutput := stderr.String()
			for _, expected := range []string{
				"# Direct role assumption: " + profileConfig.RoleArn,
				"# Using profile: test-profile",
				"# Auth type: " + string(test.resolvedAuthType),
				test.wantVerboseMessage,
				"# Session duration: 7200 seconds (2h)",
				"# Assumed role ARN:",
			} {
				if !strings.Contains(verboseOutput, expected) {
					t.Errorf("verbose output %q does not contain %q", verboseOutput, expected)
				}
			}
			if test.resolvedAuthType == config.AuthTypeToken && strings.Contains(verboseOutput, "# OIDC provider:") {
				t.Errorf("token verbose output unexpectedly contains OIDC provider: %q", verboseOutput)
			}
		})
	}
}

func TestGetCredentials_SourceProfile(t *testing.T) {
	stderr := &bytes.Buffer{}
	dependencies := newTestCredentialDependencies(t, stderr)
	awsConfig := ini.Empty()
	profileConfig := &config.ProfileConfig{
		RoleArn:         "arn:aws:iam::123456789012:role/DerivedRole",
		RoleSessionName: "custom-session",
		SourceProfile:   "base",
	}
	sourceConfig := &config.ProfileConfig{
		EndpointURL:         "https://storage.example.com",
		RadosGWOIDCAuthType: "token",
	}

	dependencies.resolveSourceProfile = func(gotProfile *config.ProfileConfig, gotConfig *ini.File, verboseMode bool) (*config.ProfileConfig, error) {
		if gotProfile != profileConfig || gotConfig != awsConfig || !verboseMode {
			t.Error("resolveSourceProfile() received unexpected arguments")
		}
		return sourceConfig, nil
	}
	dependencies.getenv = func(name string) string {
		if name == "RADOSGW_OIDC_TOKEN" {
			return "test-token"
		}
		return ""
	}
	dependencies.now = func() time.Time {
		t.Fatal("now() must not be called when a custom session name is configured")
		return time.Time{}
	}
	dependencies.assumeRole = func(_ context.Context, options sts.AssumeRoleOptions) (*config.AssumeRoleResult, error) {
		if options.EndpointURL != sourceConfig.EndpointURL || options.RoleARN != profileConfig.RoleArn || options.WebIdentityToken != "test-token" {
			t.Error("assumeRole() received unexpected role parameters")
		}
		if options.RoleSessionName != profileConfig.RoleSessionName {
			t.Errorf("assumeRole() session name = %q, want %q", options.RoleSessionName, profileConfig.RoleSessionName)
		}
		if !options.SSLVerify || options.SessionDuration != time.Hour {
			t.Error("assumeRole() received unexpected transport or duration settings")
		}
		return &config.AssumeRoleResult{}, nil
	}

	result, err := getCredentials(t.Context(), RequestOptions{
		ProfileName:     "derived",
		ProfileConfig:   profileConfig,
		AWSConfig:       awsConfig,
		Verbose:         true,
		SessionDuration: time.Hour,
		Output:          stderr,
	}, dependencies)
	if err != nil {
		t.Fatalf("getCredentials() error = %v", err)
	}
	if result.ProfileName != "derived" {
		t.Errorf("ProfileName = %q, want derived", result.ProfileName)
	}
	for _, expected := range []string{
		"# Role assumption: " + profileConfig.RoleArn,
		"# Source profile: base",
		"# Session name: custom-session",
	} {
		if !strings.Contains(stderr.String(), expected) {
			t.Errorf("verbose output %q does not contain %q", stderr.String(), expected)
		}
	}
}

func TestGetCredentials_InheritsRoleSessionNameFromSourceProfile(t *testing.T) {
	stderr := &bytes.Buffer{}
	dependencies := newTestCredentialDependencies(t, stderr)
	awsConfig := ini.Empty()
	profileConfig := &config.ProfileConfig{
		RoleArn:       "arn:aws:iam::123456789012:role/DerivedRole",
		SourceProfile: "base",
	}
	sourceConfig := &config.ProfileConfig{
		EndpointURL:         "https://storage.example.com",
		RadosGWOIDCAuthType: "token",
		RoleSessionName:     "inherited-session",
	}

	dependencies.resolveSourceProfile = func(gotProfile *config.ProfileConfig, gotConfig *ini.File, verboseMode bool) (*config.ProfileConfig, error) {
		if gotProfile != profileConfig || gotConfig != awsConfig || !verboseMode {
			t.Error("resolveSourceProfile() received unexpected arguments")
		}
		return sourceConfig, nil
	}
	dependencies.getenv = func(name string) string {
		if name == "RADOSGW_OIDC_TOKEN" {
			return "test-token"
		}
		return ""
	}
	dependencies.now = func() time.Time {
		t.Fatal("now() must not be called when role_session_name is inherited")
		return time.Time{}
	}
	dependencies.assumeRole = func(_ context.Context, options sts.AssumeRoleOptions) (*config.AssumeRoleResult, error) {
		if options.RoleSessionName != "inherited-session" {
			t.Errorf("assumeRole() session name = %q, want inherited-session", options.RoleSessionName)
		}
		return &config.AssumeRoleResult{}, nil
	}

	if _, err := getCredentials(t.Context(), RequestOptions{
		ProfileName:     "derived",
		ProfileConfig:   profileConfig,
		AWSConfig:       awsConfig,
		Verbose:         true,
		SessionDuration: time.Hour,
		Output:          stderr,
	}, dependencies); err != nil {
		t.Fatalf("getCredentials() error = %v", err)
	}
	if !strings.Contains(stderr.String(), "# Session name: inherited-session") {
		t.Errorf("verbose output %q does not contain inherited session name", stderr.String())
	}
}

func TestGetCredentials_RejectsInvalidRoleSessionNameBeforeAuthentication(t *testing.T) {
	dependencies := newTestCredentialDependencies(t, &bytes.Buffer{})
	profileConfig := &config.ProfileConfig{
		EndpointURL:         "https://storage.example.com",
		RoleArn:             "arn:aws:iam::123456789012:role/TestRole",
		RoleSessionName:     "bad_session",
		RadosGWOIDCProvider: "https://oidc.example.com",
		RadosGWOIDCClientID: "test-client",
		RadosGWOIDCAuthType: config.AuthTypeDevice,
	}

	_, err := getCredentials(t.Context(), RequestOptions{
		ProfileName:     "test-profile",
		ProfileConfig:   profileConfig,
		AWSConfig:       ini.Empty(),
		SessionDuration: time.Hour,
	}, dependencies)
	if err == nil || !strings.Contains(err.Error(), "role_session_name") {
		t.Errorf("getCredentials() error = %v, want invalid role_session_name error before authentication", err)
	}
}

func TestGetCredentials_DependencyErrors(t *testing.T) {
	tests := []struct {
		name        string
		authType    config.AuthType
		configure   func(*credentialDependencies)
		wantMessage string
	}{
		{
			name:     "missing token",
			authType: config.AuthTypeToken,
			configure: func(dependencies *credentialDependencies) {
				dependencies.getenv = func(string) string { return "" }
			},
			wantMessage: "RADOSGW_OIDC_TOKEN",
		},
		{
			name:     "device authentication",
			authType: config.AuthTypeDevice,
			configure: func(dependencies *credentialDependencies) {
				dependencies.authenticateDevice = func(context.Context, auth.OIDCOptions) (string, error) {
					return "", errors.New("device failure")
				}
			},
			wantMessage: "device authentication failed: device failure",
		},
		{
			name:     "browser authentication",
			authType: config.AuthTypeBrowser,
			configure: func(dependencies *credentialDependencies) {
				dependencies.authenticateBrowser = func(context.Context, auth.OIDCOptions) (string, error) {
					return "", errors.New("browser failure")
				}
			},
			wantMessage: "browser authentication failed: browser failure",
		},
		{
			name:     "role assumption",
			authType: config.AuthTypeToken,
			configure: func(dependencies *credentialDependencies) {
				dependencies.getenv = func(name string) string {
					if name == "RADOSGW_OIDC_TOKEN" {
						return "test-token"
					}
					return ""
				}
				dependencies.assumeRole = func(context.Context, sts.AssumeRoleOptions) (*config.AssumeRoleResult, error) {
					return nil, errors.New("STS failure")
				}
			},
			wantMessage: "STS failure",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dependencies := newTestCredentialDependencies(t, &bytes.Buffer{})
			profileConfig := &config.ProfileConfig{
				EndpointURL:         "https://storage.example.com",
				RoleArn:             "arn:aws:iam::123456789012:role/TestRole",
				RadosGWOIDCProvider: "https://oidc.example.com",
				RadosGWOIDCClientID: "test-client",
				RadosGWOIDCAuthType: test.authType,
			}
			test.configure(&dependencies)

			_, err := getCredentials(t.Context(), RequestOptions{
				ProfileName:     "test-profile",
				ProfileConfig:   profileConfig,
				AWSConfig:       ini.Empty(),
				SessionDuration: time.Hour,
			}, dependencies)
			if err == nil {
				t.Fatal("getCredentials() expected an error")
			}
			if !strings.Contains(err.Error(), test.wantMessage) {
				t.Errorf("getCredentials() error = %q, want it to contain %q", err, test.wantMessage)
			}
		})
	}
}

func TestGetCredentials_SourceProfileError(t *testing.T) {
	dependencies := newTestCredentialDependencies(t, &bytes.Buffer{})
	dependencies.resolveSourceProfile = func(*config.ProfileConfig, *ini.File, bool) (*config.ProfileConfig, error) {
		return nil, errors.New("source profile failure")
	}
	profileConfig := &config.ProfileConfig{
		RoleArn:       "arn:aws:iam::123456789012:role/TestRole",
		SourceProfile: "base",
	}

	_, err := getCredentials(t.Context(), RequestOptions{
		ProfileName:     "derived",
		ProfileConfig:   profileConfig,
		AWSConfig:       ini.Empty(),
		SessionDuration: time.Hour,
	}, dependencies)
	if err == nil || !strings.Contains(err.Error(), "source profile failure") {
		t.Errorf("getCredentials() error = %v, want source profile failure", err)
	}
}

func TestGetCredentials_ProfileAndInheritedSessionDuration(t *testing.T) {
	t.Run("uses inherited duration_seconds when request duration is unset", func(t *testing.T) {
		stderr := &bytes.Buffer{}
		dependencies := newTestCredentialDependencies(t, stderr)
		dependencies.resolveSourceProfile = func(*config.ProfileConfig, *ini.File, bool) (*config.ProfileConfig, error) {
			return &config.ProfileConfig{
				EndpointURL:         "https://storage.example.com",
				RadosGWOIDCAuthType: config.AuthTypeToken,
				DurationSeconds:     "7200",
			}, nil
		}
		dependencies.getenv = func(name string) string {
			if name == "RADOSGW_OIDC_TOKEN" {
				return "test-token"
			}
			return ""
		}
		var gotDuration time.Duration
		dependencies.assumeRole = func(_ context.Context, options sts.AssumeRoleOptions) (*config.AssumeRoleResult, error) {
			gotDuration = options.SessionDuration
			return &config.AssumeRoleResult{EndpointURL: options.EndpointURL}, nil
		}

		_, err := getCredentials(t.Context(), RequestOptions{
			ProfileName: "derived",
			ProfileConfig: &config.ProfileConfig{
				RoleArn:       "arn:aws:iam::123456789012:role/TestRole",
				SourceProfile: "base",
			},
			AWSConfig:       ini.Empty(),
			Verbose:         true,
			SessionDuration: 0,
			Output:          stderr,
		}, dependencies)
		if err != nil {
			t.Fatalf("getCredentials() error = %v", err)
		}
		if gotDuration != 2*time.Hour {
			t.Errorf("assumeRole() duration = %v, want 2h", gotDuration)
		}
		if !strings.Contains(stderr.String(), "# Session duration: 7200 seconds (2h)") {
			t.Errorf("verbose output = %q, want 2h duration", stderr.String())
		}
	})

	t.Run("explicit request duration overrides profile duration", func(t *testing.T) {
		stderr := &bytes.Buffer{}
		dependencies := newTestCredentialDependencies(t, stderr)
		dependencies.getenv = func(name string) string {
			if name == "RADOSGW_OIDC_TOKEN" {
				return "test-token"
			}
			return ""
		}
		var gotDuration time.Duration
		dependencies.assumeRole = func(_ context.Context, options sts.AssumeRoleOptions) (*config.AssumeRoleResult, error) {
			gotDuration = options.SessionDuration
			return &config.AssumeRoleResult{EndpointURL: options.EndpointURL}, nil
		}

		_, err := getCredentials(t.Context(), RequestOptions{
			ProfileName: "explicit",
			ProfileConfig: &config.ProfileConfig{
				EndpointURL:            "https://storage.example.com",
				RoleArn:                "arn:aws:iam::123456789012:role/TestRole",
				RadosGWOIDCAuthType:    config.AuthTypeToken,
				RadosGWSessionDuration: "4h",
			},
			AWSConfig:       ini.Empty(),
			SessionDuration: time.Hour,
			Output:          stderr,
		}, dependencies)
		if err != nil {
			t.Fatalf("getCredentials() error = %v", err)
		}
		if gotDuration != time.Hour {
			t.Errorf("assumeRole() duration = %v, want 1h override", gotDuration)
		}
	})
}

func TestGetCredentials_TokenFileFromProfile(t *testing.T) {
	stderr := &bytes.Buffer{}
	dependencies := newTestCredentialDependencies(t, stderr)
	dependencies.getenv = func(string) string { return "" }
	dependencies.readTokenFile = func(path string) (string, error) {
		if path != "/var/run/secrets/kubernetes.io/serviceaccount/token" {
			t.Errorf("readTokenFile() path = %q, want Kubernetes token path", path)
		}
		return "secret-projected-jwt", nil
	}
	dependencies.assumeRole = func(_ context.Context, options sts.AssumeRoleOptions) (*config.AssumeRoleResult, error) {
		if options.WebIdentityToken != "secret-projected-jwt" {
			t.Errorf("assumeRole() token = %q, want secret-projected-jwt", options.WebIdentityToken)
		}
		return &config.AssumeRoleResult{EndpointURL: options.EndpointURL}, nil
	}

	profileConfig := &config.ProfileConfig{
		EndpointURL:          "https://storage.example.com",
		RoleArn:              "arn:aws:iam::123456789012:role/K8sRole",
		RadosGWOIDCAuthType:  config.AuthTypeToken,
		WebIdentityTokenFile: "/var/run/secrets/kubernetes.io/serviceaccount/token",
	}

	if _, err := getCredentials(t.Context(), RequestOptions{
		ProfileName:     "k8s-profile",
		ProfileConfig:   profileConfig,
		AWSConfig:       ini.Empty(),
		Verbose:         true,
		SessionDuration: time.Hour,
		Output:          stderr,
	}, dependencies); err != nil {
		t.Fatalf("getCredentials() error = %v", err)
	}

	verboseOutput := stderr.String()
	if !strings.Contains(verboseOutput, "# Reading OIDC token from file: /var/run/secrets/kubernetes.io/serviceaccount/token") {
		t.Errorf("verbose output = %q, want token file message", verboseOutput)
	}
	if strings.Contains(verboseOutput, "secret-projected-jwt") {
		t.Errorf("verbose output leaked token value: %q", verboseOutput)
	}
}

func newTestCredentialDependencies(t *testing.T, stderr *bytes.Buffer) credentialDependencies {
	t.Helper()
	return credentialDependencies{
		stderr: stderr,
		getenv: func(string) string {
			t.Fatal("unexpected getenv() call")
			return ""
		},
		readTokenFile: func(string) (string, error) {
			t.Fatal("unexpected readTokenFile() call")
			return "", nil
		},
		now: func() time.Time {
			return time.Date(2030, time.January, 2, 3, 4, 5, 0, time.UTC)
		},
		resolveSourceProfile: func(*config.ProfileConfig, *ini.File, bool) (*config.ProfileConfig, error) {
			t.Fatal("unexpected resolveSourceProfile() call")
			return nil, nil
		},
		authenticateDevice: func(context.Context, auth.OIDCOptions) (string, error) {
			t.Fatal("unexpected authenticateDevice() call")
			return "", nil
		},
		authenticateBrowser: func(context.Context, auth.OIDCOptions) (string, error) {
			t.Fatal("unexpected authenticateBrowser() call")
			return "", nil
		},
		assumeRole: func(context.Context, sts.AssumeRoleOptions) (*config.AssumeRoleResult, error) {
			t.Fatal("unexpected assumeRole() call")
			return nil, nil
		},
	}
}

func assertAuthenticationOptions(t *testing.T, options auth.OIDCOptions) {
	t.Helper()
	if options.ProviderURL != "https://oidc.example.com" {
		t.Errorf("authenticate() provider URL = %q", options.ProviderURL)
	}
	if options.ClientID != "test-client" {
		t.Errorf("authenticate() client ID = %q", options.ClientID)
	}
	if options.Scope != "openid groups" {
		t.Errorf("authenticate() scope = %q", options.Scope)
	}
	if options.PKCEMethod != config.PKCEMethodPlain {
		t.Errorf("authenticate() PKCE method = %q", options.PKCEMethod)
	}
	if options.TokenType != config.TokenTypeID {
		t.Errorf("authenticate() token type = %q, want %q", options.TokenType, config.TokenTypeID)
	}
	if options.CallbackPort != 9400 {
		t.Errorf("authenticate() callback port = %d, want 9400", options.CallbackPort)
	}
	if options.AuthTimeout != 2*time.Minute {
		t.Errorf("authenticate() auth timeout = %v, want 2m", options.AuthTimeout)
	}
	if !options.DeviceQR {
		t.Error("authenticate() device QR = false, want true")
	}
	if options.SSLVerify {
		t.Error("authenticate() SSL verification = true, want false")
	}
	if !options.Verbose {
		t.Error("authenticate() verbose mode = false, want true")
	}
}

package doctor

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fitbeard/radosgw-assume/internal/auth"
	"github.com/fitbeard/radosgw-assume/internal/config"
	"github.com/fitbeard/radosgw-assume/internal/credentialcache"
	"github.com/fitbeard/radosgw-assume/internal/httpclient"

	"gopkg.in/ini.v1"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func makeResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func findCheck(t *testing.T, report Report, name string) CheckResult {
	t.Helper()
	for _, check := range report.Checks {
		if check.Name == name {
			return check
		}
	}
	t.Fatalf("check %q not found in report: %+v", name, report.Checks)
	return CheckResult{}
}

func TestRunBrowserProfileAllPass(t *testing.T) {
	cfg, err := ini.Load([]byte(`
[profile base]
endpoint_url = https://rgw.example.com
radosgw_oidc_provider = https://idp.example.com/realms/main
radosgw_oidc_client_id = rgw-client
radosgw_oidc_auth_type = browser
duration_seconds = 7200

[profile prod]
source_profile = base
role_arn = arn:aws:iam:::role/S3Admin
`))
	if err != nil {
		t.Fatalf("ini.Load() error = %v", err)
	}
	profileCfg, err := config.GetProfileConfig("prod", cfg)
	if err != nil {
		t.Fatalf("GetProfileConfig() error = %v", err)
	}

	deps := dependencies{
		getenv: func(string) string { return "" },
		newHTTPClient: func(httpclient.Options) (*http.Client, error) {
			return &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if req.Method != http.MethodHead || req.URL.String() != "https://rgw.example.com" {
						t.Errorf("unexpected endpoint probe request: %s %s", req.Method, req.URL.String())
					}
					return makeResponse(http.StatusForbidden, ""), nil
				}),
			}, nil
		},
		discoverOIDC: func(_ context.Context, _ *http.Client, provider string, authType config.AuthType) (auth.OIDCDiscoveryInfo, error) {
			if provider != "https://idp.example.com/realms/main" || authType != config.AuthTypeBrowser {
				t.Errorf("unexpected discoverOIDC args: provider=%q authType=%q", provider, authType)
			}
			return auth.OIDCDiscoveryInfo{
				Issuer:                provider,
				AuthorizationEndpoint: provider + "/auth",
				TokenEndpoint:         provider + "/token",
			}, nil
		},
		checkCallbackPort: func(port int) (int, error) {
			if port != 0 {
				t.Errorf("expected default port 0, got %d", port)
			}
			return auth.CallbackPort, nil
		},
		inspectCache: func() (credentialcache.Summary, error) {
			return credentialcache.Summary{Directory: "/tmp/cache", Valid: 2, Expired: 1}, nil
		},
	}

	report := run(context.Background(), Options{
		ProfileName:   "prod",
		ProfileConfig: profileCfg,
		AWSConfig:     cfg,
	}, deps)

	if !report.OK() {
		t.Fatalf("expected report OK, got %+v", report)
	}
	if report.Passed() != 6 || report.Warnings() != 0 || report.Failed() != 0 || report.Skipped() != 0 {
		t.Errorf("unexpected counts: pass=%d warn=%d fail=%d skip=%d",
			report.Passed(), report.Warnings(), report.Failed(), report.Skipped())
	}

	var out bytes.Buffer
	FprintReport(&out, report, true)
	rendered := out.String()
	for _, want := range []string{
		"Doctor checks for profile 'prod':",
		"[PASS] config: auth_type=browser, token_type=access_token, duration=2h0m0s, role=arn:aws:iam:::role/S3Admin",
		"source_profile=base",
		"[PASS] tls: using system CA certificates",
		"[PASS] oidc: discovery OK (https://idp.example.com/realms/main)",
		"authorization_endpoint=https://idp.example.com/realms/main/auth",
		"[PASS] callback-port: localhost:8080 available",
		"[PASS] endpoint: reachable (https://rgw.example.com, HTTP 403)",
		"[PASS] cache: /tmp/cache (2 valid, 1 expired)",
		"Doctor summary: OK (6 passed, 0 warnings, 0 failed, 0 skipped)",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered report missing %q:\n%s", want, rendered)
		}
	}
}

func TestRunWarningsStillPassOverall(t *testing.T) {
	profileCfg := &config.ProfileConfig{
		EndpointURL:         "https://rgw.example.com",
		RoleArn:             "arn:aws:iam:::role/Dev",
		RadosGWOIDCProvider: "https://idp.example.com",
		RadosGWOIDCClientID: "client-1",
		RadosGWOIDCAuthType: config.AuthTypeBrowser,
		RadosGWSSLVerify:    config.SSLVerificationFalse,
	}

	deps := dependencies{
		getenv: func(string) string { return "" },
		newHTTPClient: func(opts httpclient.Options) (*http.Client, error) {
			if opts.VerifyTLS {
				t.Errorf("expected VerifyTLS=false")
			}
			return &http.Client{
				Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					return makeResponse(http.StatusServiceUnavailable, ""), nil
				}),
			}, nil
		},
		discoverOIDC: func(context.Context, *http.Client, string, config.AuthType) (auth.OIDCDiscoveryInfo, error) {
			return auth.OIDCDiscoveryInfo{Issuer: "https://idp.example.com"}, nil
		},
		checkCallbackPort: func(int) (int, error) {
			return auth.CallbackFallbackPort, nil
		},
		inspectCache: func() (credentialcache.Summary, error) {
			return credentialcache.Summary{}, errors.New("permission denied")
		},
	}

	report := run(context.Background(), Options{
		ProfileName:   "dev",
		ProfileConfig: profileCfg,
	}, deps)

	if !report.OK() {
		t.Fatalf("warnings should not fail report: %+v", report)
	}
	if got := findCheck(t, report, "tls").Status; got != StatusWarn {
		t.Errorf("tls status = %s, want WARN", got)
	}
	if got := findCheck(t, report, "callback-port").Status; got != StatusWarn {
		t.Errorf("callback-port status = %s, want WARN", got)
	}
	if got := findCheck(t, report, "endpoint").Status; got != StatusWarn {
		t.Errorf("endpoint status = %s, want WARN", got)
	}
	if got := findCheck(t, report, "cache").Status; got != StatusWarn {
		t.Errorf("cache status = %s, want WARN", got)
	}
}

func TestRunTokenProfileRedactsTokenValue(t *testing.T) {
	tokenDir := t.TempDir()
	tokenFile := filepath.Join(tokenDir, "oidc.jwt")
	const secretToken = "super-secret-jwt-value-must-never-appear"
	if err := os.WriteFile(tokenFile, []byte(secretToken+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	profileCfg := &config.ProfileConfig{
		EndpointURL:          "https://rgw.example.com",
		RoleArn:              "arn:aws:iam:::role/CI",
		RadosGWOIDCAuthType:  config.AuthTypeToken,
		RadosGWOIDCTokenFile: tokenFile,
	}

	deps := defaultDependencies()
	deps.getenv = func(string) string { return "" }
	deps.newHTTPClient = func(httpclient.Options) (*http.Client, error) {
		return &http.Client{
			Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return makeResponse(http.StatusOK, ""), nil
			}),
		}, nil
	}
	deps.inspectCache = func() (credentialcache.Summary, error) {
		return credentialcache.Summary{Directory: "/tmp/cache"}, nil
	}

	report := run(context.Background(), Options{
		ProfileName:   "ci",
		ProfileConfig: profileCfg,
	}, deps)

	if !report.OK() {
		t.Fatalf("expected token profile report OK, got %+v", report)
	}
	if got := findCheck(t, report, "token").Status; got != StatusPass {
		t.Errorf("token check = %s, want PASS", got)
	}
	if got := findCheck(t, report, "oidc").Status; got != StatusSkip {
		t.Errorf("oidc check = %s, want SKIP", got)
	}

	var out bytes.Buffer
	FprintReport(&out, report, true)
	if strings.Contains(out.String(), secretToken) {
		t.Fatalf("doctor output leaked secret token value:\n%s", out.String())
	}
}

func TestRunCABundleFailureSkipsNetworkChecks(t *testing.T) {
	profileCfg := &config.ProfileConfig{
		EndpointURL:         "https://rgw.example.com",
		RoleArn:             "arn:aws:iam:::role/Prod",
		RadosGWOIDCProvider: "https://idp.example.com",
		RadosGWOIDCClientID: "client-1",
		RadosGWOIDCAuthType: config.AuthTypeDevice,
		CABundle:            "/nonexistent/ca.pem",
	}

	deps := dependencies{
		getenv:        func(string) string { return "" },
		newHTTPClient: httpclient.NewWithOptions,
		inspectCache: func() (credentialcache.Summary, error) {
			return credentialcache.Summary{Directory: "/tmp/cache"}, nil
		},
	}

	report := run(context.Background(), Options{
		ProfileName:   "prod",
		ProfileConfig: profileCfg,
	}, deps)

	if report.OK() {
		t.Fatalf("expected failure for missing CA bundle")
	}
	if got := findCheck(t, report, "tls").Status; got != StatusFail {
		t.Errorf("tls status = %s, want FAIL", got)
	}
	if got := findCheck(t, report, "oidc").Status; got != StatusSkip {
		t.Errorf("oidc status = %s, want SKIP", got)
	}
	if got := findCheck(t, report, "endpoint").Status; got != StatusSkip {
		t.Errorf("endpoint status = %s, want SKIP", got)
	}
}

func TestRunConfigFailureShortCircuits(t *testing.T) {
	profileCfg := &config.ProfileConfig{
		EndpointURL:         "not-a-valid-url",
		RoleArn:             "arn:aws:iam:::role/Broken",
		RadosGWOIDCAuthType: config.AuthTypeToken,
	}

	report := run(context.Background(), Options{
		ProfileName:   "broken",
		ProfileConfig: profileCfg,
	}, defaultDependencies())

	if report.OK() {
		t.Fatalf("expected config failure")
	}
	if len(report.Checks) != 1 || report.Checks[0].Name != "config" || report.Checks[0].Status != StatusFail {
		t.Errorf("expected single failed config check, got %+v", report.Checks)
	}
}

func TestRunNetworkFailuresReportFailed(t *testing.T) {
	profileCfg := &config.ProfileConfig{
		EndpointURL:         "https://rgw.example.com",
		RoleArn:             "arn:aws:iam:::role/Env",
		RadosGWOIDCProvider: "https://idp.example.com",
		RadosGWOIDCClientID: "client-1",
		RadosGWOIDCAuthType: config.AuthTypeDevice,
	}

	deps := dependencies{
		getenv: func(string) string { return "" },
		newHTTPClient: func(httpclient.Options) (*http.Client, error) {
			return &http.Client{
				Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					return nil, errors.New("dial tcp: connection refused")
				}),
			}, nil
		},
		discoverOIDC: func(context.Context, *http.Client, string, config.AuthType) (auth.OIDCDiscoveryInfo, error) {
			return auth.OIDCDiscoveryInfo{}, errors.New("OIDC discovery issuer mismatch")
		},
		inspectCache: func() (credentialcache.Summary, error) {
			return credentialcache.Summary{Directory: "/tmp/cache"}, nil
		},
	}

	report := run(context.Background(), Options{
		ProfileName:   "env",
		ProfileConfig: profileCfg,
		UseEnv:        true,
	}, deps)

	if report.OK() {
		t.Fatalf("expected failure for OIDC and endpoint errors")
	}
	if report.Target != "environment configuration (--env)" {
		t.Errorf("report.Target = %q, want environment configuration (--env)", report.Target)
	}
	if got := findCheck(t, report, "oidc").Status; got != StatusFail {
		t.Errorf("oidc status = %s, want FAIL", got)
	}
	if got := findCheck(t, report, "endpoint").Status; got != StatusFail {
		t.Errorf("endpoint status = %s, want FAIL", got)
	}

	var out bytes.Buffer
	FprintReport(&out, report, false)
	if !strings.Contains(out.String(), "Doctor summary: FAILED") {
		t.Errorf("expected FAILED summary in output:\n%s", out.String())
	}
}

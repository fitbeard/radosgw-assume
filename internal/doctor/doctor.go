// Package doctor performs non-intrusive preflight diagnostics for
// radosgw-assume profiles and environment configurations without exposing
// secrets or initiating interactive authentication.
package doctor

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/auth"
	"github.com/fitbeard/radosgw-assume/internal/config"
	"github.com/fitbeard/radosgw-assume/internal/credentialcache"
	"github.com/fitbeard/radosgw-assume/internal/credentials"
	"github.com/fitbeard/radosgw-assume/internal/httpclient"
	"github.com/fitbeard/radosgw-assume/internal/version"

	"gopkg.in/ini.v1"
)

const probeTimeout = 10 * time.Second

// Status represents the outcome of a single diagnostic check.
type Status string

const (
	StatusPass Status = "PASS"
	StatusWarn Status = "WARN"
	StatusFail Status = "FAIL"
	StatusSkip Status = "SKIP"
)

// CheckResult holds the outcome and non-secret diagnostic messages of a check.
type CheckResult struct {
	Name    string
	Status  Status
	Summary string
	Details []string
}

// Report contains the complete diagnostic output for a target configuration.
type Report struct {
	Target string
	Checks []CheckResult
}

// Passed returns the number of checks with StatusPass.
func (r Report) Passed() int { return r.countStatus(StatusPass) }

// Warnings returns the number of checks with StatusWarn.
func (r Report) Warnings() int { return r.countStatus(StatusWarn) }

// Failed returns the number of checks with StatusFail.
func (r Report) Failed() int { return r.countStatus(StatusFail) }

// Skipped returns the number of checks with StatusSkip.
func (r Report) Skipped() int { return r.countStatus(StatusSkip) }

// OK reports whether all checks completed without failures.
func (r Report) OK() bool { return r.Failed() == 0 }

func (r Report) countStatus(status Status) int {
	count := 0
	for _, check := range r.Checks {
		if check.Status == status {
			count++
		}
	}
	return count
}

// Options configures a diagnostic run against a loaded profile or environment
// configuration.
type Options struct {
	ProfileName   string
	ProfileConfig *config.ProfileConfig
	AWSConfig     *ini.File
	UseEnv        bool
}

type dependencies struct {
	getenv            func(string) string
	newHTTPClient     func(httpclient.Options) (*http.Client, error)
	discoverOIDC      func(context.Context, *http.Client, string, config.AuthType) (auth.OIDCDiscoveryInfo, error)
	checkCallbackPort func(int) (int, error)
	checkTokenSource  func(string, func(string) string) (string, error)
	inspectCache      func() (credentialcache.Summary, error)
}

func defaultDependencies() dependencies {
	return dependencies{
		getenv:            os.Getenv,
		newHTTPClient:     httpclient.NewWithOptions,
		discoverOIDC:      auth.DiscoverOIDC,
		checkCallbackPort: auth.CheckCallbackPortAvailability,
		checkTokenSource:  credentials.CheckOIDCTokenSource,
		inspectCache:      credentialcache.Inspect,
	}
}

// Run executes preflight diagnostic checks for the supplied profile or
// environment configuration.
func Run(ctx context.Context, options Options) Report {
	return run(ctx, options, defaultDependencies())
}

func run(ctx context.Context, options Options, deps dependencies) Report {
	target := fmt.Sprintf("profile '%s'", options.ProfileName)
	if options.UseEnv || options.ProfileName == "env" {
		target = "environment configuration (--env)"
	}
	report := Report{Target: target}

	resolved, configCheck := checkConfig(options)
	report.Checks = append(report.Checks, configCheck)
	if resolved == nil {
		return report
	}

	client, tlsCheck := checkTLS(resolved, deps)
	report.Checks = append(report.Checks, tlsCheck)

	if resolved.AuthType == config.AuthTypeToken {
		report.Checks = append(report.Checks, checkTokenSource(resolved, deps))
		report.Checks = append(report.Checks, CheckResult{
			Name:    "oidc",
			Status:  StatusSkip,
			Summary: "OIDC discovery not used for token authentication",
		})
	} else {
		report.Checks = append(report.Checks, checkOIDCDiscovery(ctx, client, resolved, deps))
		if resolved.AuthType == config.AuthTypeBrowser {
			report.Checks = append(report.Checks, checkCallbackPort(resolved, deps))
		}
	}

	report.Checks = append(report.Checks, checkEndpointReachability(ctx, client, resolved.EndpointURL))
	report.Checks = append(report.Checks, checkCache(deps))

	return report
}

func checkConfig(options Options) (*credentials.ResolvedProfile, CheckResult) {
	if options.ProfileConfig == nil {
		return nil, CheckResult{
			Name:    "config",
			Status:  StatusFail,
			Summary: "profile configuration is missing",
		}
	}

	resolved, err := credentials.ResolveProfile(options.ProfileName, options.ProfileConfig, options.AWSConfig)
	if err != nil {
		return nil, CheckResult{
			Name:    "config",
			Status:  StatusFail,
			Summary: err.Error(),
		}
	}
	if err := validateEndpointURL(resolved.EndpointURL); err != nil {
		return nil, CheckResult{
			Name:    "config",
			Status:  StatusFail,
			Summary: err.Error(),
		}
	}

	details := []string{
		fmt.Sprintf("endpoint_url=%s", resolved.EndpointURL),
		fmt.Sprintf("role_arn=%s", resolved.RoleARN),
	}
	if resolved.SourceProfile != "" {
		details = append(details, fmt.Sprintf("source_profile=%s", resolved.SourceProfile))
	}
	if resolved.RoleSessionName != "" {
		details = append(details, fmt.Sprintf("role_session_name=%s", resolved.RoleSessionName))
	}
	if resolved.AuthType != config.AuthTypeToken {
		details = append(details,
			fmt.Sprintf("oidc_provider=%s", resolved.OIDCProvider),
			fmt.Sprintf("oidc_client_id=%s", resolved.OIDCClientID),
			fmt.Sprintf("oidc_scope=%s", resolved.Scope),
		)
	}
	if resolved.AuthType == config.AuthTypeBrowser {
		if resolved.CallbackPort > 0 {
			details = append(details, fmt.Sprintf("callback_port=%d", resolved.CallbackPort))
		} else {
			details = append(details, fmt.Sprintf("callback_port=default (%d/%d)", auth.CallbackPort, auth.CallbackFallbackPort))
		}
		if resolved.AuthTimeout > 0 {
			details = append(details, fmt.Sprintf("auth_timeout=%s", resolved.AuthTimeout))
		}
	}

	summary := fmt.Sprintf("auth_type=%s, token_type=%s, duration=%s, role=%s",
		resolved.AuthType, resolved.TokenType, resolved.SessionDuration, resolved.RoleARN)
	return resolved, CheckResult{
		Name:    "config",
		Status:  StatusPass,
		Summary: summary,
		Details: details,
	}
}

func validateEndpointURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil || !parsed.IsAbs() || parsed.Host == "" {
		return fmt.Errorf("invalid endpoint_url %q: must be an absolute http or https URL", rawURL)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("invalid endpoint_url %q: scheme must be http or https", rawURL)
	}
	return nil
}

func checkTLS(resolved *credentials.ResolvedProfile, deps dependencies) (*http.Client, CheckResult) {
	client, err := deps.newHTTPClient(httpclient.Options{
		VerifyTLS:      resolved.SSLVerify,
		CABundlePath:   resolved.CABundle,
		UserAgent:      version.GetUserAgent(),
		RequestTimeout: probeTimeout,
	})
	if err != nil {
		return nil, CheckResult{
			Name:    "tls",
			Status:  StatusFail,
			Summary: err.Error(),
		}
	}

	if !resolved.SSLVerify {
		return client, CheckResult{
			Name:    "tls",
			Status:  StatusWarn,
			Summary: "TLS certificate verification is disabled (radosgw_ssl_verify=false)",
		}
	}
	if resolved.CABundle != "" {
		return client, CheckResult{
			Name:    "tls",
			Status:  StatusPass,
			Summary: fmt.Sprintf("custom CA bundle loaded (%s)", resolved.CABundle),
		}
	}
	return client, CheckResult{
		Name:    "tls",
		Status:  StatusPass,
		Summary: "using system CA certificates",
	}
}

func checkTokenSource(resolved *credentials.ResolvedProfile, deps dependencies) CheckResult {
	source, err := deps.checkTokenSource(resolved.TokenFile, deps.getenv)
	if err != nil {
		return CheckResult{
			Name:    "token",
			Status:  StatusFail,
			Summary: err.Error(),
		}
	}
	if path, ok := strings.CutPrefix(source, "file:"); ok {
		return CheckResult{
			Name:    "token",
			Status:  StatusPass,
			Summary: fmt.Sprintf("OIDC token file readable (%s)", path),
		}
	}
	return CheckResult{
		Name:    "token",
		Status:  StatusPass,
		Summary: "OIDC token provided via RADOSGW_OIDC_TOKEN",
	}
}

func checkOIDCDiscovery(ctx context.Context, client *http.Client, resolved *credentials.ResolvedProfile, deps dependencies) CheckResult {
	if client == nil {
		return CheckResult{
			Name:    "oidc",
			Status:  StatusSkip,
			Summary: "skipped because TLS/CA bundle initialization failed",
		}
	}
	info, err := deps.discoverOIDC(ctx, client, resolved.OIDCProvider, resolved.AuthType)
	if err != nil {
		return CheckResult{
			Name:    "oidc",
			Status:  StatusFail,
			Summary: err.Error(),
		}
	}
	var details []string
	if info.AuthorizationEndpoint != "" {
		details = append(details, fmt.Sprintf("authorization_endpoint=%s", info.AuthorizationEndpoint))
	}
	if info.DeviceAuthorizationEndpoint != "" {
		details = append(details, fmt.Sprintf("device_authorization_endpoint=%s", info.DeviceAuthorizationEndpoint))
	}
	if info.TokenEndpoint != "" {
		details = append(details, fmt.Sprintf("token_endpoint=%s", info.TokenEndpoint))
	}
	return CheckResult{
		Name:    "oidc",
		Status:  StatusPass,
		Summary: fmt.Sprintf("discovery OK (%s)", info.Issuer),
		Details: details,
	}
}

func checkCallbackPort(resolved *credentials.ResolvedProfile, deps dependencies) CheckResult {
	boundPort, err := deps.checkCallbackPort(resolved.CallbackPort)
	if err != nil {
		return CheckResult{
			Name:    "callback-port",
			Status:  StatusFail,
			Summary: err.Error(),
		}
	}
	if resolved.CallbackPort == 0 && boundPort == auth.CallbackFallbackPort {
		return CheckResult{
			Name:    "callback-port",
			Status:  StatusWarn,
			Summary: fmt.Sprintf("primary port %d busy; fallback localhost:%d available", auth.CallbackPort, boundPort),
		}
	}
	return CheckResult{
		Name:    "callback-port",
		Status:  StatusPass,
		Summary: fmt.Sprintf("localhost:%d available", boundPort),
	}
}

func checkEndpointReachability(ctx context.Context, client *http.Client, endpointURL string) CheckResult {
	if client == nil {
		return CheckResult{
			Name:    "endpoint",
			Status:  StatusSkip,
			Summary: "skipped because TLS/CA bundle initialization failed",
		}
	}

	probeClient := *client
	probeClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, endpointURL, nil)
	if err != nil {
		return CheckResult{
			Name:    "endpoint",
			Status:  StatusFail,
			Summary: fmt.Sprintf("create endpoint probe request: %v", err),
		}
	}

	resp, err := probeClient.Do(req)
	if err != nil {
		return CheckResult{
			Name:    "endpoint",
			Status:  StatusFail,
			Summary: fmt.Sprintf("unreachable (%s): %v", endpointURL, err),
		}
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()

	if resp.StatusCode >= http.StatusInternalServerError && resp.StatusCode != http.StatusNotImplemented {
		return CheckResult{
			Name:    "endpoint",
			Status:  StatusWarn,
			Summary: fmt.Sprintf("reachable (%s), but returned HTTP %d", endpointURL, resp.StatusCode),
		}
	}
	return CheckResult{
		Name:    "endpoint",
		Status:  StatusPass,
		Summary: fmt.Sprintf("reachable (%s, HTTP %d)", endpointURL, resp.StatusCode),
	}
}

func checkCache(deps dependencies) CheckResult {
	summary, err := deps.inspectCache()
	if err != nil {
		return CheckResult{
			Name:    "cache",
			Status:  StatusWarn,
			Summary: fmt.Sprintf("credential cache unavailable: %v", err),
		}
	}
	detail := fmt.Sprintf("%s (%d valid, %d expired", summary.Directory, summary.Valid, summary.Expired)
	if summary.Invalid > 0 {
		detail += fmt.Sprintf(", %d invalid", summary.Invalid)
	}
	detail += ")"
	return CheckResult{
		Name:    "cache",
		Status:  StatusPass,
		Summary: detail,
	}
}

// FprintReport writes a human-readable diagnostic report to w.
func FprintReport(w io.Writer, report Report, verbose bool) {
	_, _ = fmt.Fprintf(w, "Doctor checks for %s:\n", report.Target)
	for _, check := range report.Checks {
		_, _ = fmt.Fprintf(w, "[%s] %s: %s\n", check.Status, check.Name, check.Summary)
		if verbose {
			for _, detail := range check.Details {
				_, _ = fmt.Fprintf(w, "       %s\n", detail)
			}
		}
	}
	_, _ = fmt.Fprintln(w)
	if report.OK() {
		_, _ = fmt.Fprintf(w, "Doctor summary: OK (%d passed, %d warnings, %d failed, %d skipped)\n",
			report.Passed(), report.Warnings(), report.Failed(), report.Skipped())
		return
	}
	_, _ = fmt.Fprintf(w, "Doctor summary: FAILED (%d passed, %d warnings, %d failed, %d skipped)\n",
		report.Passed(), report.Warnings(), report.Failed(), report.Skipped())
}

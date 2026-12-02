package auth

import (
	"context"
	"crypto/subtle"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/config"
)

type browserFlowTimer interface {
	Done() <-chan time.Time
	Stop()
}

type browserFlowProgress interface {
	Stop()
	StopQuiet()
}

type browserFlowDependencies struct {
	stderr io.Writer

	generateRandomString func(int) (string, error)
	generatePKCE         func(string) (string, string, string, error)
	startCallbackServer  func([]int, string, chan<- browserCallbackResult) (*browserCallbackServer, error)
	openBrowser          func(string) error
	newHTTPClient        func(bool, string) (*http.Client, error)
	discoverEndpoints    func(context.Context, *http.Client, string) (oidcEndpoints, error)
	newTimer             func(time.Duration) browserFlowTimer
	newProgress          func() browserFlowProgress
}

type browserFlowSetup struct {
	state              string
	codeVerifier       string
	codeChallenge      string
	resolvedPKCEMethod string
	client             *http.Client
	endpoints          oidcEndpoints
}

type realBrowserFlowTimer struct {
	timer *time.Timer
}

func (timer *realBrowserFlowTimer) Done() <-chan time.Time {
	return timer.timer.C
}

func (timer *realBrowserFlowTimer) Stop() {
	timer.timer.Stop()
}

func newBrowserFlowDependencies() browserFlowDependencies {
	return browserFlowDependencies{
		stderr:               os.Stderr,
		generateRandomString: GenerateRandomString,
		generatePKCE:         GeneratePKCE,
		startCallbackServer: func(ports []int, expectedState string, results chan<- browserCallbackResult) (*browserCallbackServer, error) {
			return startBrowserCallbackServer(
				callbackListenHost,
				ports,
				expectedState,
				results,
			)
		},
		openBrowser:       openBrowser,
		newHTTPClient:     NewHTTPClientWithCABundle,
		discoverEndpoints: discoverOIDCEndpoints,
		newTimer: func(timeout time.Duration) browserFlowTimer {
			return &realBrowserFlowTimer{timer: time.NewTimer(timeout)}
		},
		newProgress: func() browserFlowProgress { return NewProgressIndicator() },
	}
}

// AuthenticateBrowserFlow performs OIDC authorization code flow with PKCE.
func AuthenticateBrowserFlow(ctx context.Context, options OIDCOptions) (string, error) {
	return AuthenticateBrowserFlowWithOutput(ctx, options, os.Stderr)
}

// AuthenticateBrowserFlowWithOutput performs OIDC authorization code flow
// authentication and writes user interaction to output.
func AuthenticateBrowserFlowWithOutput(ctx context.Context, options OIDCOptions, output io.Writer) (string, error) {
	dependencies := newBrowserFlowDependencies()
	dependencies.stderr = output
	dependencies.newProgress = func() browserFlowProgress { return newProgressIndicatorWithOutput(output) }
	return authenticateBrowserFlow(ctx, options, dependencies)
}

func authenticateBrowserFlow(ctx context.Context, options OIDCOptions, dependencies browserFlowDependencies) (string, error) {
	setup, err := prepareBrowserFlow(ctx, options, dependencies)
	if err != nil {
		return "", err
	}

	callbackResults := make(chan browserCallbackResult, 1)
	callbackServer, err := dependencies.startCallbackServer(callbackPorts(options), setup.state, callbackResults)
	if err != nil {
		return "", formatCallbackStartupError(options, err)
	}
	defer func() { _ = callbackServer.close() }()

	if options.CallbackPort == 0 && callbackServer.port == CallbackFallbackPort && options.Verbose {
		_, _ = fmt.Fprintf(dependencies.stderr, "# Port %d is busy, using fallback port %d...\n", CallbackPort, CallbackFallbackPort)
	}

	redirectURI := fmt.Sprintf("http://localhost:%d/callback", callbackServer.port)
	authURL := setup.authorizationURL(options, redirectURI)

	presentBrowserAuthorization(authURL, dependencies)
	callbackResult, err := waitForBrowserCallback(ctx, resolveAuthTimeout(options.AuthTimeout), callbackResults, callbackServer, dependencies)
	if err != nil {
		return "", err
	}

	shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), CallbackShutdownTimeout)
	defer cancelShutdown()
	if err := callbackServer.shutdown(shutdownContext); err != nil {
		return "", fmt.Errorf("failed to stop callback server: %w", err)
	}

	authorizationCode, err := browserAuthorizationCode(callbackResult, setup.state, options.ProviderURL)
	if err != nil {
		return "", err
	}

	if options.Verbose {
		_, _ = fmt.Fprintln(dependencies.stderr, "# ✓ Authentication successful!")
		_, _ = fmt.Fprintln(dependencies.stderr, "# Exchanging authorization code for tokens...")
	}

	token, err := setup.exchangeAuthorizationCode(ctx, options, authorizationCode, redirectURI)
	if err != nil {
		return "", err
	}

	if options.Verbose {
		if options.TokenType == config.TokenTypeID {
			_, _ = fmt.Fprintln(dependencies.stderr, "# ✓ Successfully obtained ID token")
		} else {
			_, _ = fmt.Fprintln(dependencies.stderr, "# ✓ Successfully obtained access token")
		}
	}

	return token, nil
}

func prepareBrowserFlow(ctx context.Context, options OIDCOptions, dependencies browserFlowDependencies) (browserFlowSetup, error) {
	if err := ctx.Err(); err != nil {
		return browserFlowSetup{}, err
	}

	state, err := dependencies.generateRandomString(32)
	if err != nil {
		return browserFlowSetup{}, fmt.Errorf("failed to generate state: %w", err)
	}
	codeVerifier, codeChallenge, resolvedPKCEMethod, err := dependencies.generatePKCE(string(options.PKCEMethod))
	if err != nil {
		return browserFlowSetup{}, err
	}

	client, err := dependencies.newHTTPClient(options.SSLVerify, options.CABundle)
	if err != nil {
		return browserFlowSetup{}, err
	}
	endpoints, err := dependencies.discoverEndpoints(ctx, client, options.ProviderURL)
	if err != nil {
		return browserFlowSetup{}, err
	}
	if err := endpoints.validateBrowserFlow(); err != nil {
		return browserFlowSetup{}, err
	}

	return browserFlowSetup{
		state:              state,
		codeVerifier:       codeVerifier,
		codeChallenge:      codeChallenge,
		resolvedPKCEMethod: resolvedPKCEMethod,
		client:             client,
		endpoints:          endpoints,
	}, nil
}

func presentBrowserAuthorization(authURL string, dependencies browserFlowDependencies) {
	printBrowserAuthenticationInstructions(dependencies.stderr, authURL)
	if err := dependencies.openBrowser(authURL); err != nil {
		_, _ = fmt.Fprintf(dependencies.stderr, "# ⚠ Could not open browser automatically: %v\n", err)
		_, _ = fmt.Fprintln(dependencies.stderr, "#")
		_, _ = fmt.Fprintln(dependencies.stderr, "# 📋 Please manually open this URL in your browser:")
		_, _ = fmt.Fprintf(dependencies.stderr, "# %s\n", authURL)
	} else {
		_, _ = fmt.Fprintln(dependencies.stderr, "# ✓ Browser opened successfully")
	}
	printBrowserAuthenticationWait(dependencies.stderr)
}

func callbackPorts(options OIDCOptions) []int {
	if options.CallbackPort > 0 {
		return []int{options.CallbackPort}
	}
	return []int{CallbackPort, CallbackFallbackPort}
}

func formatCallbackStartupError(options OIDCOptions, err error) error {
	if options.CallbackPort > 0 {
		return fmt.Errorf("callback port %d is in use, please free it or configure a different radosgw_oidc_callback_port: %w", options.CallbackPort, err)
	}
	return fmt.Errorf("both callback ports (%d and %d) are in use, please free one of them: %w", CallbackPort, CallbackFallbackPort, err)
}

func resolveAuthTimeout(timeout time.Duration) time.Duration {
	if timeout > 0 {
		return timeout
	}
	return AuthTimeout
}

func waitForBrowserCallback(ctx context.Context, authTimeout time.Duration, results <-chan browserCallbackResult, server *browserCallbackServer, dependencies browserFlowDependencies) (browserCallbackResult, error) {
	timeout := dependencies.newTimer(authTimeout)
	defer timeout.Stop()

	progress := dependencies.newProgress()
	select {
	case result := <-results:
		progress.Stop()
		return result, nil
	case err := <-server.errors:
		progress.StopQuiet()
		return browserCallbackResult{}, fmt.Errorf("callback server failed: %w", err)
	case <-timeout.Done():
		progress.StopQuiet()
		return browserCallbackResult{}, fmt.Errorf("authentication timed out after %v", authTimeout)
	case <-ctx.Done():
		progress.StopQuiet()
		return browserCallbackResult{}, ctx.Err()
	}
}

func browserAuthorizationCode(result browserCallbackResult, expectedState, providerURL string) (string, error) {
	if result.errorCode != "" {
		return "", FormatOIDCError(result.errorCode, result.errorDescription, providerURL)
	}
	if result.code == "" {
		return "", fmt.Errorf("no authorization code received")
	}
	if expectedState == "" || subtle.ConstantTimeCompare([]byte(result.state), []byte(expectedState)) != 1 {
		return "", fmt.Errorf("security error: state parameter mismatch")
	}

	return result.code, nil
}

func (setup browserFlowSetup) exchangeAuthorizationCode(ctx context.Context, options OIDCOptions, authorizationCode, redirectURI string) (string, error) {
	tokenData := url.Values{}
	tokenData.Set("grant_type", "authorization_code")
	tokenData.Set("client_id", options.ClientID)
	tokenData.Set("code", authorizationCode)
	tokenData.Set("redirect_uri", redirectURI)
	tokenData.Set("code_verifier", setup.codeVerifier)

	return exchangeBrowserAuthorizationCode(ctx, setup.client, setup.endpoints.token, tokenData, options.TokenType, options.ProviderURL)
}

func (setup browserFlowSetup) authorizationURL(options OIDCOptions, redirectURI string) string {
	authURL, err := url.Parse(setup.endpoints.authorization)
	if err != nil {
		return setup.endpoints.authorization
	}
	authParams := authURL.Query()
	authParams.Set("client_id", options.ClientID)
	authParams.Set("redirect_uri", redirectURI)
	authParams.Set("response_type", "code")
	authParams.Set("scope", options.Scope)
	authParams.Set("state", setup.state)
	authParams.Set("code_challenge", setup.codeChallenge)
	authParams.Set("code_challenge_method", setup.resolvedPKCEMethod)
	authURL.RawQuery = authParams.Encode()
	return authURL.String()
}

func printBrowserAuthenticationInstructions(stderr io.Writer, authURL string) {
	_, _ = fmt.Fprintln(stderr, "#")
	_, _ = fmt.Fprintln(stderr, "# 🔐 BROWSER AUTHENTICATION REQUIRED")
	_, _ = fmt.Fprintln(stderr, "#")
	_, _ = fmt.Fprintf(stderr, "# Auth URL: %s\n", authURL)
	_, _ = fmt.Fprintln(stderr, "# Opening browser for authentication...")
}

func printBrowserAuthenticationWait(stderr io.Writer) {
	_, _ = fmt.Fprintln(stderr, "#")
	_, _ = fmt.Fprintln(stderr, "# ⏰ You have 60 seconds to complete authentication")
	_, _ = fmt.Fprintln(stderr, "#")
	_, _ = fmt.Fprintln(stderr, "# Waiting for authentication...")
}

func exchangeBrowserAuthorizationCode(ctx context.Context, client *http.Client, tokenEndpoint string, tokenData url.Values, tokenType config.TokenType, providerURL string) (string, error) {
	response, err := postOIDCForm(ctx, client, tokenEndpoint, tokenData)
	if err != nil {
		return "", fmt.Errorf("token exchange failed: %w", err)
	}
	body, err := readOIDCResponseAndClose(response)
	if err != nil {
		return "", fmt.Errorf("failed to read token response: %w", err)
	}

	tokenResponse, err := decodeOIDCTokenResponse("token exchange", response.StatusCode, body, providerURL)
	if err != nil {
		return "", err
	}

	if response.StatusCode != http.StatusOK {
		return "", oidcHTTPStatusError("token exchange", response.StatusCode, body, providerURL)
	}

	return tokenFromOIDCResponse(tokenResponse, tokenType, providerURL)
}

package auth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/config"
)

const (
	testBrowserState         = "test-state"
	testBrowserCode          = "test-code"
	testBrowserCodeVerifier  = "test-verifier"
	testBrowserCodeChallenge = "test-challenge"
)

type testBrowserFlowTimer struct {
	done    chan time.Time
	stopped bool
}

func (timer *testBrowserFlowTimer) Done() <-chan time.Time {
	return timer.done
}

func (timer *testBrowserFlowTimer) Stop() {
	timer.stopped = true
}

type testBrowserFlowProgress struct {
	stopped      bool
	stoppedQuiet bool
}

func (progress *testBrowserFlowProgress) Stop() {
	progress.stopped = true
}

func (progress *testBrowserFlowProgress) StopQuiet() {
	progress.stoppedQuiet = true
}

func TestAuthenticateBrowserFlow(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/.well-known/openid-configuration":
			writer.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(writer, `{
				"issuer":%q,
				"authorization_endpoint":%q,
				"token_endpoint":%q
			}`, serverURL(request), serverURL(request)+"/oauth2/default/v1/authorize?audience=storage", serverURL(request)+"/oauth2/default/v1/token")
			return
		case "/oauth2/default/v1/token":
		default:
			http.NotFound(writer, request)
			return
		}
		if err := request.ParseForm(); err != nil {
			t.Errorf("ParseForm() error = %v", err)
			return
		}

		wantForm := map[string]string{
			"grant_type":    "authorization_code",
			"client_id":     "test-client",
			"code":          testBrowserCode,
			"code_verifier": testBrowserCodeVerifier,
		}
		for key, want := range wantForm {
			if got := request.Form.Get(key); got != want {
				t.Errorf("token request %s = %q, want %q", key, got, want)
			}
		}
		if redirectURI := request.Form.Get("redirect_uri"); !strings.HasPrefix(redirectURI, "http://localhost:") || !strings.HasSuffix(redirectURI, "/callback") {
			t.Errorf("token request redirect_uri = %q, want loopback callback", redirectURI)
		}

		writer.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(writer, `{"access_token":"test-access-token"}`)
	}))
	t.Cleanup(tokenServer.Close)

	var stderr bytes.Buffer
	dependencies := newTestBrowserFlowDependencies(&stderr)
	dependencies.startCallbackServer = func(_ []int, expectedState string, results chan<- browserCallbackResult) (*browserCallbackServer, error) {
		return startBrowserCallbackServer(callbackListenHost, []int{0}, expectedState, results)
	}
	dependencies.openBrowser = func(authURL string) error {
		parsedAuthURL, err := url.Parse(authURL)
		if err != nil {
			return fmt.Errorf("parse authorization URL: %w", err)
		}
		if parsedAuthURL.Path != "/oauth2/default/v1/authorize" {
			return fmt.Errorf("authorization path = %q", parsedAuthURL.Path)
		}

		query := parsedAuthURL.Query()
		wantQuery := map[string]string{
			"audience":              "storage",
			"client_id":             "test-client",
			"response_type":         "code",
			"scope":                 "openid profile",
			"state":                 testBrowserState,
			"code_challenge":        testBrowserCodeChallenge,
			"code_challenge_method": PKCEMethodS256,
		}
		for key, want := range wantQuery {
			if got := query.Get(key); got != want {
				return fmt.Errorf("authorization query %s = %q, want %q", key, got, want)
			}
		}

		// A stray request with the wrong state must be rejected without aborting
		// the real callback.
		forgedURL, err := url.Parse(query.Get("redirect_uri"))
		if err != nil {
			return fmt.Errorf("parse redirect URI: %w", err)
		}
		forgedQuery := forgedURL.Query()
		forgedQuery.Set("code", "forged-code")
		forgedQuery.Set("state", "wrong-state")
		forgedURL.RawQuery = forgedQuery.Encode()

		forgedResponse, err := http.Get(forgedURL.String()) //nolint:gosec // Test exercises the loopback callback server.
		if err != nil {
			return fmt.Errorf("invoke forged callback: %w", err)
		}
		_, _ = io.Copy(io.Discard, forgedResponse.Body)
		_ = forgedResponse.Body.Close()
		if forgedResponse.StatusCode != http.StatusBadRequest {
			return fmt.Errorf("forged callback status = %d, want %d", forgedResponse.StatusCode, http.StatusBadRequest)
		}

		callbackURL, err := url.Parse(query.Get("redirect_uri"))
		if err != nil {
			return fmt.Errorf("parse redirect URI: %w", err)
		}
		callbackQuery := callbackURL.Query()
		callbackQuery.Set("code", testBrowserCode)
		callbackQuery.Set("state", testBrowserState)
		callbackURL.RawQuery = callbackQuery.Encode()

		response, err := http.Get(callbackURL.String()) //nolint:gosec // Test exercises the loopback callback server.
		if err != nil {
			return fmt.Errorf("invoke callback: %w", err)
		}
		defer func() {
			_, _ = io.Copy(io.Discard, response.Body)
			_ = response.Body.Close()
		}()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("callback status = %d", response.StatusCode)
		}
		return nil
	}
	dependencies.newHTTPClient = func(sslVerify bool, _ string) (*http.Client, error) {
		if !sslVerify {
			t.Error("sslVerify = false, want true")
		}
		return tokenServer.Client(), nil
	}
	dependencies.discoverEndpoints = discoverOIDCEndpoints
	options := testOIDCOptions()
	options.ProviderURL = tokenServer.URL + "/"
	options.Scope = "openid profile"
	options.Verbose = true

	token, err := authenticateBrowserFlow(t.Context(), options, dependencies)

	if err != nil {
		t.Fatalf("authenticateBrowserFlow() error = %v", err)
	}
	if token != "test-access-token" {
		t.Errorf("token = %q, want test-access-token", token)
	}

	for _, want := range []string{
		"# ✓ Browser opened successfully",
		"# ✓ Authentication successful!",
		"# ✓ Successfully obtained access token",
	} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr does not contain %q:\n%s", want, stderr.String())
		}
	}
}

func TestAuthenticateBrowserFlowBrowserFallback(t *testing.T) {
	var stderr bytes.Buffer
	dependencies := newTestBrowserFlowDependencies(&stderr)
	dependencies.startCallbackServer = func(_ []int, _ string, results chan<- browserCallbackResult) (*browserCallbackServer, error) {
		results <- browserCallbackResult{code: testBrowserCode, state: testBrowserState}
		return newTestBrowserCallbackServer(CallbackFallbackPort), nil
	}
	dependencies.openBrowser = func(string) error { return errors.New("browser unavailable") }
	options := testOIDCOptions()
	options.PKCEMethod = "plain"
	options.Verbose = true

	token, err := authenticateBrowserFlow(t.Context(), options, dependencies)

	if err != nil {
		t.Fatalf("authenticateBrowserFlow() error = %v", err)
	}
	if token != "test-access-token" {
		t.Errorf("token = %q, want test-access-token", token)
	}

	for _, want := range []string{
		fmt.Sprintf("using fallback port %d", CallbackFallbackPort),
		"Could not open browser automatically: browser unavailable",
		"Please manually open this URL",
	} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr does not contain %q:\n%s", want, stderr.String())
		}
	}
}

func TestAuthenticateBrowserFlowErrors(t *testing.T) {
	tests := []struct {
		name        string
		configure   func(*browserFlowDependencies)
		wantContain string
	}{
		{
			name: "state generation",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.generateRandomString = func(int) (string, error) {
					return "", errors.New("random source failed")
				}
			},
			wantContain: "failed to generate state: random source failed",
		},
		{
			name: "PKCE generation",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.generatePKCE = func(string) (string, string, string, error) {
					return "", "", "", errors.New("invalid PKCE method")
				}
			},
			wantContain: "invalid PKCE method",
		},
		{
			name: "OIDC discovery",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.discoverEndpoints = func(context.Context, *http.Client, string) (oidcEndpoints, error) {
					return oidcEndpoints{}, errors.New("discovery failed")
				}
			},
			wantContain: "discovery failed",
		},
		{
			name: "missing browser endpoint",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.discoverEndpoints = func(context.Context, *http.Client, string) (oidcEndpoints, error) {
					return oidcEndpoints{token: "https://oidc.example.com/token"}, nil
				}
			},
			wantContain: "authorization_endpoint",
		},
		{
			name: "callback server startup",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.startCallbackServer = func([]int, string, chan<- browserCallbackResult) (*browserCallbackServer, error) {
					return nil, errors.New("listen failed")
				}
			},
			wantContain: "both callback ports",
		},
		{
			name: "callback server runtime",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.startCallbackServer = func([]int, string, chan<- browserCallbackResult) (*browserCallbackServer, error) {
					server := newTestBrowserCallbackServer(CallbackPort)
					serverErrors := make(chan error, 1)
					serverErrors <- errors.New("serve failed")
					server.errors = serverErrors
					return server, nil
				}
			},
			wantContain: "callback server failed: serve failed",
		},
		{
			name: "timeout",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.startCallbackServer = func([]int, string, chan<- browserCallbackResult) (*browserCallbackServer, error) {
					return newTestBrowserCallbackServer(CallbackPort), nil
				}
				dependencies.newTimer = func(time.Duration) browserFlowTimer {
					timer := &testBrowserFlowTimer{done: make(chan time.Time, 1)}
					timer.done <- time.Now()
					return timer
				}
			},
			wantContain: "authentication timed out",
		},
		{
			name: "callback server shutdown",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.startCallbackServer = func(_ []int, _ string, results chan<- browserCallbackResult) (*browserCallbackServer, error) {
					results <- browserCallbackResult{code: testBrowserCode, state: testBrowserState}
					server := newTestBrowserCallbackServer(CallbackPort)
					server.shutdown = func(context.Context) error { return errors.New("shutdown failed") }
					return server, nil
				}
			},
			wantContain: "failed to stop callback server: shutdown failed",
		},
		{
			name: "provider callback error",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.startCallbackServer = func(_ []int, _ string, results chan<- browserCallbackResult) (*browserCallbackServer, error) {
					results <- browserCallbackResult{errorCode: "access_denied", errorDescription: "cancelled"}
					return newTestBrowserCallbackServer(CallbackPort), nil
				}
			},
			wantContain: "access denied",
		},
		{
			name: "missing authorization code",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.startCallbackServer = func(_ []int, _ string, results chan<- browserCallbackResult) (*browserCallbackServer, error) {
					results <- browserCallbackResult{state: testBrowserState}
					return newTestBrowserCallbackServer(CallbackPort), nil
				}
			},
			wantContain: "no authorization code received",
		},
		{
			name: "state mismatch",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.startCallbackServer = func(_ []int, _ string, results chan<- browserCallbackResult) (*browserCallbackServer, error) {
					results <- browserCallbackResult{code: testBrowserCode, state: "unexpected-state"}
					return newTestBrowserCallbackServer(CallbackPort), nil
				}
			},
			wantContain: "security error: state parameter mismatch",
		},
		{
			name: "token exchange transport",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.newHTTPClient = func(bool, string) (*http.Client, error) {
					return newBrowserTokenClient(0, "", errors.New("connection failed")), nil
				}
			},
			wantContain: "token exchange failed",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dependencies := newTestBrowserFlowDependencies(io.Discard)
			test.configure(&dependencies)

			_, err := authenticateBrowserFlow(t.Context(), testOIDCOptions(), dependencies)

			if err == nil || !strings.Contains(err.Error(), test.wantContain) {
				t.Errorf("authenticateBrowserFlow() error = %v, want containing %q", err, test.wantContain)
			}
		})
	}
}

func TestAuthenticateBrowserFlowStopsWaitResources(t *testing.T) {
	for _, test := range []struct {
		name             string
		configure        func(*browserFlowDependencies)
		wantProgressStop bool
		wantQuietStop    bool
	}{
		{
			name:             "callback",
			configure:        func(*browserFlowDependencies) {},
			wantProgressStop: true,
		},
		{
			name: "server error",
			configure: func(dependencies *browserFlowDependencies) {
				dependencies.startCallbackServer = func([]int, string, chan<- browserCallbackResult) (*browserCallbackServer, error) {
					server := newTestBrowserCallbackServer(CallbackPort)
					serverErrors := make(chan error, 1)
					serverErrors <- errors.New("serve failed")
					server.errors = serverErrors
					return server, nil
				}
			},
			wantQuietStop: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			timer := &testBrowserFlowTimer{done: make(chan time.Time)}
			progress := &testBrowserFlowProgress{}
			dependencies := newTestBrowserFlowDependencies(io.Discard)
			dependencies.newTimer = func(time.Duration) browserFlowTimer { return timer }
			dependencies.newProgress = func() browserFlowProgress { return progress }
			test.configure(&dependencies)

			_, _ = authenticateBrowserFlow(t.Context(), testOIDCOptions(), dependencies)

			if !timer.stopped {
				t.Error("authentication timer was not stopped")
			}
			if progress.stopped != test.wantProgressStop {
				t.Errorf("progress stopped = %v, want %v", progress.stopped, test.wantProgressStop)
			}
			if progress.stoppedQuiet != test.wantQuietStop {
				t.Errorf("progress stopped quietly = %v, want %v", progress.stoppedQuiet, test.wantQuietStop)
			}
		})
	}
}

func TestAuthenticateBrowserFlowCancelsCallbackWait(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	progress := &testBrowserFlowProgress{}
	dependencies := newTestBrowserFlowDependencies(io.Discard)
	dependencies.startCallbackServer = func([]int, string, chan<- browserCallbackResult) (*browserCallbackServer, error) {
		return newTestBrowserCallbackServer(CallbackPort), nil
	}
	dependencies.openBrowser = func(string) error {
		cancel()
		return nil
	}
	dependencies.newProgress = func() browserFlowProgress { return progress }

	_, err := authenticateBrowserFlow(ctx, testOIDCOptions(), dependencies)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("authenticateBrowserFlow() error = %v, want context cancellation", err)
	}
	if !progress.stoppedQuiet {
		t.Error("authentication progress was not stopped quietly after cancellation")
	}
}

func TestExchangeBrowserAuthorizationCode(t *testing.T) {
	tokenData := url.Values{"code": {testBrowserCode}}
	tests := []struct {
		name        string
		tokenType   config.TokenType
		status      int
		body        string
		transport   error
		wantToken   string
		wantContain string
	}{
		{
			name:      "success",
			status:    http.StatusOK,
			body:      `{"access_token":"test-access-token","id_token":"test-id-token"}`,
			wantToken: "test-access-token",
		},
		{
			name:      "id_token success",
			tokenType: config.TokenTypeID,
			status:    http.StatusOK,
			body:      `{"access_token":"test-access-token","id_token":"test-id-token"}`,
			wantToken: "test-id-token",
		},
		{
			name:        "missing id_token",
			tokenType:   config.TokenTypeID,
			status:      http.StatusOK,
			body:        `{"access_token":"test-access-token"}`,
			wantContain: "no id_token received",
		},
		{
			name:        "unsupported token type",
			tokenType:   config.TokenType("refresh_token"),
			status:      http.StatusOK,
			body:        `{"access_token":"test-access-token"}`,
			wantContain: "unsupported token type",
		},
		{
			name:        "transport error",
			transport:   errors.New("connection failed"),
			wantContain: "token exchange failed",
		},
		{
			name:        "non-OK OIDC response",
			status:      http.StatusBadRequest,
			body:        `{"error":"invalid_request","error_description":"missing code verifier"}`,
			wantContain: "invalid request: the authentication request was malformed. missing code verifier",
		},
		{
			name:        "non-OK plain response",
			status:      http.StatusBadGateway,
			body:        "upstream unavailable",
			wantContain: "token exchange failed with status 502: upstream unavailable",
		},
		{
			name:        "malformed response",
			status:      http.StatusOK,
			body:        `{`,
			wantContain: "failed to parse token response",
		},
		{
			name:        "OIDC error",
			status:      http.StatusOK,
			body:        `{"error":"invalid_grant","error_description":"expired code"}`,
			wantContain: "invalid or expired",
		},
		{
			name:        "missing access token",
			status:      http.StatusOK,
			body:        `{}`,
			wantContain: "no access token received",
		},
		{
			name:        "oversized response",
			status:      http.StatusOK,
			body:        strings.Repeat("x", maxOIDCResponseBodySize+1),
			wantContain: "OIDC response body exceeds 65536-byte limit",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			token, err := exchangeBrowserAuthorizationCode(t.Context(),
				newBrowserTokenClient(test.status, test.body, test.transport),
				"https://oidc.example.com/token",
				tokenData,
				test.tokenType,
				"https://oidc.example.com")

			if token != test.wantToken {
				t.Errorf("token = %q, want %q", token, test.wantToken)
			}
			if test.wantContain == "" && err != nil {
				t.Errorf("exchangeBrowserAuthorizationCode() error = %v", err)
			}
			if test.wantContain != "" && (err == nil || !strings.Contains(err.Error(), test.wantContain)) {
				t.Errorf("exchangeBrowserAuthorizationCode() error = %v, want containing %q", err, test.wantContain)
			}
		})
	}
}

func TestExchangeBrowserAuthorizationCodeClosesResponseBody(t *testing.T) {
	body := &trackingReadCloser{Reader: strings.NewReader(`{"access_token":"test-access-token"}`)}
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       body,
		}, nil
	})}

	_, err := exchangeBrowserAuthorizationCode(t.Context(),
		client,
		"https://oidc.example.com/token",
		url.Values{},
		config.TokenTypeAccess,
		"https://oidc.example.com")

	if err != nil {
		t.Fatalf("exchangeBrowserAuthorizationCode() error = %v", err)
	}
	if !body.closed {
		t.Error("token response body was not closed")
	}
}

func TestAuthenticateBrowserFlowCustomPortAndTimeout(t *testing.T) {
	t.Run("explicit callback port and custom timeout", func(t *testing.T) {
		var gotPorts []int
		var gotTimeout time.Duration
		var gotAuthURL string

		dependencies := newTestBrowserFlowDependencies(io.Discard)
		dependencies.startCallbackServer = func(ports []int, _ string, results chan<- browserCallbackResult) (*browserCallbackServer, error) {
			gotPorts = append([]int(nil), ports...)
			results <- browserCallbackResult{code: testBrowserCode, state: testBrowserState}
			return newTestBrowserCallbackServer(9400), nil
		}
		dependencies.openBrowser = func(authURL string) error {
			gotAuthURL = authURL
			return nil
		}
		dependencies.newTimer = func(timeout time.Duration) browserFlowTimer {
			gotTimeout = timeout
			return &testBrowserFlowTimer{done: make(chan time.Time)}
		}

		options := testOIDCOptions()
		options.CallbackPort = 9400
		options.AuthTimeout = 2*time.Minute + 30*time.Second

		if _, err := authenticateBrowserFlow(t.Context(), options, dependencies); err != nil {
			t.Fatalf("authenticateBrowserFlow() error = %v", err)
		}
		if len(gotPorts) != 1 || gotPorts[0] != 9400 {
			t.Errorf("startCallbackServer ports = %v, want [9400]", gotPorts)
		}
		if gotTimeout != 2*time.Minute+30*time.Second {
			t.Errorf("newTimer timeout = %v, want 2m30s", gotTimeout)
		}
		parsed, err := url.Parse(gotAuthURL)
		if err != nil {
			t.Fatalf("url.Parse(%q) error = %v", gotAuthURL, err)
		}
		if redirectURI := parsed.Query().Get("redirect_uri"); redirectURI != "http://localhost:9400/callback" {
			t.Errorf("redirect_uri = %q, want http://localhost:9400/callback", redirectURI)
		}
	})

	t.Run("explicit port busy error reports configured port", func(t *testing.T) {
		dependencies := newTestBrowserFlowDependencies(io.Discard)
		dependencies.startCallbackServer = func([]int, string, chan<- browserCallbackResult) (*browserCallbackServer, error) {
			return nil, errors.New("address already in use")
		}
		options := testOIDCOptions()
		options.CallbackPort = 9400

		_, err := authenticateBrowserFlow(t.Context(), options, dependencies)
		if err == nil || !strings.Contains(err.Error(), "callback port 9400 is in use") {
			t.Errorf("authenticateBrowserFlow() error = %v, want explicit port error", err)
		}
	})

	t.Run("default ports use primary and fallback", func(t *testing.T) {
		var gotPorts []int
		dependencies := newTestBrowserFlowDependencies(io.Discard)
		dependencies.startCallbackServer = func(ports []int, _ string, results chan<- browserCallbackResult) (*browserCallbackServer, error) {
			gotPorts = append([]int(nil), ports...)
			results <- browserCallbackResult{code: testBrowserCode, state: testBrowserState}
			return newTestBrowserCallbackServer(CallbackPort), nil
		}

		if _, err := authenticateBrowserFlow(t.Context(), testOIDCOptions(), dependencies); err != nil {
			t.Fatalf("authenticateBrowserFlow() error = %v", err)
		}
		if len(gotPorts) != 2 || gotPorts[0] != CallbackPort || gotPorts[1] != CallbackFallbackPort {
			t.Errorf("startCallbackServer ports = %v, want [%d %d]", gotPorts, CallbackPort, CallbackFallbackPort)
		}
	})

	t.Run("custom timeout error reports configured duration", func(t *testing.T) {
		dependencies := newTestBrowserFlowDependencies(io.Discard)
		dependencies.startCallbackServer = func([]int, string, chan<- browserCallbackResult) (*browserCallbackServer, error) {
			return newTestBrowserCallbackServer(CallbackPort), nil
		}
		dependencies.newTimer = func(timeout time.Duration) browserFlowTimer {
			if timeout != 2*time.Minute {
				t.Errorf("newTimer timeout = %v, want 2m", timeout)
			}
			timer := &testBrowserFlowTimer{done: make(chan time.Time, 1)}
			timer.done <- time.Now()
			return timer
		}
		options := testOIDCOptions()
		options.AuthTimeout = 2 * time.Minute

		_, err := authenticateBrowserFlow(t.Context(), options, dependencies)
		if err == nil || !strings.Contains(err.Error(), "authentication timed out after 2m0s") {
			t.Errorf("authenticateBrowserFlow() error = %v, want 2m0s timeout message", err)
		}
	})
}

func TestAuthenticateBrowserFlowIDToken(t *testing.T) {
	var stderr bytes.Buffer
	dependencies := newTestBrowserFlowDependencies(&stderr)
	dependencies.newHTTPClient = func(bool, string) (*http.Client, error) {
		return newBrowserTokenClient(http.StatusOK, `{"access_token":"opaque-access-token","id_token":"signed-id-token"}`, nil), nil
	}
	options := testOIDCOptions()
	options.TokenType = config.TokenTypeID
	options.Verbose = true

	token, err := authenticateBrowserFlow(t.Context(), options, dependencies)
	if err != nil {
		t.Fatalf("authenticateBrowserFlow() error = %v", err)
	}
	if token != "signed-id-token" {
		t.Errorf("token = %q, want signed-id-token", token)
	}
	if !strings.Contains(stderr.String(), "# ✓ Successfully obtained ID token") {
		t.Errorf("stderr = %q, want ID token success message", stderr.String())
	}
}

func newTestBrowserFlowDependencies(stderr io.Writer) browserFlowDependencies {
	return browserFlowDependencies{
		stderr: stderr,
		generateRandomString: func(int) (string, error) {
			return testBrowserState, nil
		},
		generatePKCE: func(string) (string, string, string, error) {
			return testBrowserCodeVerifier, testBrowserCodeChallenge, PKCEMethodS256, nil
		},
		startCallbackServer: func(_ []int, _ string, results chan<- browserCallbackResult) (*browserCallbackServer, error) {
			results <- browserCallbackResult{code: testBrowserCode, state: testBrowserState}
			return newTestBrowserCallbackServer(CallbackPort), nil
		},
		openBrowser: func(string) error { return nil },
		newHTTPClient: func(bool, string) (*http.Client, error) {
			return newBrowserTokenClient(http.StatusOK, `{"access_token":"test-access-token"}`, nil), nil
		},
		discoverEndpoints: func(context.Context, *http.Client, string) (oidcEndpoints, error) {
			return oidcEndpoints{
				authorization: "https://oidc.example.com/authorize",
				token:         "https://oidc.example.com/token",
			}, nil
		},
		newTimer: func(time.Duration) browserFlowTimer {
			return &testBrowserFlowTimer{done: make(chan time.Time)}
		},
		newProgress: func() browserFlowProgress { return &testBrowserFlowProgress{} },
	}
}

func newTestBrowserCallbackServer(port int) *browserCallbackServer {
	return &browserCallbackServer{
		port:     port,
		errors:   make(chan error),
		shutdown: func(context.Context) error { return nil },
		close:    func() error { return nil },
	}
}

func newBrowserTokenClient(status int, body string, transportError error) *http.Client {
	return &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		if transportError != nil {
			return nil, transportError
		}
		return &http.Response{
			StatusCode: status,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})}
}

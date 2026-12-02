package httpclient

import (
	"crypto/tls"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func TestNew(t *testing.T) {
	const requestTimeout = 15 * time.Second
	tests := []struct {
		name          string
		verifyTLS     bool
		wantTransport bool
	}{
		{
			name:          "TLS verification enabled",
			verifyTLS:     true,
			wantTransport: false,
		},
		{
			name:          "TLS verification disabled",
			verifyTLS:     false,
			wantTransport: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := New(tt.verifyTLS, requestTimeout)
			if client.Timeout != requestTimeout {
				t.Errorf("client timeout = %v, want %v", client.Timeout, requestTimeout)
			}

			hasTransport := client.Transport != nil
			if hasTransport != tt.wantTransport {
				t.Errorf("client transport configured = %v, want %v", hasTransport, tt.wantTransport)
			}
			if !tt.wantTransport {
				return
			}

			transport, ok := client.Transport.(*http.Transport)
			if !ok {
				t.Fatalf("client transport = %T, want *http.Transport", client.Transport)
			}
			if transport.TLSClientConfig == nil || !transport.TLSClientConfig.InsecureSkipVerify {
				t.Fatal("client transport did not disable TLS verification")
			}
			assertClonedDefaultTransport(t, transport)
		})
	}
}

func assertClonedDefaultTransport(t *testing.T, transport *http.Transport) {
	t.Helper()

	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		t.Skip("http.DefaultTransport is not an *http.Transport")
	}
	if transport == defaultTransport {
		t.Error("insecure transport must not mutate http.DefaultTransport")
	}
	if transport.Proxy == nil && defaultTransport.Proxy != nil {
		t.Error("insecure transport did not preserve proxy configuration")
	}
	if transport.ForceAttemptHTTP2 != defaultTransport.ForceAttemptHTTP2 {
		t.Errorf("ForceAttemptHTTP2 = %v, want %v", transport.ForceAttemptHTTP2, defaultTransport.ForceAttemptHTTP2)
	}
	if transport.MaxIdleConns != defaultTransport.MaxIdleConns {
		t.Errorf("MaxIdleConns = %d, want %d", transport.MaxIdleConns, defaultTransport.MaxIdleConns)
	}
	if transport.IdleConnTimeout != defaultTransport.IdleConnTimeout {
		t.Errorf("IdleConnTimeout = %v, want %v", transport.IdleConnTimeout, defaultTransport.IdleConnTimeout)
	}
	if transport.TLSHandshakeTimeout != defaultTransport.TLSHandshakeTimeout {
		t.Errorf("TLSHandshakeTimeout = %v, want %v", transport.TLSHandshakeTimeout, defaultTransport.TLSHandshakeTimeout)
	}
}

func TestNewUsesIndependentTLSConfigurations(t *testing.T) {
	firstTransport := New(false, time.Second).Transport.(*http.Transport)
	secondTransport := New(false, time.Second).Transport.(*http.Transport)

	firstTransport.TLSClientConfig.ServerName = "first.example.com"
	if secondTransport.TLSClientConfig.ServerName != "" {
		t.Errorf("second TLS server name = %q, want empty", secondTransport.TLSClientConfig.ServerName)
	}
}

func TestNewClonesDefaultTLSConfiguration(t *testing.T) {
	originalDefault := http.DefaultTransport
	defaultTransport, ok := originalDefault.(*http.Transport)
	if !ok {
		t.Skip("http.DefaultTransport is not an *http.Transport")
	}

	customDefault := defaultTransport.Clone()
	customDefault.TLSClientConfig = &tls.Config{ServerName: "default.example.com"}
	http.DefaultTransport = customDefault
	t.Cleanup(func() { http.DefaultTransport = originalDefault })

	transport := New(false, time.Second).Transport.(*http.Transport)
	if transport.TLSClientConfig == customDefault.TLSClientConfig {
		t.Fatal("client transport reused the default TLS configuration")
	}
	if transport.TLSClientConfig.ServerName != customDefault.TLSClientConfig.ServerName {
		t.Errorf("TLS server name = %q, want %q", transport.TLSClientConfig.ServerName, customDefault.TLSClientConfig.ServerName)
	}
	if !transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("client transport did not disable TLS verification")
	}
}

func TestNewHandlesCustomDefaultRoundTripper(t *testing.T) {
	originalDefault := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("custom default transport should not be called")
	})
	t.Cleanup(func() { http.DefaultTransport = originalDefault })

	transport := New(false, time.Second).Transport.(*http.Transport)
	if transport.Proxy == nil {
		t.Fatal("fallback transport did not configure environment proxy support")
	}
	if transport.TLSClientConfig == nil || !transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("fallback transport did not disable TLS verification")
	}
}

func TestClientTimeout(t *testing.T) {
	const requestTimeout = 10 * time.Millisecond
	client := New(true, requestTimeout)
	client.Transport = roundTripFunc(func(request *http.Request) (*http.Response, error) {
		select {
		case <-request.Context().Done():
			return nil, request.Context().Err()
		case <-time.After(time.Second):
			return nil, errors.New("request context was not cancelled")
		}
	})

	response, err := client.Get("http://service.example.com")
	if response != nil {
		defer func() { _ = response.Body.Close() }()
	}
	if err == nil {
		t.Fatal("HTTP request expected a timeout error")
	}

	var urlError *url.Error
	if !errors.As(err, &urlError) || !urlError.Timeout() {
		t.Errorf("HTTP request error = %v, want a timeout", err)
	}
}

func TestNewWithOptionsCABundle(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	caBundlePath := filepath.Join(t.TempDir(), "ca.pem")
	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: server.Certificate().Raw,
	})
	if err := os.WriteFile(caBundlePath, pemBytes, 0o600); err != nil {
		t.Fatalf("write CA bundle: %v", err)
	}

	t.Run("trusts certificates from CA bundle", func(t *testing.T) {
		client, err := NewWithOptions(Options{
			VerifyTLS:      true,
			CABundlePath:   caBundlePath,
			RequestTimeout: 5 * time.Second,
		})
		if err != nil {
			t.Fatalf("NewWithOptions() error = %v", err)
		}
		response, err := client.Get(server.URL)
		if err != nil {
			t.Fatalf("GET with CA bundle error = %v", err)
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Errorf("status = %d, want %d", response.StatusCode, http.StatusOK)
		}
	})

	t.Run("rejects untrusted certificate without CA bundle", func(t *testing.T) {
		client, err := NewWithOptions(Options{
			VerifyTLS:      true,
			RequestTimeout: 5 * time.Second,
		})
		if err != nil {
			t.Fatalf("NewWithOptions() error = %v", err)
		}
		response, err := client.Get(server.URL)
		if response != nil {
			_ = response.Body.Close()
		}
		if err == nil {
			t.Fatal("GET without CA bundle unexpectedly succeeded")
		}
	})

	t.Run("returns error for missing CA bundle", func(t *testing.T) {
		_, err := NewWithOptions(Options{
			VerifyTLS:      true,
			CABundlePath:   filepath.Join(t.TempDir(), "missing.pem"),
			RequestTimeout: time.Second,
		})
		if err == nil || !strings.Contains(err.Error(), "read CA bundle") {
			t.Errorf("NewWithOptions() error = %v, want read CA bundle error", err)
		}
	})

	t.Run("returns error for invalid PEM CA bundle", func(t *testing.T) {
		invalidPath := filepath.Join(t.TempDir(), "invalid.pem")
		if err := os.WriteFile(invalidPath, []byte("not a certificate"), 0o600); err != nil {
			t.Fatalf("write invalid CA bundle: %v", err)
		}
		_, err := NewWithOptions(Options{
			VerifyTLS:      true,
			CABundlePath:   invalidPath,
			RequestTimeout: time.Second,
		})
		if err == nil || !strings.Contains(err.Error(), "no valid PEM certificates found") {
			t.Errorf("NewWithOptions() error = %v, want invalid PEM error", err)
		}
	})

	t.Run("ignores CA bundle when TLS verification is disabled", func(t *testing.T) {
		client, err := NewWithOptions(Options{
			VerifyTLS:      false,
			CABundlePath:   filepath.Join(t.TempDir(), "missing.pem"),
			RequestTimeout: 5 * time.Second,
		})
		if err != nil {
			t.Fatalf("NewWithOptions(VerifyTLS=false) error = %v", err)
		}
		response, err := client.Get(server.URL)
		if err != nil {
			t.Fatalf("GET with VerifyTLS=false error = %v", err)
		}
		_ = response.Body.Close()
	})
}

func TestNewWithOptionsUserAgent(t *testing.T) {
	tests := []struct {
		name           string
		existingHeader string
		wantHeader     string
	}{
		{
			name:       "sets header when empty",
			wantHeader: "radosgw-assume/1.2.3",
		},
		{
			name:           "prepends header when existing is set",
			existingHeader: "aws-sdk-go-v2/1.0",
			wantHeader:     "radosgw-assume/1.2.3 aws-sdk-go-v2/1.0",
		},
		{
			name:           "does not duplicate existing product token",
			existingHeader: "radosgw-assume/1.2.3 custom-client/1.0",
			wantHeader:     "radosgw-assume/1.2.3 custom-client/1.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var receivedHeader string
			client, err := NewWithOptions(Options{
				VerifyTLS:      true,
				UserAgent:      "radosgw-assume/1.2.3",
				RequestTimeout: time.Second,
			})
			if err != nil {
				t.Fatalf("NewWithOptions() error = %v", err)
			}
			transport, ok := client.Transport.(*userAgentTransport)
			if !ok {
				t.Fatalf("client transport = %T, want *userAgentTransport", client.Transport)
			}
			transport.base = roundTripFunc(func(request *http.Request) (*http.Response, error) {
				receivedHeader = request.Header.Get("User-Agent")
				return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
			})

			request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.com", nil)
			if err != nil {
				t.Fatalf("NewRequestWithContext() error = %v", err)
			}
			if tt.existingHeader != "" {
				request.Header.Set("User-Agent", tt.existingHeader)
			}

			response, err := client.Do(request)
			if err != nil {
				t.Fatalf("client.Do() error = %v", err)
			}
			_ = response.Body.Close()

			if receivedHeader != tt.wantHeader {
				t.Errorf("received User-Agent = %q, want %q", receivedHeader, tt.wantHeader)
			}
			if gotOriginal := request.Header.Get("User-Agent"); gotOriginal != tt.existingHeader {
				t.Errorf("original request User-Agent mutated to %q, want %q", gotOriginal, tt.existingHeader)
			}
		})
	}
}

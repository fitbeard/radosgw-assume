// Package httpclient provides HTTP clients with the shared transport behavior
// required by RadosGW and OIDC endpoints.
package httpclient

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Options configures HTTP client timeouts, TLS certificate verification, and
// request headers.
type Options struct {
	VerifyTLS      bool
	CABundlePath   string
	UserAgent      string
	RequestTimeout time.Duration
}

// New returns an HTTP client with the supplied timeout. When TLS verification
// is disabled, the default transport is cloned so its proxy, connection pool,
// and HTTP/2 settings are preserved without mutating global state.
func New(verifyTLS bool, requestTimeout time.Duration) *http.Client {
	client := &http.Client{Timeout: requestTimeout}
	if !verifyTLS {
		client.Transport = insecureDefaultTransport()
	}
	return client
}

// NewWithOptions returns an HTTP client configured with the supplied timeout,
// TLS settings, and optional User-Agent product token.
func NewWithOptions(options Options) (*http.Client, error) {
	var client *http.Client
	if !options.VerifyTLS || options.CABundlePath == "" {
		client = New(options.VerifyTLS, options.RequestTimeout)
	} else {
		rootCAs, err := loadCABundle(options.CABundlePath)
		if err != nil {
			return nil, err
		}

		transport := clonedDefaultTransport()
		transport.TLSClientConfig.RootCAs = rootCAs
		client = &http.Client{
			Timeout:   options.RequestTimeout,
			Transport: transport,
		}
	}

	if userAgent := strings.TrimSpace(options.UserAgent); userAgent != "" {
		client.Transport = &userAgentTransport{
			base:      client.Transport,
			userAgent: userAgent,
		}
	}
	return client, nil
}

type userAgentTransport struct {
	base      http.RoundTripper
	userAgent string
}

func (transport *userAgentTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	base := transport.base
	if base == nil {
		base = http.DefaultTransport
	}

	cloned := request.Clone(request.Context())
	existing := strings.TrimSpace(cloned.Header.Get("User-Agent"))
	switch {
	case existing == "":
		cloned.Header.Set("User-Agent", transport.userAgent)
	case !strings.Contains(existing, transport.userAgent):
		cloned.Header.Set("User-Agent", transport.userAgent+" "+existing)
	}
	return base.RoundTrip(cloned)
}

func insecureDefaultTransport() *http.Transport {
	transport := clonedDefaultTransport()
	transport.TLSClientConfig.InsecureSkipVerify = true
	return transport
}

func clonedDefaultTransport() *http.Transport {
	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		defaultTransport = &http.Transport{Proxy: http.ProxyFromEnvironment}
	}

	transport := defaultTransport.Clone()
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	} else {
		transport.TLSClientConfig = transport.TLSClientConfig.Clone()
	}

	return transport
}

func loadCABundle(path string) (*x509.CertPool, error) {
	pemData, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read CA bundle %q: %w", path, err)
	}

	certPool, err := x509.SystemCertPool()
	if err != nil || certPool == nil {
		certPool = x509.NewCertPool()
	}
	if !certPool.AppendCertsFromPEM(pemData) {
		return nil, fmt.Errorf("load CA bundle %q: no valid PEM certificates found", path)
	}

	return certPool, nil
}

// Package httpclient provides HTTP clients with the shared transport behavior
// required by RadosGW and OIDC endpoints.
package httpclient

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Options configures HTTP client timeouts and TLS certificate verification.
type Options struct {
	VerifyTLS      bool
	CABundlePath   string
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

// NewWithOptions returns an HTTP client configured with the supplied timeout
// and TLS settings, optionally trusting additional PEM certificates from
// CABundlePath alongside the system root pool.
func NewWithOptions(options Options) (*http.Client, error) {
	if !options.VerifyTLS || options.CABundlePath == "" {
		return New(options.VerifyTLS, options.RequestTimeout), nil
	}

	rootCAs, err := loadCABundle(options.CABundlePath)
	if err != nil {
		return nil, err
	}

	transport := clonedDefaultTransport()
	transport.TLSClientConfig.RootCAs = rootCAs
	return &http.Client{
		Timeout:   options.RequestTimeout,
		Transport: transport,
	}, nil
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

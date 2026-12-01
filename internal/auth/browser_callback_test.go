package auth

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestListenOnCallbackPorts(t *testing.T) {
	t.Run("keeps selected port reserved", func(t *testing.T) {
		listener, port, err := listenOnCallbackPorts("127.0.0.1", 0)
		if err != nil {
			t.Fatalf("listenOnCallbackPorts() error = %v", err)
		}
		t.Cleanup(func() { _ = listener.Close() })

		duplicate, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			_ = duplicate.Close()
			t.Fatal("selected callback port was not kept reserved")
		}
	})

	t.Run("falls back when first port is busy", func(t *testing.T) {
		occupied, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("failed to occupy first port: %v", err)
		}
		t.Cleanup(func() { _ = occupied.Close() })
		occupiedPort := occupied.Addr().(*net.TCPAddr).Port

		listener, port, err := listenOnCallbackPorts("127.0.0.1", occupiedPort, 0)
		if err != nil {
			t.Fatalf("listenOnCallbackPorts() error = %v", err)
		}
		t.Cleanup(func() { _ = listener.Close() })

		if port == occupiedPort {
			t.Errorf("selected port = %d, want a fallback port", port)
		}
	})

	t.Run("reports when all ports are busy", func(t *testing.T) {
		first, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("failed to occupy first port: %v", err)
		}
		t.Cleanup(func() { _ = first.Close() })

		second, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("failed to occupy second port: %v", err)
		}
		t.Cleanup(func() { _ = second.Close() })

		_, _, err = listenOnCallbackPorts(
			"127.0.0.1",
			first.Addr().(*net.TCPAddr).Port,
			second.Addr().(*net.TCPAddr).Port,
		)
		if err == nil {
			t.Fatal("listenOnCallbackPorts() expected an error")
		}
	})

	t.Run("rejects an empty port list", func(t *testing.T) {
		_, _, err := listenOnCallbackPorts("127.0.0.1")
		if err == nil {
			t.Fatal("listenOnCallbackPorts() expected an error")
		}
	})
}

func TestBrowserCallbackHandler(t *testing.T) {
	t.Run("delivers authorization code", func(t *testing.T) {
		results := make(chan browserCallbackResult, 1)
		handler := newBrowserCallbackHandler("test-state", results)
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/callback?code=test-code&state=test-state", nil)

		handler.ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", response.Code, http.StatusOK)
		}
		result := <-results
		if result.code != "test-code" || result.state != "test-state" {
			t.Errorf("result = %+v, want code and state", result)
		}
	})

	t.Run("delivers provider error and escapes response", func(t *testing.T) {
		results := make(chan browserCallbackResult, 1)
		handler := newBrowserCallbackHandler("test-state", results)
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/callback?state=test-state&error=access_denied&error_description=%3Cscript%3Ealert(1)%3C/script%3E", nil)

		handler.ServeHTTP(response, request)

		if response.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", response.Code, http.StatusBadRequest)
		}
		if strings.Contains(response.Body.String(), "<script>alert(1)</script>") {
			t.Error("error description was not HTML-escaped")
		}
		result := <-results
		if result.errorCode != "access_denied" || result.errorDescription != "<script>alert(1)</script>" || result.state != "test-state" {
			t.Errorf("result = %+v, want provider error with state", result)
		}
	})

	t.Run("rejects mismatched state without completing flow", func(t *testing.T) {
		results := make(chan browserCallbackResult, 1)
		handler := newBrowserCallbackHandler("test-state", results)
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/callback?code=forged-code&state=wrong-state", nil)

		handler.ServeHTTP(response, request)

		if response.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", response.Code, http.StatusBadRequest)
		}
		if strings.Contains(response.Body.String(), "Authentication Successful") {
			t.Error("mismatched state must not render success page")
		}
		if len(results) != 0 {
			t.Error("mismatched state callback completed the flow")
		}

		// Legitimate callback after a stray request must still succeed.
		validResponse := httptest.NewRecorder()
		handler.ServeHTTP(validResponse, httptest.NewRequest(http.MethodGet, "/callback?code=real-code&state=test-state", nil))
		if validResponse.Code != http.StatusOK {
			t.Errorf("valid callback status = %d, want %d", validResponse.Code, http.StatusOK)
		}
		result := <-results
		if result.code != "real-code" || result.state != "test-state" {
			t.Errorf("result = %+v, want real-code and test-state", result)
		}
	})

	t.Run("rejects provider error with missing or mismatched state", func(t *testing.T) {
		for _, target := range []string{
			"/callback?error=access_denied",
			"/callback?error=access_denied&state=wrong-state",
		} {
			results := make(chan browserCallbackResult, 1)
			handler := newBrowserCallbackHandler("test-state", results)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))

			if response.Code != http.StatusBadRequest {
				t.Errorf("%s: status = %d, want %d", target, response.Code, http.StatusBadRequest)
			}
			if len(results) != 0 {
				t.Errorf("%s: forged error callback completed the flow", target)
			}
		}
	})

	t.Run("rejects incomplete callback without completing flow", func(t *testing.T) {
		for _, target := range []string{
			"/callback?code=test-code",
			"/callback?state=test-state",
		} {
			results := make(chan browserCallbackResult, 1)
			handler := newBrowserCallbackHandler("test-state", results)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))

			if response.Code != http.StatusBadRequest {
				t.Errorf("%s: status = %d, want %d", target, response.Code, http.StatusBadRequest)
			}
			if len(results) != 0 {
				t.Errorf("%s: incomplete callback completed the flow", target)
			}
		}
	})

	t.Run("duplicate callback does not block", func(t *testing.T) {
		results := make(chan browserCallbackResult, 1)
		handler := newBrowserCallbackHandler("test-state", results)
		handler.ServeHTTP(
			httptest.NewRecorder(),
			httptest.NewRequest(http.MethodGet, "/callback?code=first&state=test-state", nil),
		)

		done := make(chan struct{})
		go func() {
			handler.ServeHTTP(
				httptest.NewRecorder(),
				httptest.NewRequest(http.MethodGet, "/callback?code=second&state=test-state", nil),
			)
			close(done)
		}()

		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("duplicate callback blocked")
		}

		result := <-results
		if result.code != "first" {
			t.Errorf("result code = %q, want first", result.code)
		}
	})
}

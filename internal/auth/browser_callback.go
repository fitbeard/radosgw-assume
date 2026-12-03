package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"strconv"
	"sync"
	"syscall"
)

const callbackListenHost = "localhost"

type browserCallbackResult struct {
	code             string
	state            string
	errorCode        string
	errorDescription string
}

type browserCallbackServer struct {
	port     int
	errors   <-chan error
	shutdown func(context.Context) error
	close    func() error
}

func startBrowserCallbackServer(host string, ports []int, expectedState string, results chan<- browserCallbackResult) (*browserCallbackServer, error) {
	listeners, port, err := listenOnCallbackPorts(host, ports...)
	if err != nil {
		return nil, err
	}

	var newConnsMu sync.Mutex
	newConns := make(map[net.Conn]struct{})
	shuttingDown := false

	server := &http.Server{
		Handler:           newBrowserCallbackHandler(expectedState, results),
		ReadHeaderTimeout: CallbackReadHeaderTimeout,
		ConnState: func(conn net.Conn, state http.ConnState) {
			newConnsMu.Lock()
			if state == http.StateNew {
				if shuttingDown {
					newConnsMu.Unlock()
					_ = conn.Close()
					return
				}
				newConns[conn] = struct{}{}
			} else {
				delete(newConns, conn)
			}
			newConnsMu.Unlock()
		},
	}
	// Disable HTTP keep-alives on this single-use callback server so completed
	// requests close immediately instead of lingering during shutdown.
	server.SetKeepAlivesEnabled(false)
	// Close speculative or idle-before-first-byte connections (StateNew) as soon
	// as shutdown starts so browsers or HTTP transports with preconnected sockets
	// cannot stall graceful shutdown while still letting active responses flush.
	server.RegisterOnShutdown(func() {
		newConnsMu.Lock()
		shuttingDown = true
		connsToClose := make([]net.Conn, 0, len(newConns))
		for conn := range newConns {
			connsToClose = append(connsToClose, conn)
		}
		clear(newConns)
		newConnsMu.Unlock()

		for _, conn := range connsToClose {
			_ = conn.Close()
		}
	})
	serverErrors := make(chan error, len(listeners))
	for _, listener := range listeners {
		go func(listener net.Listener) {
			if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
				serverErrors <- err
			}
		}(listener)
	}

	return &browserCallbackServer{
		port:     port,
		errors:   serverErrors,
		shutdown: server.Shutdown,
		close:    server.Close,
	}, nil
}

func listenOnCallbackPorts(host string, ports ...int) ([]net.Listener, int, error) {
	if len(ports) == 0 {
		return nil, 0, fmt.Errorf("no callback ports configured")
	}

	var listenErrors []error
	for _, port := range ports {
		listeners, boundPort, err := listenOnCallbackPort(host, port)
		if err != nil {
			listenErrors = append(listenErrors, fmt.Errorf("port %d: %w", port, err))
			continue
		}

		return listeners, boundPort, nil
	}

	return nil, 0, errors.Join(listenErrors...)
}

// CheckCallbackPortAvailability checks whether the configured browser callback
// port (or the default primary/fallback port pair when callbackPort is 0) can
// be bound on localhost and immediately releases the test listeners.
func CheckCallbackPortAvailability(callbackPort int) (int, error) {
	options := OIDCOptions{CallbackPort: callbackPort}
	listeners, boundPort, err := listenOnCallbackPorts(callbackListenHost, callbackPorts(options)...)
	if err != nil {
		return 0, formatCallbackStartupError(options, err)
	}
	for _, listener := range listeners {
		_ = listener.Close()
	}
	return boundPort, nil
}

func listenOnCallbackPort(host string, port int) ([]net.Listener, int, error) {
	if host == callbackListenHost {
		return listenLoopbackPort(port)
	}

	listener, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return nil, 0, err
	}
	boundPort := listener.Addr().(*net.TCPAddr).Port
	return []net.Listener{listener}, boundPort, nil
}

func listenLoopbackPort(port int) ([]net.Listener, int, error) {
	ipv4Listener, ipv4Err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if ipv4Err == nil {
		boundPort := ipv4Listener.Addr().(*net.TCPAddr).Port
		ipv6Listener, ipv6Err := net.Listen("tcp6", net.JoinHostPort("::1", strconv.Itoa(boundPort)))
		if ipv6Err == nil {
			return []net.Listener{ipv4Listener, ipv6Listener}, boundPort, nil
		}
		if isAddressFamilyUnavailable(ipv6Err) {
			return []net.Listener{ipv4Listener}, boundPort, nil
		}
		_ = ipv4Listener.Close()
		return nil, 0, fmt.Errorf("ipv6 loopback: %w", ipv6Err)
	}
	if !isAddressFamilyUnavailable(ipv4Err) {
		return nil, 0, ipv4Err
	}

	ipv6Listener, ipv6Err := net.Listen("tcp6", net.JoinHostPort("::1", strconv.Itoa(port)))
	if ipv6Err != nil {
		return nil, 0, errors.Join(ipv4Err, ipv6Err)
	}
	boundPort := ipv6Listener.Addr().(*net.TCPAddr).Port
	return []net.Listener{ipv6Listener}, boundPort, nil
}

func isAddressFamilyUnavailable(err error) bool {
	return errors.Is(err, syscall.EAFNOSUPPORT) ||
		errors.Is(err, syscall.EPROTONOSUPPORT) ||
		errors.Is(err, syscall.EADDRNOTAVAIL)
}

func newBrowserCallbackHandler(expectedState string, results chan<- browserCallbackResult) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		state := query.Get("state")
		if expectedState == "" || subtle.ConstantTimeCompare([]byte(state), []byte(expectedState)) != 1 {
			http.Error(w, "invalid or missing state", http.StatusBadRequest)
			return
		}

		if errorCode := query.Get("error"); errorCode != "" {
			errorDescription := query.Get("error_description")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `
			<html lang="en">
			<head>
				<meta charset="UTF-8">
				<title>Authentication Failed</title>
				<style>
					body {
						background-color: #eee;
						margin: 0;
						padding: 0;
						font-family: sans-serif;
					}
					.placeholder {
						margin: 2em;
						padding: 2em;
						background-color: #fff;
						border-radius: 1em;
					}
				</style>
			</head>
			<body>
				<div class="placeholder">
					<h1>Authentication Failed</h1>
					<p>Error: %s</p>
					<p>Description: %s</p>
					<p>You can close this window and try again.</p>
				</div>
			</body>
			</html>
			`, html.EscapeString(errorCode), html.EscapeString(errorDescription))
			deliverBrowserCallbackResult(results, browserCallbackResult{
				state:            state,
				errorCode:        errorCode,
				errorDescription: errorDescription,
			})
			return
		}

		code := query.Get("code")
		if code == "" {
			http.Error(w, "missing authorization code", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, `
			<html lang="en">
			<head>
				<meta charset="UTF-8">
				<title>Authentication Successful</title>
				<script>setTimeout(function(){window.close()}, 3000);</script>
				<style>
					body {
						background-color: #eee;
						margin: 0;
						padding: 0;
						font-family: sans-serif;
					}
					.placeholder {
						margin: 2em;
						padding: 2em;
						background-color: #fff;
						border-radius: 1em;
					}
				</style>
			</head>
			<body>
				<div class="placeholder">
					<h1>Authentication Successful</h1>
					<p>You have successfully authenticated with RadosGW. You can now close this window and return to your terminal.</p>
				</div>
			</body>
			</html>
			`)
		deliverBrowserCallbackResult(results, browserCallbackResult{code: code, state: state})
	})

	return mux
}

func deliverBrowserCallbackResult(results chan<- browserCallbackResult, result browserCallbackResult) {
	select {
	case results <- result:
	default:
		// A callback has already completed the flow. Never block a duplicate or
		// late browser request while the server is shutting down.
	}
}

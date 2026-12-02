package auth

import (
	"reflect"
	"strings"
	"testing"
)

func TestBrowserOpenCommand(t *testing.T) {
	const authURL = "https://idp.example.com/authorize?client_id=test&state=abc"

	tests := []struct {
		name     string
		goos     string
		url      string
		wantCmd  string
		wantArgs []string
		wantErr  string
	}{
		{
			name:     "darwin uses open",
			goos:     "darwin",
			url:      authURL,
			wantCmd:  "open",
			wantArgs: []string{authURL},
		},
		{
			name:     "linux uses xdg-open",
			goos:     "linux",
			url:      authURL,
			wantCmd:  "xdg-open",
			wantArgs: []string{authURL},
		},
		{
			name:     "freebsd uses xdg-open",
			goos:     "freebsd",
			url:      "http://localhost:8080/callback",
			wantCmd:  "xdg-open",
			wantArgs: []string{"http://localhost:8080/callback"},
		},
		{
			name:    "rejects non-http scheme",
			goos:    "darwin",
			url:     "file:///etc/passwd",
			wantErr: "unsupported browser URL scheme",
		},
		{
			name:    "rejects flag-like argument",
			goos:    "darwin",
			url:     "-a",
			wantErr: "invalid browser URL",
		},
		{
			name:    "rejects empty URL",
			goos:    "linux",
			url:     "",
			wantErr: "invalid browser URL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, args, err := browserOpenCommand(tt.goos, tt.url)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("browserOpenCommand() error = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("browserOpenCommand() error = %v", err)
			}
			if cmd != tt.wantCmd {
				t.Errorf("command = %q, want %q", cmd, tt.wantCmd)
			}
			if !reflect.DeepEqual(args, tt.wantArgs) {
				t.Errorf("args = %v, want %v", args, tt.wantArgs)
			}
		})
	}
}

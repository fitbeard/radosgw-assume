package credentials

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadOIDCTokenFile(t *testing.T) {
	t.Run("trims whitespace and trailing newline", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "token")
		if err := os.WriteFile(path, []byte("  header.payload.signature\r\n"), 0o600); err != nil {
			t.Fatalf("write token file: %v", err)
		}

		token, err := readOIDCTokenFile(path)
		if err != nil {
			t.Fatalf("readOIDCTokenFile() error = %v", err)
		}
		if token != "header.payload.signature" {
			t.Errorf("readOIDCTokenFile() = %q, want %q", token, "header.payload.signature")
		}
	})

	t.Run("follows rotated symlink like Kubernetes projected token", func(t *testing.T) {
		dir := t.TempDir()
		first := filepath.Join(dir, "token-v1")
		second := filepath.Join(dir, "token-v2")
		link := filepath.Join(dir, "token")
		if err := os.WriteFile(first, []byte("token-v1\n"), 0o600); err != nil {
			t.Fatalf("write first token: %v", err)
		}
		if err := os.WriteFile(second, []byte("token-v2\n"), 0o600); err != nil {
			t.Fatalf("write second token: %v", err)
		}
		if err := os.Symlink(first, link); err != nil {
			t.Fatalf("create symlink: %v", err)
		}

		gotFirst, err := readOIDCTokenFile(link)
		if err != nil || gotFirst != "token-v1" {
			t.Fatalf("readOIDCTokenFile(v1) = (%q, %v), want token-v1", gotFirst, err)
		}

		tmpLink := filepath.Join(dir, "token.next")
		if err := os.Symlink(second, tmpLink); err != nil {
			t.Fatalf("create next symlink: %v", err)
		}
		if err := os.Rename(tmpLink, link); err != nil {
			t.Fatalf("swap symlink: %v", err)
		}

		gotSecond, err := readOIDCTokenFile(link)
		if err != nil || gotSecond != "token-v2" {
			t.Fatalf("readOIDCTokenFile(v2) = (%q, %v), want token-v2", gotSecond, err)
		}
	})

	t.Run("accepts exact size limit", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "exact")
		content := strings.Repeat("a", maxOIDCTokenFileSize)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write exact token: %v", err)
		}
		got, err := readOIDCTokenFile(path)
		if err != nil {
			t.Fatalf("readOIDCTokenFile() error = %v", err)
		}
		if len(got) != maxOIDCTokenFileSize {
			t.Errorf("len(token) = %d, want %d", len(got), maxOIDCTokenFileSize)
		}
	})

	t.Run("rejects file exceeding size limit", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "oversized")
		if err := os.WriteFile(path, []byte(strings.Repeat("a", maxOIDCTokenFileSize+1)), 0o600); err != nil {
			t.Fatalf("write oversized token: %v", err)
		}
		_, err := readOIDCTokenFile(path)
		if err == nil || !strings.Contains(err.Error(), "exceeds maximum size") {
			t.Errorf("readOIDCTokenFile() error = %v, want exceeds maximum size error", err)
		}
	})

	t.Run("rejects empty or whitespace-only file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "empty")
		if err := os.WriteFile(path, []byte("  \n\t\r\n"), 0o600); err != nil {
			t.Fatalf("write empty token: %v", err)
		}
		_, err := readOIDCTokenFile(path)
		if err == nil || !strings.Contains(err.Error(), "is empty") {
			t.Errorf("readOIDCTokenFile() error = %v, want empty error", err)
		}
	})

	t.Run("rejects missing file", func(t *testing.T) {
		_, err := readOIDCTokenFile(filepath.Join(t.TempDir(), "missing"))
		if err == nil || !strings.Contains(err.Error(), "read OIDC token file") {
			t.Errorf("readOIDCTokenFile() error = %v, want read error", err)
		}
	})
}

func TestResolveOIDCToken(t *testing.T) {
	tests := []struct {
		name             string
		profileTokenFile string
		env              map[string]string
		fileTokens       map[string]string
		wantToken        string
		wantFilePath     string
		wantErrContain   string
	}{
		{
			name:             "env token overrides profile token file",
			profileTokenFile: "/profile/token",
			env: map[string]string{
				"RADOSGW_OIDC_TOKEN": "env-direct-token",
			},
			wantToken: "env-direct-token",
		},
		{
			name:             "env token file overrides profile token file",
			profileTokenFile: "/profile/token",
			env: map[string]string{
				"RADOSGW_OIDC_TOKEN_FILE": "/env/token",
			},
			fileTokens: map[string]string{
				"/env/token": "env-file-token",
			},
			wantToken:    "env-file-token",
			wantFilePath: "/env/token",
		},
		{
			name:             "falls back to profile token file",
			profileTokenFile: "/profile/token",
			fileTokens: map[string]string{
				"/profile/token": "profile-file-token",
			},
			wantToken:    "profile-file-token",
			wantFilePath: "/profile/token",
		},
		{
			name: "rejects both env token and env token file",
			env: map[string]string{
				"RADOSGW_OIDC_TOKEN":      "direct-token",
				"RADOSGW_OIDC_TOKEN_FILE": "/env/token",
			},
			wantErrContain: "cannot be used together",
		},
		{
			name:           "errors when no token or token file configured",
			wantErrContain: "RADOSGW_OIDC_TOKEN",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolveOIDCToken(
				test.profileTokenFile,
				func(key string) string { return test.env[key] },
				func(path string) (string, error) {
					token, ok := test.fileTokens[path]
					if !ok {
						t.Fatalf("unexpected readTokenFile(%q)", path)
					}
					return token, nil
				},
			)
			if test.wantErrContain != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErrContain) {
					t.Errorf("resolveOIDCToken() error = %v, want containing %q", err, test.wantErrContain)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveOIDCToken() error = %v", err)
			}
			if got.token != test.wantToken || got.filePath != test.wantFilePath {
				t.Errorf("resolveOIDCToken() = %+v, want token=%q filePath=%q", got, test.wantToken, test.wantFilePath)
			}
		})
	}
}

func TestCheckOIDCTokenSource(t *testing.T) {
	t.Run("reports env token without exposing secret", func(t *testing.T) {
		got, err := CheckOIDCTokenSource("", func(key string) string {
			if key == "RADOSGW_OIDC_TOKEN" {
				return "secret-token-value"
			}
			return ""
		})
		if err != nil {
			t.Fatalf("CheckOIDCTokenSource() error = %v", err)
		}
		if got != "env:RADOSGW_OIDC_TOKEN" {
			t.Errorf("CheckOIDCTokenSource() = %q, want env:RADOSGW_OIDC_TOKEN", got)
		}
	})

	t.Run("reports readable token file path without exposing content", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "token")
		if err := os.WriteFile(path, []byte("secret-file-token\n"), 0o600); err != nil {
			t.Fatalf("write token file: %v", err)
		}
		got, err := CheckOIDCTokenSource(path, func(string) string { return "" })
		if err != nil {
			t.Fatalf("CheckOIDCTokenSource() error = %v", err)
		}
		if got != "file:"+path {
			t.Errorf("CheckOIDCTokenSource() = %q, want %q", got, "file:"+path)
		}
	})
}

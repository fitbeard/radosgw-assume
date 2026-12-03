package credentials

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const maxOIDCTokenFileSize = 64 << 10 // 64 KiB

type oidcTokenSource struct {
	token    string
	filePath string
}

// CheckOIDCTokenSource validates that a non-empty OIDC token source is available
// for token authentication without returning the secret token value.
// It returns a non-secret source description (either "RADOSGW_OIDC_TOKEN" or
// the resolved token file path).
func CheckOIDCTokenSource(profileTokenFile string, getenv func(string) string) (string, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	source, err := resolveOIDCToken(profileTokenFile, getenv, readOIDCTokenFile)
	if err != nil {
		return "", err
	}
	if source.filePath != "" {
		return "file:" + source.filePath, nil
	}
	return "env:RADOSGW_OIDC_TOKEN", nil
}

func resolveOIDCToken(profileTokenFile string, getenv func(string) string, readTokenFile func(string) (string, error)) (oidcTokenSource, error) {
	envToken := getenv("RADOSGW_OIDC_TOKEN")
	envTokenFile := getenv("RADOSGW_OIDC_TOKEN_FILE")

	if envToken != "" && envTokenFile != "" {
		return oidcTokenSource{}, fmt.Errorf("RADOSGW_OIDC_TOKEN and RADOSGW_OIDC_TOKEN_FILE cannot be used together")
	}
	if envToken != "" {
		return oidcTokenSource{token: envToken}, nil
	}

	tokenFile := envTokenFile
	if tokenFile == "" {
		tokenFile = profileTokenFile
	}
	if tokenFile != "" {
		if readTokenFile == nil {
			readTokenFile = readOIDCTokenFile
		}
		token, err := readTokenFile(tokenFile)
		if err != nil {
			return oidcTokenSource{}, err
		}
		return oidcTokenSource{token: token, filePath: tokenFile}, nil
	}

	return oidcTokenSource{}, fmt.Errorf("RADOSGW_OIDC_TOKEN or RADOSGW_OIDC_TOKEN_FILE (or profile radosgw_oidc_token_file / web_identity_token_file) is required for token auth type")
}

func readOIDCTokenFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("read OIDC token file %q: %w", path, err)
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, maxOIDCTokenFileSize+1))
	if err != nil {
		return "", fmt.Errorf("read OIDC token file %q: %w", path, err)
	}
	if len(data) > maxOIDCTokenFileSize {
		return "", fmt.Errorf("OIDC token file %q exceeds maximum size of %d bytes", path, maxOIDCTokenFileSize)
	}

	token := strings.TrimSpace(string(data))
	if token == "" {
		return "", fmt.Errorf("OIDC token file %q is empty", path)
	}
	return token, nil
}

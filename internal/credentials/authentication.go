package credentials

import (
	"context"
	"fmt"

	"github.com/fitbeard/radosgw-assume/internal/auth"
	"github.com/fitbeard/radosgw-assume/internal/config"
)

func authenticate(ctx context.Context, resolvedConfig *resolvedCredentialConfig, verboseMode bool, dependencies credentialDependencies) (string, error) {
	switch resolvedConfig.authType {
	case config.AuthTypeToken:
		tokenSource, err := resolveOIDCToken(resolvedConfig.tokenFile, dependencies.getenv, dependencies.readTokenFile)
		if err != nil {
			return "", err
		}
		if tokenSource.filePath != "" {
			verbosef(dependencies.stderr, verboseMode, "# Reading OIDC token from file: %s\n", tokenSource.filePath)
		} else {
			verbosef(dependencies.stderr, verboseMode, "# Using pre-existing OIDC token\n")
		}
		return tokenSource.token, nil
	case config.AuthTypeDevice:
		verbosef(dependencies.stderr, verboseMode, "# Starting device authentication flow\n")
		accessToken, err := dependencies.authenticateDevice(ctx, oidcOptions(resolvedConfig, verboseMode))
		if err != nil {
			return "", fmt.Errorf("device authentication failed: %w", err)
		}
		return accessToken, nil
	case config.AuthTypeBrowser:
		verbosef(dependencies.stderr, verboseMode, "# Starting browser authentication flow\n")
		accessToken, err := dependencies.authenticateBrowser(ctx, oidcOptions(resolvedConfig, verboseMode))
		if err != nil {
			return "", fmt.Errorf("browser authentication failed: %w", err)
		}
		return accessToken, nil
	default:
		return "", fmt.Errorf("unsupported auth type: %s (supported: device, browser, token)", resolvedConfig.authType)
	}
}

func oidcOptions(resolvedConfig *resolvedCredentialConfig, verboseMode bool) auth.OIDCOptions {
	return auth.OIDCOptions{
		ProviderURL:  resolvedConfig.sourceConfig.RadosGWOIDCProvider,
		ClientID:     resolvedConfig.sourceConfig.RadosGWOIDCClientID,
		Scope:        resolvedConfig.scope,
		PKCEMethod:   resolvedConfig.sourceConfig.RadosGWOIDCPKCEMethod,
		TokenType:    resolvedConfig.sourceConfig.RadosGWOIDCTokenType,
		SSLVerify:    resolvedConfig.sslVerify,
		CABundle:     resolvedConfig.caBundle,
		CallbackPort: resolvedConfig.callbackPort,
		AuthTimeout:  resolvedConfig.authTimeout,
		DeviceQR:     resolvedConfig.deviceQR,
		Verbose:      verboseMode,
	}
}

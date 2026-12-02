package credentials

import (
	"fmt"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/config"

	"gopkg.in/ini.v1"
)

type resolvedCredentialConfig struct {
	sourceConfig    *config.ProfileConfig
	roleARN         string
	roleSessionName string
	authType        config.AuthType
	tokenFile       string
	scope           string
	sslVerify       bool
	caBundle        string
	callbackPort    int
	authTimeout     time.Duration
	deviceQR        bool
}

func resolveCredentialConfig(profileName string, profileConfig *config.ProfileConfig, awsConfig *ini.File, verboseMode bool, dependencies credentialDependencies) (*resolvedCredentialConfig, error) {
	if profileConfig.RoleArn == "" {
		return nil, fmt.Errorf("profile '%s': missing required 'role_arn'. Specify the IAM role ARN to assume", profileName)
	}

	sourceConfig := profileConfig
	if profileConfig.SourceProfile != "" {
		var err error
		sourceConfig, err = dependencies.resolveSourceProfile(profileConfig, awsConfig, verboseMode)
		if err != nil {
			return nil, err
		}
		verbosef(dependencies.stderr, verboseMode, "# Role assumption: %s\n", profileConfig.RoleArn)
		verbosef(dependencies.stderr, verboseMode, "# Source profile: %s\n", profileConfig.SourceProfile)
	} else {
		verbosef(dependencies.stderr, verboseMode, "# Direct role assumption: %s\n", profileConfig.RoleArn)
	}
	normalizedSourceConfig, err := sourceConfig.Normalize()
	if err != nil {
		return nil, fmt.Errorf("profile '%s': %w", profileName, err)
	}
	sourceConfig = normalizedSourceConfig

	if sourceConfig.EndpointURL == "" {
		return nil, fmt.Errorf("profile '%s': missing required 'endpoint_url'. Add endpoint_url to your profile or its source profile", profileName)
	}

	authType := sourceConfig.RadosGWOIDCAuthType

	if authType != config.AuthTypeToken {
		sourceProfileName := profileName
		if profileConfig.SourceProfile != "" {
			sourceProfileName = profileConfig.SourceProfile
		}
		if sourceConfig.RadosGWOIDCProvider == "" {
			return nil, fmt.Errorf("profile '%s': missing required 'radosgw_oidc_provider' - specify your OIDC provider URL", sourceProfileName)
		}
		if sourceConfig.RadosGWOIDCClientID == "" {
			return nil, fmt.Errorf("profile '%s': missing required 'radosgw_oidc_client_id' - specify your OIDC client ID", sourceProfileName)
		}
	}

	roleSessionName := profileConfig.RoleSessionName
	if roleSessionName == "" {
		roleSessionName = sourceConfig.RoleSessionName
	}
	if roleSessionName != "" {
		if err := config.ValidateSessionName(roleSessionName); err != nil {
			return nil, fmt.Errorf("profile '%s': invalid role_session_name %q: %w", profileName, roleSessionName, err)
		}
	}

	callbackPort, err := config.ParseCallbackPort(sourceConfig.RadosGWOIDCCallbackPort)
	if err != nil {
		return nil, fmt.Errorf("profile '%s': %w", profileName, err)
	}
	authTimeout, err := config.ParseAuthTimeout(sourceConfig.RadosGWOIDCAuthTimeout)
	if err != nil {
		return nil, fmt.Errorf("profile '%s': %w", profileName, err)
	}

	return &resolvedCredentialConfig{
		sourceConfig:    sourceConfig,
		roleARN:         profileConfig.RoleArn,
		roleSessionName: roleSessionName,
		authType:        authType,
		tokenFile:       sourceConfig.EffectiveTokenFile(),
		scope:           sourceConfig.RadosGWOIDCScope,
		sslVerify:       sourceConfig.RadosGWSSLVerify.Enabled(),
		caBundle:        sourceConfig.CABundle,
		callbackPort:    callbackPort,
		authTimeout:     authTimeout,
		deviceQR:        sourceConfig.RadosGWOIDCDeviceQR.Enabled(),
	}, nil
}

const defaultSessionDuration = time.Hour

func resolveSessionDuration(requested time.Duration, effectiveConfig *config.ProfileConfig) (time.Duration, error) {
	if requested > 0 {
		return requested, nil
	}
	if effectiveConfig != nil {
		if configured := effectiveConfig.EffectiveSessionDuration(); configured != "" {
			parsed, err := config.ParseSessionDuration(configured)
			if err != nil {
				return 0, err
			}
			return parsed, nil
		}
	}
	return defaultSessionDuration, nil
}

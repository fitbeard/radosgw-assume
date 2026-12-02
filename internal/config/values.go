package config

import (
	"fmt"
	"strings"
)

const (
	// DefaultOIDCScope is used when an authentication profile omits its scope.
	DefaultOIDCScope = "openid"
)

// AuthType identifies an OIDC authentication flow.
type AuthType string

const (
	// AuthTypeDevice uses the OIDC device authorization flow.
	AuthTypeDevice AuthType = "device"
	// AuthTypeBrowser uses the browser authorization-code flow.
	AuthTypeBrowser AuthType = "browser"
	// AuthTypeToken uses an existing token from the environment or a token file.
	AuthTypeToken AuthType = "token"
)

// Validate reports whether the authentication type is empty or supported.
// Empty values are valid because defaults are applied after profile inheritance.
func (authType AuthType) Validate() error {
	switch authType {
	case "", AuthTypeDevice, AuthTypeBrowser, AuthTypeToken:
		return nil
	default:
		return fmt.Errorf(
			"invalid radosgw_oidc_auth_type %q (supported: %s, %s, %s)",
			authType,
			AuthTypeDevice,
			AuthTypeBrowser,
			AuthTypeToken,
		)
	}
}

// PKCEMethod identifies the proof-key transformation used by an OIDC flow.
type PKCEMethod string

const (
	// PKCEMethodS256 uses the base64url-encoded SHA-256 verifier digest.
	PKCEMethodS256 PKCEMethod = "S256"
	// PKCEMethodPlain sends the verifier as the challenge.
	PKCEMethodPlain PKCEMethod = "plain"
)

// Validate reports whether the PKCE method is empty or supported.
// Empty values are valid because defaults are applied after profile inheritance.
func (method PKCEMethod) Validate() error {
	switch method {
	case "", PKCEMethodS256, PKCEMethodPlain:
		return nil
	default:
		return fmt.Errorf(
			"invalid radosgw_oidc_pkce_method %q (supported: %s, %s)",
			method,
			PKCEMethodS256,
			PKCEMethodPlain,
		)
	}
}

// SSLVerification stores the AWS configuration representation of TLS
// certificate verification behavior.
type SSLVerification string

const (
	// SSLVerificationTrue enables TLS certificate verification.
	SSLVerificationTrue SSLVerification = "true"
	// SSLVerificationFalse disables TLS certificate verification.
	SSLVerificationFalse SSLVerification = "false"
	// SSLVerificationOne is the numeric alias for enabled verification.
	SSLVerificationOne SSLVerification = "1"
	// SSLVerificationZero is the numeric alias for disabled verification.
	SSLVerificationZero SSLVerification = "0"
)

// Enabled reports whether TLS certificate verification should be enabled.
func (verification SSLVerification) Enabled() bool {
	return verification != SSLVerificationFalse && verification != SSLVerificationZero
}

// Validate reports whether the TLS certificate verification value is empty or
// one of the documented boolean representations.
func (verification SSLVerification) Validate() error {
	switch verification {
	case "", SSLVerificationTrue, SSLVerificationFalse, SSLVerificationOne, SSLVerificationZero:
		return nil
	default:
		return fmt.Errorf(
			"invalid radosgw_ssl_verify %q (supported: %s, %s, %s, %s)",
			verification,
			SSLVerificationTrue,
			SSLVerificationFalse,
			SSLVerificationOne,
			SSLVerificationZero,
		)
	}
}

// ValidateSessionName validates that a role session name contains only
// alphanumeric characters and dashes, and does not start or end with a dash.
func ValidateSessionName(name string) error {
	if name == "" {
		return fmt.Errorf("session name cannot be empty")
	}
	if strings.HasPrefix(name, "-") {
		return fmt.Errorf("session name cannot start with a dash")
	}
	if strings.HasSuffix(name, "-") {
		return fmt.Errorf("session name cannot end with a dash")
	}
	for index := 0; index < len(name); index++ {
		character := name[index]
		if character == '-' || character >= 'a' && character <= 'z' ||
			character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' {
			continue
		}
		return fmt.Errorf("session name can only contain alphanumeric characters (a-z, A-Z, 0-9) and dashes (-)")
	}
	return nil
}

// EffectiveTokenFile returns the configured token file path, preferring
// radosgw_oidc_token_file and falling back to web_identity_token_file.
func (profileConfig *ProfileConfig) EffectiveTokenFile() string {
	if profileConfig == nil {
		return ""
	}
	if profileConfig.RadosGWOIDCTokenFile != "" {
		return profileConfig.RadosGWOIDCTokenFile
	}
	return profileConfig.WebIdentityTokenFile
}

// ValidateValues validates values that may be specified on either a complete
// profile or a partial profile participating in source_profile inheritance.
func (profileConfig *ProfileConfig) ValidateValues() error {
	if profileConfig == nil {
		return fmt.Errorf("profile configuration is missing")
	}
	if err := profileConfig.RadosGWOIDCAuthType.Validate(); err != nil {
		return err
	}
	if err := profileConfig.RadosGWOIDCPKCEMethod.Validate(); err != nil {
		return err
	}
	if err := profileConfig.RadosGWSSLVerify.Validate(); err != nil {
		return err
	}
	if profileConfig.RadosGWOIDCTokenFile != "" &&
		profileConfig.WebIdentityTokenFile != "" &&
		profileConfig.RadosGWOIDCTokenFile != profileConfig.WebIdentityTokenFile {
		return fmt.Errorf("cannot set both radosgw_oidc_token_file and web_identity_token_file to different paths")
	}
	if profileConfig.RoleSessionName != "" {
		if err := ValidateSessionName(profileConfig.RoleSessionName); err != nil {
			return fmt.Errorf("invalid role_session_name %q: %w", profileConfig.RoleSessionName, err)
		}
	}
	return nil
}

// Normalize returns a validated copy with defaults applied. Call it only after
// source_profile inheritance has been resolved so inherited values are retained.
func (profileConfig *ProfileConfig) Normalize() (*ProfileConfig, error) {
	if err := profileConfig.ValidateValues(); err != nil {
		return nil, err
	}

	normalized := *profileConfig
	if normalized.RadosGWOIDCAuthType == "" {
		normalized.RadosGWOIDCAuthType = AuthTypeDevice
	}
	if normalized.RadosGWOIDCAuthType != AuthTypeToken {
		if normalized.RadosGWOIDCScope == "" {
			normalized.RadosGWOIDCScope = DefaultOIDCScope
		}
		if normalized.RadosGWOIDCPKCEMethod == "" {
			normalized.RadosGWOIDCPKCEMethod = PKCEMethodS256
		}
	}
	if normalized.RadosGWSSLVerify == "" {
		normalized.RadosGWSSLVerify = SSLVerificationTrue
	}
	return &normalized, nil
}

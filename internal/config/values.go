package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/fitbeard/radosgw-assume/pkg/duration"
)

const (
	// DefaultOIDCScope is used when an authentication profile omits its scope.
	DefaultOIDCScope = "openid"
	// MinAuthTimeout is the shortest allowed browser authentication wait timeout.
	MinAuthTimeout = time.Second
	// MaxAuthTimeout is the longest allowed browser authentication wait timeout.
	MaxAuthTimeout = 15 * time.Minute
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

// TokenType identifies which token from an OIDC token response is exchanged
// with RadosGW STS.
type TokenType string

const (
	// TokenTypeAccess uses the OAuth 2.0 access_token (default).
	TokenTypeAccess TokenType = "access_token"
	// TokenTypeID uses the OpenID Connect id_token.
	TokenTypeID TokenType = "id_token"
)

// Validate reports whether the token type is empty or supported.
// Empty values are valid because defaults are applied after profile inheritance.
func (tokenType TokenType) Validate() error {
	switch tokenType {
	case "", TokenTypeAccess, TokenTypeID:
		return nil
	default:
		return fmt.Errorf(
			"invalid radosgw_oidc_token_type %q (supported: %s, %s)",
			tokenType,
			TokenTypeAccess,
			TokenTypeID,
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

// DeviceQR stores whether device authentication prints an opt-in QR code.
type DeviceQR string

const (
	// DeviceQRTrue enables QR code display during device authentication.
	DeviceQRTrue DeviceQR = "true"
	// DeviceQRFalse disables QR code display during device authentication.
	DeviceQRFalse DeviceQR = "false"
	// DeviceQROne is the numeric alias for enabled QR code display.
	DeviceQROne DeviceQR = "1"
	// DeviceQRZero is the numeric alias for disabled QR code display.
	DeviceQRZero DeviceQR = "0"
)

// Enabled reports whether device flow QR code display is explicitly enabled.
// Unset values default to false so clickable URLs remain the default UX.
func (qr DeviceQR) Enabled() bool {
	return qr == DeviceQRTrue || qr == DeviceQROne
}

// Validate reports whether the device QR setting is empty or one of the
// documented boolean representations.
func (qr DeviceQR) Validate() error {
	switch qr {
	case "", DeviceQRTrue, DeviceQRFalse, DeviceQROne, DeviceQRZero:
		return nil
	default:
		return fmt.Errorf(
			"invalid radosgw_oidc_device_qr %q (supported: %s, %s, %s, %s)",
			qr,
			DeviceQRTrue,
			DeviceQRFalse,
			DeviceQROne,
			DeviceQRZero,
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

// ParseCallbackPort parses radosgw_oidc_callback_port.
// Empty returns (0, nil) to indicate default port fallback behavior (8080 -> 18088).
// "1"-"65535" returns (port, nil) to request a specific port.
func ParseCallbackPort(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	if strings.HasPrefix(value, "+") {
		return 0, fmt.Errorf("invalid radosgw_oidc_callback_port %q (must be between 1 and 65535)", value)
	}
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("invalid radosgw_oidc_callback_port %q (must be between 1 and 65535)", value)
	}
	return port, nil
}

// ParseAuthTimeout parses radosgw_oidc_auth_timeout.
// Empty returns (0, nil) to indicate the default authentication timeout.
// Accepts Go duration strings (e.g. "60s", "2m") or integer seconds (e.g. "120").
func ParseAuthTimeout(value string) (time.Duration, error) {
	if value == "" {
		return 0, nil
	}
	parsed, err := duration.Parse(value)
	if err != nil {
		return 0, fmt.Errorf("invalid radosgw_oidc_auth_timeout %q (use a duration like '60s', '2m', or seconds like '120')", value)
	}
	if parsed < MinAuthTimeout || parsed > MaxAuthTimeout {
		return 0, fmt.Errorf("invalid radosgw_oidc_auth_timeout %q (must be between %s and %s)", value, MinAuthTimeout, MaxAuthTimeout)
	}
	return parsed, nil
}

// ParseSessionDuration parses duration_seconds / radosgw_session_duration.
// Empty returns (0, nil) to indicate the default session duration (1h).
// Accepts Go duration strings (e.g. "2h", "30m") or integer seconds (e.g. "7200"),
// validated to the STS limits (15m-12h).
func ParseSessionDuration(value string) (time.Duration, error) {
	if value == "" {
		return 0, nil
	}
	parsed, err := duration.Parse(value)
	if err != nil {
		return 0, fmt.Errorf("invalid session duration %q: %w", value, err)
	}
	if err := duration.Validate(parsed); err != nil {
		return 0, fmt.Errorf("invalid session duration %q: %w", value, err)
	}
	return parsed, nil
}

// EffectiveSessionDuration returns the configured session duration string,
// preferring radosgw_session_duration and falling back to duration_seconds.
func (profileConfig *ProfileConfig) EffectiveSessionDuration() string {
	if profileConfig == nil {
		return ""
	}
	if profileConfig.RadosGWSessionDuration != "" {
		return profileConfig.RadosGWSessionDuration
	}
	return profileConfig.DurationSeconds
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
	if err := profileConfig.RadosGWOIDCTokenType.Validate(); err != nil {
		return err
	}
	if err := profileConfig.RadosGWOIDCPKCEMethod.Validate(); err != nil {
		return err
	}
	if err := profileConfig.RadosGWSSLVerify.Validate(); err != nil {
		return err
	}
	if err := profileConfig.RadosGWOIDCDeviceQR.Validate(); err != nil {
		return err
	}
	if _, err := ParseCallbackPort(profileConfig.RadosGWOIDCCallbackPort); err != nil {
		return err
	}
	if _, err := ParseAuthTimeout(profileConfig.RadosGWOIDCAuthTimeout); err != nil {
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
	var parsedAWSDuration time.Duration
	if profileConfig.DurationSeconds != "" {
		var err error
		parsedAWSDuration, err = ParseSessionDuration(profileConfig.DurationSeconds)
		if err != nil {
			return fmt.Errorf("duration_seconds: %w", err)
		}
	}
	var parsedRadosGWDuration time.Duration
	if profileConfig.RadosGWSessionDuration != "" {
		var err error
		parsedRadosGWDuration, err = ParseSessionDuration(profileConfig.RadosGWSessionDuration)
		if err != nil {
			return fmt.Errorf("radosgw_session_duration: %w", err)
		}
	}
	if parsedAWSDuration > 0 && parsedRadosGWDuration > 0 && parsedAWSDuration != parsedRadosGWDuration {
		return fmt.Errorf("cannot set both duration_seconds and radosgw_session_duration to different values")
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
		if normalized.RadosGWOIDCTokenType == "" {
			normalized.RadosGWOIDCTokenType = TokenTypeAccess
		}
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

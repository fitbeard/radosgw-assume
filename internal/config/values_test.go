package config

import (
	"strings"
	"testing"
	"time"

	"gopkg.in/ini.v1"
)

func TestAuthTypeValidate(t *testing.T) {
	for _, test := range []struct {
		name     string
		authType AuthType
		wantErr  bool
	}{
		{name: "unset"},
		{name: "device", authType: AuthTypeDevice},
		{name: "browser", authType: AuthTypeBrowser},
		{name: "token", authType: AuthTypeToken},
		{name: "unsupported", authType: "password", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := test.authType.Validate()
			if (err != nil) != test.wantErr {
				t.Errorf("AuthType(%q).Validate() error = %v, wantErr %v", test.authType, err, test.wantErr)
			}
		})
	}
}

func TestPKCEMethodValidate(t *testing.T) {
	for _, test := range []struct {
		name    string
		method  PKCEMethod
		wantErr bool
	}{
		{name: "unset"},
		{name: "S256", method: PKCEMethodS256},
		{name: "plain", method: PKCEMethodPlain},
		{name: "case sensitive", method: "s256", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := test.method.Validate()
			if (err != nil) != test.wantErr {
				t.Errorf("PKCEMethod(%q).Validate() error = %v, wantErr %v", test.method, err, test.wantErr)
			}
		})
	}
}

func TestSSLVerificationEnabled(t *testing.T) {
	tests := []struct {
		name         string
		verification SSLVerification
		want         bool
	}{
		{name: "unset", want: true},
		{name: "true", verification: "true", want: true},
		{name: "one", verification: "1", want: true},
		{name: "false", verification: "false", want: false},
		{name: "zero", verification: "0", want: false},
		{name: "case sensitive", verification: "FALSE", want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.verification.Enabled(); got != test.want {
				t.Errorf("SSLVerification(%q).Enabled() = %v, want %v", test.verification, got, test.want)
			}
		})
	}
}

func TestSSLVerificationValidate(t *testing.T) {
	for _, test := range []struct {
		name         string
		verification SSLVerification
		wantErr      bool
	}{
		{name: "unset"},
		{name: "true", verification: SSLVerificationTrue},
		{name: "false", verification: SSLVerificationFalse},
		{name: "one", verification: SSLVerificationOne},
		{name: "zero", verification: SSLVerificationZero},
		{name: "case sensitive", verification: "FALSE", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := test.verification.Validate()
			if (err != nil) != test.wantErr {
				t.Errorf("SSLVerification(%q).Validate() error = %v, wantErr %v", test.verification, err, test.wantErr)
			}
		})
	}
}

func TestProfileConfigNormalize(t *testing.T) {
	original := &ProfileConfig{EndpointURL: "https://storage.example.com"}
	normalized, err := original.Normalize()
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}
	if normalized == original {
		t.Fatal("Normalize() returned the original profile pointer")
	}
	if original.RadosGWOIDCAuthType != "" || original.RadosGWOIDCScope != "" ||
		original.RadosGWOIDCPKCEMethod != "" || original.RadosGWSSLVerify != "" {
		t.Fatalf("Normalize() mutated original profile: %#v", original)
	}
	if normalized.RadosGWOIDCAuthType != AuthTypeDevice {
		t.Errorf("auth type = %q, want %q", normalized.RadosGWOIDCAuthType, AuthTypeDevice)
	}
	if normalized.RadosGWOIDCTokenType != TokenTypeAccess {
		t.Errorf("token type = %q, want %q", normalized.RadosGWOIDCTokenType, TokenTypeAccess)
	}
	if normalized.RadosGWOIDCScope != DefaultOIDCScope {
		t.Errorf("scope = %q, want %q", normalized.RadosGWOIDCScope, DefaultOIDCScope)
	}
	if normalized.RadosGWOIDCPKCEMethod != PKCEMethodS256 {
		t.Errorf("PKCE method = %q, want %q", normalized.RadosGWOIDCPKCEMethod, PKCEMethodS256)
	}
	if normalized.RadosGWSSLVerify != SSLVerificationTrue {
		t.Errorf("SSL verification = %q, want %q", normalized.RadosGWSSLVerify, SSLVerificationTrue)
	}
}

func TestProfileConfigNormalizeTokenDefaults(t *testing.T) {
	normalized, err := (&ProfileConfig{RadosGWOIDCAuthType: AuthTypeToken}).Normalize()
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}
	if normalized.RadosGWOIDCScope != "" || normalized.RadosGWOIDCPKCEMethod != "" || normalized.RadosGWOIDCTokenType != "" {
		t.Errorf("token defaults include unused OIDC values: %#v", normalized)
	}
	if normalized.RadosGWSSLVerify != SSLVerificationTrue {
		t.Errorf("SSL verification = %q, want %q", normalized.RadosGWSSLVerify, SSLVerificationTrue)
	}
}

func TestProfileConfigNormalizeErrors(t *testing.T) {
	for _, test := range []struct {
		name        string
		profile     *ProfileConfig
		wantContain string
	}{
		{name: "missing profile", wantContain: "profile configuration is missing"},
		{name: "auth type", profile: &ProfileConfig{RadosGWOIDCAuthType: "password"}, wantContain: "radosgw_oidc_auth_type"},
		{name: "token type", profile: &ProfileConfig{RadosGWOIDCTokenType: "refresh_token"}, wantContain: "radosgw_oidc_token_type"},
		{name: "PKCE method", profile: &ProfileConfig{RadosGWOIDCPKCEMethod: "s256"}, wantContain: "radosgw_oidc_pkce_method"},
		{name: "SSL verification", profile: &ProfileConfig{RadosGWSSLVerify: "yes"}, wantContain: "radosgw_ssl_verify"},
		{name: "role session name", profile: &ProfileConfig{RoleSessionName: "bad_session"}, wantContain: "role_session_name"},
		{
			name: "conflicting token files",
			profile: &ProfileConfig{
				RadosGWOIDCTokenFile: "/var/run/token-a",
				WebIdentityTokenFile: "/var/run/token-b",
			},
			wantContain: "cannot set both radosgw_oidc_token_file and web_identity_token_file",
		},
		{
			name:        "invalid callback port",
			profile:     &ProfileConfig{RadosGWOIDCCallbackPort: "70000"},
			wantContain: "radosgw_oidc_callback_port",
		},
		{
			name:        "invalid auth timeout",
			profile:     &ProfileConfig{RadosGWOIDCAuthTimeout: "0s"},
			wantContain: "radosgw_oidc_auth_timeout",
		},
		{
			name:        "invalid device QR",
			profile:     &ProfileConfig{RadosGWOIDCDeviceQR: "yes"},
			wantContain: "radosgw_oidc_device_qr",
		},
		{
			name:        "invalid duration_seconds",
			profile:     &ProfileConfig{DurationSeconds: "600"},
			wantContain: "duration_seconds",
		},
		{
			name:        "invalid radosgw_session_duration",
			profile:     &ProfileConfig{RadosGWSessionDuration: "13h"},
			wantContain: "radosgw_session_duration",
		},
		{
			name: "conflicting session durations",
			profile: &ProfileConfig{
				DurationSeconds:        "7200",
				RadosGWSessionDuration: "1h",
			},
			wantContain: "cannot set both duration_seconds and radosgw_session_duration",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := test.profile.Normalize()
			if err == nil || !strings.Contains(err.Error(), test.wantContain) {
				t.Errorf("Normalize() error = %v, want containing %q", err, test.wantContain)
			}
			if result != nil {
				t.Errorf("Normalize() = %#v, want nil", result)
			}
		})
	}
}

func TestTypedProfileValuesLoadFromINI(t *testing.T) {
	awsConfig, err := ini.Load([]byte(`[profile typed]
endpoint_url = https://storage.example.com
radosgw_oidc_provider = https://oidc.example.com
radosgw_oidc_client_id = test-client
radosgw_oidc_auth_type = browser
radosgw_oidc_pkce_method = plain
radosgw_ssl_verify = false
role_arn = arn:aws:iam::123456789012:role/TestRole
`))
	if err != nil {
		t.Fatalf("ini.Load() error = %v", err)
	}

	profile, err := GetProfileConfig("typed", awsConfig)
	if err != nil {
		t.Fatalf("GetProfileConfig() error = %v", err)
	}
	if profile.RadosGWOIDCAuthType != AuthTypeBrowser {
		t.Errorf("auth type = %q, want %q", profile.RadosGWOIDCAuthType, AuthTypeBrowser)
	}
	if profile.RadosGWOIDCPKCEMethod != PKCEMethodPlain {
		t.Errorf("PKCE method = %q, want %q", profile.RadosGWOIDCPKCEMethod, PKCEMethodPlain)
	}
	if profile.RadosGWSSLVerify != SSLVerification("false") {
		t.Errorf("SSL verification = %q, want false", profile.RadosGWSSLVerify)
	}
}

func TestProfileConfigTokenFileAliases(t *testing.T) {
	if got := (*ProfileConfig)(nil).EffectiveTokenFile(); got != "" {
		t.Errorf("nil.EffectiveTokenFile() = %q, want empty", got)
	}

	for _, test := range []struct {
		name    string
		iniText string
		want    string
	}{
		{
			name: "radosgw_oidc_token_file",
			iniText: `[profile token]
endpoint_url = https://storage.example.com
radosgw_oidc_auth_type = token
radosgw_oidc_token_file = /var/run/secrets/radosgw/token
role_arn = arn:aws:iam::123456789012:role/TestRole
`,
			want: "/var/run/secrets/radosgw/token",
		},
		{
			name: "web_identity_token_file",
			iniText: `[profile token]
endpoint_url = https://storage.example.com
radosgw_oidc_auth_type = token
web_identity_token_file = /var/run/secrets/kubernetes.io/serviceaccount/token
role_arn = arn:aws:iam::123456789012:role/TestRole
`,
			want: "/var/run/secrets/kubernetes.io/serviceaccount/token",
		},
		{
			name: "identical aliases allowed",
			iniText: `[profile token]
endpoint_url = https://storage.example.com
radosgw_oidc_auth_type = token
radosgw_oidc_token_file = /var/run/secrets/token
web_identity_token_file = /var/run/secrets/token
role_arn = arn:aws:iam::123456789012:role/TestRole
`,
			want: "/var/run/secrets/token",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			awsConfig, err := ini.Load([]byte(test.iniText))
			if err != nil {
				t.Fatalf("ini.Load() error = %v", err)
			}
			profile, err := GetProfileConfig("token", awsConfig)
			if err != nil {
				t.Fatalf("GetProfileConfig() error = %v", err)
			}
			if got := profile.EffectiveTokenFile(); got != test.want {
				t.Errorf("EffectiveTokenFile() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestParseCallbackPort(t *testing.T) {
	tests := []struct {
		value   string
		want    int
		wantErr bool
	}{
		{value: "", want: 0},
		{value: "8080", want: 8080},
		{value: "65535", want: 65535},
		{value: "0", wantErr: true},
		{value: "-1", wantErr: true},
		{value: "65536", wantErr: true},
		{value: "+8080", wantErr: true},
		{value: "abc", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			port, err := ParseCallbackPort(test.value)
			if (err != nil) != test.wantErr {
				t.Fatalf("ParseCallbackPort(%q) error = %v, wantErr %v", test.value, err, test.wantErr)
			}
			if port != test.want {
				t.Errorf("ParseCallbackPort(%q) = %d, want %d", test.value, port, test.want)
			}
		})
	}
}

func TestParseAuthTimeout(t *testing.T) {
	tests := []struct {
		value   string
		want    time.Duration
		wantErr bool
	}{
		{value: "", want: 0},
		{value: "1s", want: time.Second},
		{value: "120", want: 2 * time.Minute},
		{value: "2m30s", want: 2*time.Minute + 30*time.Second},
		{value: "15m", want: 15 * time.Minute},
		{value: "0", wantErr: true},
		{value: "500ms", wantErr: true},
		{value: "-5s", wantErr: true},
		{value: "16m", wantErr: true},
		{value: "forever", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			got, err := ParseAuthTimeout(test.value)
			if (err != nil) != test.wantErr {
				t.Fatalf("ParseAuthTimeout(%q) error = %v, wantErr %v", test.value, err, test.wantErr)
			}
			if got != test.want {
				t.Errorf("ParseAuthTimeout(%q) = %v, want %v", test.value, got, test.want)
			}
		})
	}
}

func TestDeviceQREnabledAndValidate(t *testing.T) {
	tests := []struct {
		name        string
		value       DeviceQR
		wantEnabled bool
		wantErr     bool
	}{
		{name: "unset defaults false", value: "", wantEnabled: false},
		{name: "true", value: DeviceQRTrue, wantEnabled: true},
		{name: "one", value: DeviceQROne, wantEnabled: true},
		{name: "false", value: DeviceQRFalse, wantEnabled: false},
		{name: "zero", value: DeviceQRZero, wantEnabled: false},
		{name: "invalid", value: "TRUE", wantEnabled: false, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.value.Enabled(); got != test.wantEnabled {
				t.Errorf("DeviceQR(%q).Enabled() = %v, want %v", test.value, got, test.wantEnabled)
			}
			err := test.value.Validate()
			if (err != nil) != test.wantErr {
				t.Errorf("DeviceQR(%q).Validate() error = %v, wantErr %v", test.value, err, test.wantErr)
			}
		})
	}
}

func TestTokenTypeValidate(t *testing.T) {
	for _, test := range []struct {
		name      string
		tokenType TokenType
		wantErr   bool
	}{
		{name: "unset"},
		{name: "access_token", tokenType: TokenTypeAccess},
		{name: "id_token", tokenType: TokenTypeID},
		{name: "unsupported", tokenType: "refresh_token", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := test.tokenType.Validate()
			if (err != nil) != test.wantErr {
				t.Errorf("TokenType(%q).Validate() error = %v, wantErr %v", test.tokenType, err, test.wantErr)
			}
		})
	}
}

func TestParseSessionDuration(t *testing.T) {
	tests := []struct {
		value   string
		want    time.Duration
		wantErr bool
	}{
		{value: "", want: 0},
		{value: "900", want: 15 * time.Minute},
		{value: "7200", want: 2 * time.Hour},
		{value: "2h", want: 2 * time.Hour},
		{value: "12h", want: 12 * time.Hour},
		{value: "0", wantErr: true},
		{value: "14m", wantErr: true},
		{value: "13h", wantErr: true},
		{value: "tomorrow", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			got, err := ParseSessionDuration(test.value)
			if (err != nil) != test.wantErr {
				t.Fatalf("ParseSessionDuration(%q) error = %v, wantErr %v", test.value, err, test.wantErr)
			}
			if got != test.want {
				t.Errorf("ParseSessionDuration(%q) = %v, want %v", test.value, got, test.want)
			}
		})
	}
}

func TestProfileConfigSessionDurationAliases(t *testing.T) {
	if got := (*ProfileConfig)(nil).EffectiveSessionDuration(); got != "" {
		t.Errorf("nil.EffectiveSessionDuration() = %q, want empty", got)
	}

	for _, test := range []struct {
		name    string
		iniText string
		want    time.Duration
	}{
		{
			name: "duration_seconds",
			iniText: `[profile dur]
endpoint_url = https://storage.example.com
duration_seconds = 7200
role_arn = arn:aws:iam::123456789012:role/TestRole
`,
			want: 2 * time.Hour,
		},
		{
			name: "radosgw_session_duration",
			iniText: `[profile dur]
endpoint_url = https://storage.example.com
radosgw_session_duration = 4h
role_arn = arn:aws:iam::123456789012:role/TestRole
`,
			want: 4 * time.Hour,
		},
		{
			name: "equivalent aliases allowed",
			iniText: `[profile dur]
endpoint_url = https://storage.example.com
duration_seconds = 7200
radosgw_session_duration = 2h
role_arn = arn:aws:iam::123456789012:role/TestRole
`,
			want: 2 * time.Hour,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			awsConfig, err := ini.Load([]byte(test.iniText))
			if err != nil {
				t.Fatalf("ini.Load() error = %v", err)
			}
			profile, err := GetProfileConfig("dur", awsConfig)
			if err != nil {
				t.Fatalf("GetProfileConfig() error = %v", err)
			}
			got, err := ParseSessionDuration(profile.EffectiveSessionDuration())
			if err != nil {
				t.Fatalf("ParseSessionDuration() error = %v", err)
			}
			if got != test.want {
				t.Errorf("duration = %v, want %v", got, test.want)
			}
		})
	}
}

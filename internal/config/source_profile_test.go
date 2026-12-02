package config

import (
	"bytes"
	"strings"
	"testing"

	"gopkg.in/ini.v1"
)

func TestResolveSourceProfile(t *testing.T) {
	configContent := `[profile base-profile]
endpoint_url = https://base.example.com
radosgw_oidc_provider = https://base-oidc.example.com
radosgw_oidc_client_id = base-client
radosgw_oidc_scope = openid
radosgw_oidc_pkce_method = S256

[profile derived-profile]
source_profile = base-profile
role_arn = arn:aws:iam::123456789012:role/DerivedRole
radosgw_oidc_scope = openid custom
radosgw_oidc_pkce_method = plain
`

	config, err := ini.Load([]byte(configContent))
	if err != nil {
		t.Fatal(err)
	}

	derivedConfig, err := GetProfileConfig("derived-profile", config)
	if err != nil {
		t.Fatal(err)
	}

	resolvedConfig, err := ResolveSourceProfile(derivedConfig, config, false)
	if err != nil {
		t.Fatal(err)
	}

	if resolvedConfig.EndpointURL != "https://base.example.com" {
		t.Errorf("ResolveSourceProfile() endpoint = %v, want %v", resolvedConfig.EndpointURL, "https://base.example.com")
	}
	if resolvedConfig.RoleArn != "arn:aws:iam::123456789012:role/DerivedRole" {
		t.Errorf("ResolveSourceProfile() role_arn = %v, want %v", resolvedConfig.RoleArn, "arn:aws:iam::123456789012:role/DerivedRole")
	}
	if resolvedConfig.RadosGWOIDCProvider != "https://base-oidc.example.com" {
		t.Errorf("ResolveSourceProfile() oidc_provider = %v, want %v", resolvedConfig.RadosGWOIDCProvider, "https://base-oidc.example.com")
	}
	if resolvedConfig.RadosGWOIDCScope != "openid custom" {
		t.Errorf("ResolveSourceProfile() oidc_scope = %v, want %v", resolvedConfig.RadosGWOIDCScope, "openid custom")
	}
	if resolvedConfig.RadosGWOIDCPKCEMethod != "plain" {
		t.Errorf("ResolveSourceProfile() oidc_pkce_method = %v, want plain", resolvedConfig.RadosGWOIDCPKCEMethod)
	}
}

func TestResolveNestedSourceProfiles(t *testing.T) {
	configContent := `[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_provider = https://base-oidc.example.com
radosgw_oidc_client_id = base-client
radosgw_oidc_auth_type = device
radosgw_oidc_scope = openid
radosgw_oidc_pkce_method = S256
radosgw_ssl_verify = true
ca_bundle = /etc/ssl/base-ca.pem
role_session_name = base-session

[profile shared]
source_profile = base
radosgw_oidc_client_id = shared-client
radosgw_oidc_scope = openid groups
radosgw_ssl_verify = false

[profile leaf]
source_profile = shared
role_arn = arn:aws:iam::123456789012:role/LeafRole
radosgw_oidc_auth_type = browser
radosgw_oidc_pkce_method = plain
role_session_name = leaf-session
`

	awsConfig, err := ini.Load([]byte(configContent))
	if err != nil {
		t.Fatalf("ini.Load() error = %v", err)
	}
	leafConfig, err := GetProfileConfig("leaf", awsConfig)
	if err != nil {
		t.Fatalf("GetProfileConfig() error = %v", err)
	}

	resolvedConfig, err := ResolveSourceProfile(leafConfig, awsConfig, false)
	if err != nil {
		t.Fatalf("ResolveSourceProfile() error = %v", err)
	}

	want := &ProfileConfig{
		EndpointURL:           "https://base.example.com",
		RadosGWOIDCProvider:   "https://base-oidc.example.com",
		RadosGWOIDCClientID:   "shared-client",
		RadosGWOIDCAuthType:   "browser",
		RadosGWOIDCScope:      "openid groups",
		RadosGWOIDCPKCEMethod: "plain",
		RadosGWSSLVerify:      "false",
		CABundle:              "/etc/ssl/base-ca.pem",
		RoleArn:               "arn:aws:iam::123456789012:role/LeafRole",
		RoleSessionName:       "leaf-session",
	}
	if *resolvedConfig != *want {
		t.Errorf("ResolveSourceProfile() = %#v, want %#v", resolvedConfig, want)
	}
}

func TestResolveSourceProfileErrors(t *testing.T) {
	tests := []struct {
		name        string
		config      string
		profileName string
		wantContain string
	}{
		{
			name: "self reference",
			config: `[profile self]
source_profile = self
role_arn = arn:aws:iam::123456789012:role/Self
`,
			profileName: "self",
			wantContain: "self -> self",
		},
		{
			name: "indirect cycle",
			config: `[profile cycle-a]
source_profile = cycle-b
role_arn = arn:aws:iam::123456789012:role/CycleA

[profile cycle-b]
source_profile = cycle-c

[profile cycle-c]
source_profile = cycle-a
`,
			profileName: "cycle-a",
			wantContain: "cycle-b -> cycle-c -> cycle-a -> cycle-b",
		},
		{
			name: "missing nested source",
			config: `[profile leaf]
source_profile = shared
role_arn = arn:aws:iam::123456789012:role/Leaf

[profile shared]
source_profile = missing
`,
			profileName: "leaf",
			wantContain: "shared -> missing",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			awsConfig, err := ini.Load([]byte(test.config))
			if err != nil {
				t.Fatalf("ini.Load() error = %v", err)
			}
			profileConfig, err := GetProfileConfig(test.profileName, awsConfig)
			if err != nil {
				t.Fatalf("GetProfileConfig() error = %v", err)
			}

			result, err := ResolveSourceProfile(profileConfig, awsConfig, false)
			if err == nil {
				t.Fatal("ResolveSourceProfile() expected an error")
			}
			if result != nil {
				t.Errorf("ResolveSourceProfile() = %#v, want nil", result)
			}
			if !strings.Contains(err.Error(), test.wantContain) {
				t.Errorf("ResolveSourceProfile() error = %v, want to contain %q", err, test.wantContain)
			}
		})
	}
}

func TestResolveSourceProfileRejectsInvalidInheritedValue(t *testing.T) {
	for _, test := range []struct {
		name        string
		setting     string
		wantContain string
	}{
		{name: "PKCE method", setting: "radosgw_oidc_pkce_method = s256", wantContain: "radosgw_oidc_pkce_method"},
		{name: "role session name", setting: "role_session_name = bad_session", wantContain: "role_session_name"},
	} {
		t.Run(test.name, func(t *testing.T) {
			awsConfig, err := ini.Load([]byte(`[profile source]
endpoint_url = https://storage.example.com
radosgw_oidc_provider = https://oidc.example.com
radosgw_oidc_client_id = test-client
` + test.setting + `

[profile target]
source_profile = source
role_arn = arn:aws:iam::123456789012:role/TestRole
`))
			if err != nil {
				t.Fatalf("ini.Load() error = %v", err)
			}
			target, err := GetProfileConfig("target", awsConfig)
			if err != nil {
				t.Fatalf("GetProfileConfig() error = %v", err)
			}

			resolved, err := ResolveSourceProfile(target, awsConfig, false)
			if err == nil || !strings.Contains(err.Error(), "profile 'source'") || !strings.Contains(err.Error(), test.wantContain) {
				t.Errorf("ResolveSourceProfile() error = %v, want source-specific %s error", err, test.wantContain)
			}
			if resolved != nil {
				t.Errorf("ResolveSourceProfile() = %#v, want nil", resolved)
			}
		})
	}
}

func TestResolveDefaultSourceProfile(t *testing.T) {
	awsConfig, err := ini.Load([]byte(`[default]
endpoint_url = https://default.example.com
radosgw_oidc_auth_type = token

[profile leaf]
source_profile = default
role_arn = arn:aws:iam::123456789012:role/Leaf
`))
	if err != nil {
		t.Fatalf("ini.Load() error = %v", err)
	}
	profileConfig, err := GetProfileConfig("leaf", awsConfig)
	if err != nil {
		t.Fatalf("GetProfileConfig() error = %v", err)
	}

	resolvedConfig, err := ResolveSourceProfile(profileConfig, awsConfig, false)
	if err != nil {
		t.Fatalf("ResolveSourceProfile() error = %v", err)
	}
	if resolvedConfig.EndpointURL != "https://default.example.com" {
		t.Errorf("EndpointURL = %q, want https://default.example.com", resolvedConfig.EndpointURL)
	}
}

func TestResolveSourceProfileWithOutputWritesVerboseDiagnostics(t *testing.T) {
	awsConfig, err := ini.Load([]byte(`[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_auth_type = token

[profile shared]
source_profile = base

[profile leaf]
source_profile = shared
role_arn = arn:aws:iam::123456789012:role/Leaf
`))
	if err != nil {
		t.Fatalf("ini.Load() error = %v", err)
	}
	leaf, err := GetProfileConfig("leaf", awsConfig)
	if err != nil {
		t.Fatalf("GetProfileConfig() error = %v", err)
	}

	var verboseOutput bytes.Buffer
	if _, err := ResolveSourceProfileWithOutput(leaf, awsConfig, true, &verboseOutput); err != nil {
		t.Fatalf("ResolveSourceProfileWithOutput(verbose=true) error = %v", err)
	}
	for _, want := range []string{
		"# Resolving source profile: shared\n",
		"# Resolving source profile: base\n",
	} {
		if !strings.Contains(verboseOutput.String(), want) {
			t.Errorf("verbose output = %q, want %q", verboseOutput.String(), want)
		}
	}

	var quietOutput bytes.Buffer
	if _, err := ResolveSourceProfileWithOutput(leaf, awsConfig, false, &quietOutput); err != nil {
		t.Fatalf("ResolveSourceProfileWithOutput(verbose=false) error = %v", err)
	}
	if quietOutput.Len() != 0 {
		t.Errorf("non-verbose output = %q, want empty", quietOutput.String())
	}
}

func TestResolveSourceProfileTokenFileInheritanceAndOverride(t *testing.T) {
	tests := []struct {
		name      string
		config    string
		wantToken string
	}{
		{
			name: "inherits web_identity_token_file",
			config: `[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_auth_type = token
web_identity_token_file = /var/run/secrets/base/token

[profile leaf]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Leaf
`,
			wantToken: "/var/run/secrets/base/token",
		},
		{
			name: "child radosgw_oidc_token_file overrides parent web_identity_token_file",
			config: `[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_auth_type = token
web_identity_token_file = /var/run/secrets/base/token

[profile leaf]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Leaf
radosgw_oidc_token_file = /var/run/secrets/leaf/token
`,
			wantToken: "/var/run/secrets/leaf/token",
		},
		{
			name: "child web_identity_token_file overrides parent radosgw_oidc_token_file",
			config: `[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_auth_type = token
radosgw_oidc_token_file = /var/run/secrets/base/token

[profile leaf]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Leaf
web_identity_token_file = /var/run/secrets/leaf/token
`,
			wantToken: "/var/run/secrets/leaf/token",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			awsConfig, err := ini.Load([]byte(test.config))
			if err != nil {
				t.Fatalf("ini.Load() error = %v", err)
			}
			leaf, err := GetProfileConfig("leaf", awsConfig)
			if err != nil {
				t.Fatalf("GetProfileConfig() error = %v", err)
			}
			resolved, err := ResolveSourceProfile(leaf, awsConfig, false)
			if err != nil {
				t.Fatalf("ResolveSourceProfile() error = %v", err)
			}
			normalized, err := resolved.Normalize()
			if err != nil {
				t.Fatalf("Normalize() error = %v", err)
			}
			if got := normalized.EffectiveTokenFile(); got != test.wantToken {
				t.Errorf("EffectiveTokenFile() = %q, want %q", got, test.wantToken)
			}
		})
	}
}

func TestResolveSourceProfileCallbackPortAndAuthTimeout(t *testing.T) {
	awsConfig, err := ini.Load([]byte(`[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_provider = https://oidc.example.com
radosgw_oidc_client_id = base-client
radosgw_oidc_auth_type = browser
radosgw_oidc_callback_port = 9400
radosgw_oidc_auth_timeout = 3m

[profile inherited]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Inherited

[profile override]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Override
radosgw_oidc_callback_port = 8400
radosgw_oidc_auth_timeout = 90s
`))
	if err != nil {
		t.Fatalf("ini.Load() error = %v", err)
	}

	inherited, err := GetProfileConfig("inherited", awsConfig)
	if err != nil {
		t.Fatalf("GetProfileConfig(inherited) error = %v", err)
	}
	resolvedInherited, err := ResolveSourceProfile(inherited, awsConfig, false)
	if err != nil {
		t.Fatalf("ResolveSourceProfile(inherited) error = %v", err)
	}
	if resolvedInherited.RadosGWOIDCCallbackPort != "9400" || resolvedInherited.RadosGWOIDCAuthTimeout != "3m" {
		t.Errorf("inherited = (port=%q, timeout=%q), want (9400, 3m)", resolvedInherited.RadosGWOIDCCallbackPort, resolvedInherited.RadosGWOIDCAuthTimeout)
	}

	override, err := GetProfileConfig("override", awsConfig)
	if err != nil {
		t.Fatalf("GetProfileConfig(override) error = %v", err)
	}
	resolvedOverride, err := ResolveSourceProfile(override, awsConfig, false)
	if err != nil {
		t.Fatalf("ResolveSourceProfile(override) error = %v", err)
	}
	if resolvedOverride.RadosGWOIDCCallbackPort != "8400" || resolvedOverride.RadosGWOIDCAuthTimeout != "90s" {
		t.Errorf("override = (port=%q, timeout=%q), want (8400, 90s)", resolvedOverride.RadosGWOIDCCallbackPort, resolvedOverride.RadosGWOIDCAuthTimeout)
	}
}

func TestResolveSourceProfileDeviceQR(t *testing.T) {
	awsConfig, err := ini.Load([]byte(`[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_provider = https://oidc.example.com
radosgw_oidc_client_id = base-client
radosgw_oidc_device_qr = true

[profile inherited]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Inherited

[profile disabled]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Disabled
radosgw_oidc_device_qr = false
`))
	if err != nil {
		t.Fatalf("ini.Load() error = %v", err)
	}

	inherited, err := GetProfileConfig("inherited", awsConfig)
	if err != nil {
		t.Fatalf("GetProfileConfig(inherited) error = %v", err)
	}
	resolvedInherited, err := ResolveSourceProfile(inherited, awsConfig, false)
	if err != nil {
		t.Fatalf("ResolveSourceProfile(inherited) error = %v", err)
	}
	if !resolvedInherited.RadosGWOIDCDeviceQR.Enabled() {
		t.Errorf("inherited device QR = %q, want enabled", resolvedInherited.RadosGWOIDCDeviceQR)
	}

	disabled, err := GetProfileConfig("disabled", awsConfig)
	if err != nil {
		t.Fatalf("GetProfileConfig(disabled) error = %v", err)
	}
	resolvedDisabled, err := ResolveSourceProfile(disabled, awsConfig, false)
	if err != nil {
		t.Fatalf("ResolveSourceProfile(disabled) error = %v", err)
	}
	if resolvedDisabled.RadosGWOIDCDeviceQR.Enabled() {
		t.Errorf("disabled device QR = %q, want disabled", resolvedDisabled.RadosGWOIDCDeviceQR)
	}
}

func TestResolveSourceProfileTokenType(t *testing.T) {
	awsConfig, err := ini.Load([]byte(`[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_provider = https://oidc.example.com
radosgw_oidc_client_id = base-client
radosgw_oidc_token_type = id_token

[profile inherited]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Inherited

[profile override]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Override
radosgw_oidc_token_type = access_token
`))
	if err != nil {
		t.Fatalf("ini.Load() error = %v", err)
	}

	inherited, err := GetProfileConfig("inherited", awsConfig)
	if err != nil {
		t.Fatalf("GetProfileConfig(inherited) error = %v", err)
	}
	resolvedInherited, err := ResolveSourceProfile(inherited, awsConfig, false)
	if err != nil {
		t.Fatalf("ResolveSourceProfile(inherited) error = %v", err)
	}
	if resolvedInherited.RadosGWOIDCTokenType != TokenTypeID {
		t.Errorf("inherited token type = %q, want %q", resolvedInherited.RadosGWOIDCTokenType, TokenTypeID)
	}

	override, err := GetProfileConfig("override", awsConfig)
	if err != nil {
		t.Fatalf("GetProfileConfig(override) error = %v", err)
	}
	resolvedOverride, err := ResolveSourceProfile(override, awsConfig, false)
	if err != nil {
		t.Fatalf("ResolveSourceProfile(override) error = %v", err)
	}
	if resolvedOverride.RadosGWOIDCTokenType != TokenTypeAccess {
		t.Errorf("override token type = %q, want %q", resolvedOverride.RadosGWOIDCTokenType, TokenTypeAccess)
	}
}

func TestResolveSourceProfileSessionDurationInheritanceAndOverride(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{
			name: "inherits duration_seconds",
			config: `[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_auth_type = token
duration_seconds = 7200

[profile leaf]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Leaf
`,
			want: "7200",
		},
		{
			name: "child radosgw_session_duration overrides parent duration_seconds",
			config: `[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_auth_type = token
duration_seconds = 7200

[profile leaf]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Leaf
radosgw_session_duration = 4h
`,
			want: "4h",
		},
		{
			name: "child duration_seconds overrides parent radosgw_session_duration",
			config: `[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_auth_type = token
radosgw_session_duration = 4h

[profile leaf]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/Leaf
duration_seconds = 1800
`,
			want: "1800",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			awsConfig, err := ini.Load([]byte(test.config))
			if err != nil {
				t.Fatalf("ini.Load() error = %v", err)
			}
			leaf, err := GetProfileConfig("leaf", awsConfig)
			if err != nil {
				t.Fatalf("GetProfileConfig() error = %v", err)
			}
			resolved, err := ResolveSourceProfile(leaf, awsConfig, false)
			if err != nil {
				t.Fatalf("ResolveSourceProfile() error = %v", err)
			}
			normalized, err := resolved.Normalize()
			if err != nil {
				t.Fatalf("Normalize() error = %v", err)
			}
			if got := normalized.EffectiveSessionDuration(); got != test.want {
				t.Errorf("EffectiveSessionDuration() = %q, want %q", got, test.want)
			}
		})
	}
}

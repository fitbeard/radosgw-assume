package config

import (
	"reflect"
	"strings"
	"testing"

	"gopkg.in/ini.v1"
)

func TestGetRadosGWProfiles(t *testing.T) {
	configContent := `[profile zulu]
endpoint_url = https://zulu.example.com
radosgw_oidc_provider = https://oidc.example.com
role_arn = arn:aws:iam::123456789012:role/ZuluRole

[profile base-without-role]
endpoint_url = https://base.example.com
radosgw_oidc_provider = https://oidc.example.com

[profile incomplete-profile]
endpoint_url = https://test2.example.com

[profile empty-role]
endpoint_url = https://test3.example.com
role_arn =

[sso-session corp]
endpoint_url = https://sso.example.com
role_arn = arn:aws:iam::123456789012:role/NotAProfile

[services custom]
endpoint_url = https://services.example.com
role_arn = arn:aws:iam::123456789012:role/NotAProfile

[default]
endpoint_url = https://default.example.com
role_arn = arn:aws:iam::123456789012:role/DefaultRole

[profile alpha]
endpoint_url = https://alpha.example.com
role_arn = arn:aws:iam::123456789012:role/AlphaRole
`

	awsConfig, err := ini.Load([]byte(configContent))
	if err != nil {
		t.Fatal(err)
	}

	profiles := GetRadosGWProfiles(awsConfig)
	want := []string{"alpha", "default", "zulu"}
	if !reflect.DeepEqual(profiles, want) {
		t.Errorf("GetRadosGWProfiles() = %v, want %v", profiles, want)
	}
}

func TestGetRadosGWProfilesIncludesInheritedProfiles(t *testing.T) {
	configContent := `[profile base]
endpoint_url = https://base.example.com
radosgw_oidc_auth_type = token

[profile shared]
source_profile = base

[profile inherited]
source_profile = shared
role_arn = arn:aws:iam::123456789012:role/InheritedRole

[profile orphan]
source_profile = missing
role_arn = arn:aws:iam::123456789012:role/OrphanRole

[profile orphan-with-endpoint]
source_profile = missing
endpoint_url = https://orphan.example.com
role_arn = arn:aws:iam::123456789012:role/OrphanRole

[profile cycle-a]
source_profile = cycle-b
role_arn = arn:aws:iam::123456789012:role/CycleA

[profile cycle-b]
source_profile = cycle-a
role_arn = arn:aws:iam::123456789012:role/CycleB
`

	awsConfig, err := ini.Load([]byte(configContent))
	if err != nil {
		t.Fatalf("ini.Load() error = %v", err)
	}

	profiles := GetRadosGWProfiles(awsConfig)
	if len(profiles) != 1 || profiles[0] != "inherited" {
		t.Errorf("GetRadosGWProfiles() = %v, want [inherited]", profiles)
	}
}

func TestGetProfileConfig(t *testing.T) {
	configContent := `[profile test-profile]
endpoint_url = https://test.example.com
radosgw_oidc_provider = https://oidc.example.com
radosgw_oidc_client_id = test-client
role_arn = arn:aws:iam::123456789012:role/TestRole

[default]
endpoint_url = https://default.example.com
radosgw_oidc_provider = https://default-oidc.example.com
`

	config, err := ini.Load([]byte(configContent))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name        string
		profileName string
		wantErr     bool
		wantURL     string
	}{
		{
			name:        "existing profile",
			profileName: "test-profile",
			wantErr:     false,
			wantURL:     "https://test.example.com",
		},
		{
			name:        "default profile",
			profileName: "default",
			wantErr:     false,
			wantURL:     "https://default.example.com",
		},
		{
			name:        "nonexistent profile",
			profileName: "nonexistent",
			wantErr:     true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			profileConfig, err := GetProfileConfig(test.profileName, config)

			if test.wantErr {
				if err == nil {
					t.Errorf("GetProfileConfig() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("GetProfileConfig() unexpected error: %v", err)
				return
			}

			if profileConfig.EndpointURL != test.wantURL {
				t.Errorf("GetProfileConfig() endpoint = %v, want %v", profileConfig.EndpointURL, test.wantURL)
			}
		})
	}
}

func TestGetProfileConfigRejectsInvalidValues(t *testing.T) {
	for _, test := range []struct {
		name        string
		setting     string
		wantContain string
	}{
		{name: "auth type", setting: "radosgw_oidc_auth_type = password", wantContain: "radosgw_oidc_auth_type"},
		{name: "PKCE method", setting: "radosgw_oidc_pkce_method = s256", wantContain: "radosgw_oidc_pkce_method"},
		{name: "SSL verification", setting: "radosgw_ssl_verify = yes", wantContain: "radosgw_ssl_verify"},
		{name: "role session name", setting: "role_session_name = invalid_session", wantContain: "role_session_name"},
	} {
		t.Run(test.name, func(t *testing.T) {
			awsConfig, err := ini.Load([]byte("[profile invalid]\nendpoint_url = https://storage.example.com\n" + test.setting + "\n"))
			if err != nil {
				t.Fatalf("ini.Load() error = %v", err)
			}

			profile, err := GetProfileConfig("invalid", awsConfig)
			if err == nil || !strings.Contains(err.Error(), test.wantContain) || !strings.Contains(err.Error(), "profile 'invalid'") {
				t.Errorf("GetProfileConfig() error = %v, want profile-specific error containing %q", err, test.wantContain)
			}
			if profile != nil {
				t.Errorf("GetProfileConfig() = %#v, want nil", profile)
			}
		})
	}
}

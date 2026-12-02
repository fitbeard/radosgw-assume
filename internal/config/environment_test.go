package config

import (
	"strings"
	"testing"
)

func TestGetProfileConfigFromEnv(t *testing.T) {
	tests := []struct {
		name                string
		envVars             map[string]string
		wantErr             bool
		wantURL             string
		wantAuthType        AuthType
		wantTokenType       TokenType
		wantTokenFile       string
		wantScope           string
		wantPKCEMethod      PKCEMethod
		wantCallbackPort    string
		wantAuthTimeout     string
		wantDeviceQR        DeviceQR
		wantSSLVerify       SSLVerification
		wantCABundle        string
		wantRoleARN         string
		wantSessionName     string
		wantSessionDuration string
		wantErrContain      string
	}{
		{
			name: "complete OIDC config",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":       "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER":  "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID": "test-client",
			},
			wantErr:        false,
			wantURL:        "https://test.example.com",
			wantAuthType:   AuthTypeDevice,
			wantTokenType:  TokenTypeAccess,
			wantScope:      DefaultOIDCScope,
			wantPKCEMethod: PKCEMethodS256,
			wantSSLVerify:  SSLVerificationTrue,
		},
		{
			name: "token auth type",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":       "https://test.example.com",
				"RADOSGW_OIDC_AUTH_TYPE": "token",
			},
			wantErr:       false,
			wantURL:       "https://test.example.com",
			wantAuthType:  AuthTypeToken,
			wantSSLVerify: SSLVerificationTrue,
		},
		{
			name: "with all optional OIDC values",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":           "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER":      "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID":     "test-client",
				"RADOSGW_OIDC_AUTH_TYPE":     "browser",
				"RADOSGW_OIDC_TOKEN_TYPE":    "id_token",
				"RADOSGW_OIDC_SCOPE":         "openid profile",
				"RADOSGW_OIDC_PKCE_METHOD":   "plain",
				"RADOSGW_OIDC_CALLBACK_PORT": "8400",
				"RADOSGW_OIDC_AUTH_TIMEOUT":  "2m",
				"RADOSGW_OIDC_DEVICE_QR":     "true",
				"RADOSGW_SSL_VERIFY":         "false",
				"AWS_CA_BUNDLE":              "/etc/ssl/custom-ca.pem",
				"RADOSGW_ROLE_ARN":           "arn:aws:iam::123456789012:role/TestRole",
				"RADOSGW_ROLE_SESSION_NAME":  "custom-session",
				"RADOSGW_SESSION_DURATION":   "4h",
			},
			wantURL:             "https://test.example.com",
			wantAuthType:        AuthTypeBrowser,
			wantTokenType:       TokenTypeID,
			wantScope:           "openid profile",
			wantPKCEMethod:      PKCEMethodPlain,
			wantCallbackPort:    "8400",
			wantAuthTimeout:     "2m",
			wantDeviceQR:        DeviceQRTrue,
			wantSSLVerify:       SSLVerificationFalse,
			wantCABundle:        "/etc/ssl/custom-ca.pem",
			wantRoleARN:         "arn:aws:iam::123456789012:role/TestRole",
			wantSessionName:     "custom-session",
			wantSessionDuration: "4h",
		},
		{
			name: "with custom session name",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":          "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER":     "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID":    "test-client",
				"RADOSGW_ROLE_SESSION_NAME": "my-custom-session",
			},
			wantErr:         false,
			wantURL:         "https://test.example.com",
			wantAuthType:    AuthTypeDevice,
			wantTokenType:   TokenTypeAccess,
			wantScope:       DefaultOIDCScope,
			wantPKCEMethod:  PKCEMethodS256,
			wantSSLVerify:   SSLVerificationTrue,
			wantSessionName: "my-custom-session",
		},
		{
			name: "token auth with custom session name",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":          "https://test.example.com",
				"RADOSGW_OIDC_AUTH_TYPE":    "token",
				"RADOSGW_SSL_VERIFY":        "0",
				"RADOSGW_ROLE_ARN":          "arn:aws:iam::123456789012:role/TokenRole",
				"RADOSGW_ROLE_SESSION_NAME": "token-session",
			},
			wantErr:         false,
			wantURL:         "https://test.example.com",
			wantAuthType:    AuthTypeToken,
			wantSSLVerify:   SSLVerificationZero,
			wantRoleARN:     "arn:aws:iam::123456789012:role/TokenRole",
			wantSessionName: "token-session",
		},
		{
			name: "missing endpoint",
			envVars: map[string]string{
				"RADOSGW_OIDC_PROVIDER":  "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID": "test-client",
			},
			wantErr: true,
		},
		{
			name: "missing OIDC provider (non-token auth)",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":       "https://test.example.com",
				"RADOSGW_OIDC_CLIENT_ID": "test-client",
			},
			wantErr: true,
		},
		{
			name: "missing OIDC client ID (non-token auth)",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":      "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER": "https://oidc.example.com",
			},
			wantErr: true,
		},
		{
			name: "unsupported auth type",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":       "https://test.example.com",
				"RADOSGW_OIDC_AUTH_TYPE": "password",
			},
			wantErr:        true,
			wantErrContain: "radosgw_oidc_auth_type",
		},
		{
			name: "unsupported PKCE method",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":         "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER":    "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID":   "test-client",
				"RADOSGW_OIDC_PKCE_METHOD": "s256",
			},
			wantErr:        true,
			wantErrContain: "radosgw_oidc_pkce_method",
		},
		{
			name: "unsupported SSL verification",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":       "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER":  "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID": "test-client",
				"RADOSGW_SSL_VERIFY":     "yes",
			},
			wantErr:        true,
			wantErrContain: "radosgw_ssl_verify",
		},
		{
			name: "token auth type with token file",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":        "https://test.example.com",
				"RADOSGW_OIDC_AUTH_TYPE":  "token",
				"RADOSGW_OIDC_TOKEN_FILE": "/var/run/secrets/kubernetes.io/serviceaccount/token",
			},
			wantErr:       false,
			wantURL:       "https://test.example.com",
			wantAuthType:  AuthTypeToken,
			wantTokenFile: "/var/run/secrets/kubernetes.io/serviceaccount/token",
			wantSSLVerify: SSLVerificationTrue,
		},
		{
			name: "token auth rejects both token and token file",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":        "https://test.example.com",
				"RADOSGW_OIDC_AUTH_TYPE":  "token",
				"RADOSGW_OIDC_TOKEN":      "direct-token",
				"RADOSGW_OIDC_TOKEN_FILE": "/var/run/secrets/token",
			},
			wantErr:        true,
			wantErrContain: "cannot be used together",
		},
		{
			name: "invalid callback port",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":           "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER":      "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID":     "test-client",
				"RADOSGW_OIDC_CALLBACK_PORT": "99999",
			},
			wantErr:        true,
			wantErrContain: "radosgw_oidc_callback_port",
		},
		{
			name: "invalid auth timeout",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":          "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER":     "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID":    "test-client",
				"RADOSGW_OIDC_AUTH_TIMEOUT": "30m",
			},
			wantErr:        true,
			wantErrContain: "radosgw_oidc_auth_timeout",
		},
		{
			name: "invalid device QR",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":       "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER":  "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID": "test-client",
				"RADOSGW_OIDC_DEVICE_QR": "yes",
			},
			wantErr:        true,
			wantErrContain: "radosgw_oidc_device_qr",
		},
		{
			name: "invalid token type",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":        "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER":   "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID":  "test-client",
				"RADOSGW_OIDC_TOKEN_TYPE": "refresh_token",
			},
			wantErr:        true,
			wantErrContain: "radosgw_oidc_token_type",
		},
		{
			name: "invalid session duration",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":         "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER":    "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID":   "test-client",
				"RADOSGW_SESSION_DURATION": "10m",
			},
			wantErr:        true,
			wantErrContain: "radosgw_session_duration",
		},
		{
			name: "invalid role session name",
			envVars: map[string]string{
				"AWS_ENDPOINT_URL":          "https://test.example.com",
				"RADOSGW_OIDC_PROVIDER":     "https://oidc.example.com",
				"RADOSGW_OIDC_CLIENT_ID":    "test-client",
				"RADOSGW_ROLE_SESSION_NAME": "-invalid",
			},
			wantErr:        true,
			wantErrContain: "role_session_name",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, key := range []string{
				"AWS_ENDPOINT_URL",
				"RADOSGW_OIDC_PROVIDER",
				"RADOSGW_OIDC_CLIENT_ID",
				"RADOSGW_OIDC_AUTH_TYPE",
				"RADOSGW_OIDC_TOKEN_TYPE",
				"RADOSGW_OIDC_TOKEN",
				"RADOSGW_OIDC_TOKEN_FILE",
				"RADOSGW_OIDC_SCOPE",
				"RADOSGW_OIDC_PKCE_METHOD",
				"RADOSGW_OIDC_CALLBACK_PORT",
				"RADOSGW_OIDC_AUTH_TIMEOUT",
				"RADOSGW_OIDC_DEVICE_QR",
				"RADOSGW_SSL_VERIFY",
				"AWS_CA_BUNDLE",
				"RADOSGW_ROLE_ARN",
				"RADOSGW_ROLE_SESSION_NAME",
				"RADOSGW_SESSION_DURATION",
			} {
				t.Setenv(key, "")
			}

			for key, value := range test.envVars {
				t.Setenv(key, value)
			}

			profileConfig, err := GetProfileConfigFromEnv()

			if test.wantErr {
				if err == nil {
					t.Errorf("GetProfileConfigFromEnv() expected error but got none")
				} else if test.wantErrContain != "" && !strings.Contains(err.Error(), test.wantErrContain) {
					t.Errorf("GetProfileConfigFromEnv() error = %v, want containing %q", err, test.wantErrContain)
				}
				return
			}

			if err != nil {
				t.Errorf("GetProfileConfigFromEnv() unexpected error: %v", err)
				return
			}

			if profileConfig.EndpointURL != test.wantURL {
				t.Errorf("GetProfileConfigFromEnv() endpoint = %v, want %v", profileConfig.EndpointURL, test.wantURL)
			}
			if profileConfig.RadosGWOIDCAuthType != test.wantAuthType {
				t.Errorf("GetProfileConfigFromEnv() auth_type = %v, want %v", profileConfig.RadosGWOIDCAuthType, test.wantAuthType)
			}
			if profileConfig.RadosGWOIDCTokenType != test.wantTokenType {
				t.Errorf("GetProfileConfigFromEnv() token_type = %q, want %q", profileConfig.RadosGWOIDCTokenType, test.wantTokenType)
			}
			if profileConfig.EffectiveTokenFile() != test.wantTokenFile {
				t.Errorf("GetProfileConfigFromEnv() token_file = %q, want %q", profileConfig.EffectiveTokenFile(), test.wantTokenFile)
			}
			if profileConfig.RadosGWOIDCScope != test.wantScope {
				t.Errorf("GetProfileConfigFromEnv() scope = %v, want %v", profileConfig.RadosGWOIDCScope, test.wantScope)
			}
			if profileConfig.RadosGWOIDCPKCEMethod != test.wantPKCEMethod {
				t.Errorf("GetProfileConfigFromEnv() pkce_method = %v, want %v", profileConfig.RadosGWOIDCPKCEMethod, test.wantPKCEMethod)
			}
			if profileConfig.RadosGWOIDCCallbackPort != test.wantCallbackPort {
				t.Errorf("GetProfileConfigFromEnv() callback_port = %q, want %q", profileConfig.RadosGWOIDCCallbackPort, test.wantCallbackPort)
			}
			if profileConfig.RadosGWOIDCAuthTimeout != test.wantAuthTimeout {
				t.Errorf("GetProfileConfigFromEnv() auth_timeout = %q, want %q", profileConfig.RadosGWOIDCAuthTimeout, test.wantAuthTimeout)
			}
			if profileConfig.RadosGWOIDCDeviceQR != test.wantDeviceQR {
				t.Errorf("GetProfileConfigFromEnv() device_qr = %q, want %q", profileConfig.RadosGWOIDCDeviceQR, test.wantDeviceQR)
			}
			if profileConfig.RadosGWSSLVerify != test.wantSSLVerify {
				t.Errorf("GetProfileConfigFromEnv() ssl_verify = %v, want %v", profileConfig.RadosGWSSLVerify, test.wantSSLVerify)
			}
			if profileConfig.CABundle != test.wantCABundle {
				t.Errorf("GetProfileConfigFromEnv() ca_bundle = %q, want %q", profileConfig.CABundle, test.wantCABundle)
			}
			if profileConfig.RoleArn != test.wantRoleARN {
				t.Errorf("GetProfileConfigFromEnv() role_arn = %v, want %v", profileConfig.RoleArn, test.wantRoleARN)
			}
			if profileConfig.RoleSessionName != test.wantSessionName {
				t.Errorf("GetProfileConfigFromEnv() session_name = %v, want %v", profileConfig.RoleSessionName, test.wantSessionName)
			}
			if profileConfig.EffectiveSessionDuration() != test.wantSessionDuration {
				t.Errorf("GetProfileConfigFromEnv() session_duration = %q, want %q", profileConfig.EffectiveSessionDuration(), test.wantSessionDuration)
			}
		})
	}
}

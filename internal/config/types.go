package config

// ProfileConfig represents the configuration for a RadosGW profile
type ProfileConfig struct {
	EndpointURL             string          `ini:"endpoint_url"`
	RadosGWOIDCProvider     string          `ini:"radosgw_oidc_provider"`
	RadosGWOIDCClientID     string          `ini:"radosgw_oidc_client_id"`
	RadosGWOIDCAuthType     AuthType        `ini:"radosgw_oidc_auth_type"`
	RadosGWOIDCTokenType    TokenType       `ini:"radosgw_oidc_token_type"`
	RadosGWOIDCTokenFile    string          `ini:"radosgw_oidc_token_file"`
	WebIdentityTokenFile    string          `ini:"web_identity_token_file"`
	RadosGWOIDCScope        string          `ini:"radosgw_oidc_scope"`
	RadosGWOIDCPKCEMethod   PKCEMethod      `ini:"radosgw_oidc_pkce_method"`
	RadosGWOIDCCallbackPort string          `ini:"radosgw_oidc_callback_port"`
	RadosGWOIDCAuthTimeout  string          `ini:"radosgw_oidc_auth_timeout"`
	RadosGWOIDCDeviceQR     DeviceQR        `ini:"radosgw_oidc_device_qr"`
	RadosGWSSLVerify        SSLVerification `ini:"radosgw_ssl_verify"`
	CABundle                string          `ini:"ca_bundle"`
	RoleArn                 string          `ini:"role_arn"`
	RoleSessionName         string          `ini:"role_session_name"`
	DurationSeconds         string          `ini:"duration_seconds"`
	RadosGWSessionDuration  string          `ini:"radosgw_session_duration"`
	SourceProfile           string          `ini:"source_profile"`
}

// AssumeRoleResult contains the result of an STS AssumeRoleWithWebIdentity operation
type AssumeRoleResult struct {
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	Expiration      string
	ProfileName     string
	EndpointURL     string
	AssumedRoleArn  string
	CABundle        string `json:"CABundle,omitempty"`
}

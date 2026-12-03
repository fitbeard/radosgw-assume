package main

import (
	"errors"
	"testing"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/credentialcache"

	"gopkg.in/ini.v1"
)

func TestBuildProfileOptions(t *testing.T) {
	awsConfig, err := ini.Load([]byte(`
[profile base]
endpoint_url = https://rgw.example.com:8443/s3
radosgw_oidc_auth_type = browser

[profile prod]
source_profile = base
role_arn = arn:aws:iam::123456789012:role/examples/AdminRole

[profile dev]
endpoint_url = https://rgw-dev.example.com
role_arn = arn:aws:iam:::role/ReadOnly
`))
	if err != nil {
		t.Fatalf("ini.Load() error = %v", err)
	}

	inspectCache := func() (credentialcache.Summary, error) {
		return credentialcache.Summary{
			Entries: []credentialcache.EntrySummary{
				{ProfileName: "prod", Remaining: 20 * time.Minute},
				{ProfileName: "prod", Remaining: 45 * time.Minute},
				{ProfileName: "dev", Expired: true, Remaining: -5 * time.Minute},
			},
		}, nil
	}

	options := buildProfileOptions([]string{"dev", "prod"}, awsConfig, true, inspectCache)
	if len(options) != 2 {
		t.Fatalf("len(options) = %d, want 2", len(options))
	}

	dev := options[0]
	if dev.Name != "dev" || dev.AuthType != "device" || dev.EndpointHost != "rgw-dev.example.com" || dev.RoleName != "ReadOnly" || dev.CacheRemaining != 0 {
		t.Errorf("unexpected dev option: %+v", dev)
	}

	prod := options[1]
	if prod.Name != "prod" || prod.AuthType != "browser" || prod.EndpointHost != "rgw.example.com:8443" || prod.RoleName != "examples/AdminRole" || prod.CacheRemaining != 45*time.Minute {
		t.Errorf("unexpected prod option: %+v", prod)
	}
}

func TestBuildProfileOptionsCacheHandling(t *testing.T) {
	t.Run("skips cache inspection when disabled", func(t *testing.T) {
		called := false
		options := buildProfileOptions([]string{"prod"}, ini.Empty(), false, func() (credentialcache.Summary, error) {
			called = true
			return credentialcache.Summary{}, nil
		})
		if called {
			t.Fatal("expected inspectCache not to be called when includeCache is false")
		}
		if len(options) != 1 || options[0].Name != "prod" || options[0].CacheRemaining != 0 {
			t.Errorf("unexpected options: %+v", options)
		}
	})

	t.Run("ignores cache inspection errors gracefully", func(t *testing.T) {
		options := buildProfileOptions([]string{"prod"}, ini.Empty(), true, func() (credentialcache.Summary, error) {
			return credentialcache.Summary{}, errors.New("cache unreadable")
		})
		if len(options) != 1 || options[0].Name != "prod" || options[0].CacheRemaining != 0 {
			t.Errorf("unexpected options: %+v", options)
		}
	})
}

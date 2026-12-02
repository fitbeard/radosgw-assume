package credentials

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/config"
	"github.com/fitbeard/radosgw-assume/internal/credentialcache"

	"gopkg.in/ini.v1"
)

type testProcessCredentialCache struct {
	key      string
	result   *config.AssumeRoleResult
	hit      bool
	err      error
	retrieve bool
}

func (cache *testProcessCredentialCache) GetOrRetrieve(_ context.Context, key string, retrieve func() (*config.AssumeRoleResult, error)) (*config.AssumeRoleResult, bool, error) {
	cache.key = key
	if cache.err != nil {
		return nil, false, cache.err
	}
	if cache.retrieve {
		result, err := retrieve()
		return result, false, err
	}
	return cache.result, cache.hit, nil
}

func TestGetProcessCredentialsBypassesCache(t *testing.T) {
	profileConfig := processTestProfile()
	want := processTestResult()
	dependencies := processTestDependencies(t)
	dependencies.getCredentials = func(_ context.Context, options RequestOptions) (*config.AssumeRoleResult, error) {
		if options.ProfileName != "profile" || options.ProfileConfig != profileConfig || options.AWSConfig != nil || !options.Verbose || options.SessionDuration != 12*time.Hour || options.Output == nil {
			t.Error("getCredentials() received unexpected arguments")
		}
		return want, nil
	}

	var output bytes.Buffer
	result, err := getProcessCredentials(t.Context(), ProcessRequestOptions{
		RequestOptions: RequestOptions{
			ProfileName:     "profile",
			ProfileConfig:   profileConfig,
			Verbose:         true,
			SessionDuration: 12 * time.Hour,
			Output:          &output,
		},
		NoCache: true,
	}, dependencies)
	if err != nil {
		t.Fatalf("getProcessCredentials() error = %v", err)
	}
	if result != want {
		t.Errorf("getProcessCredentials() result = %p, want %p", result, want)
	}
	if !strings.Contains(output.String(), "Configure the AWS consumer endpoint separately: https://storage.example.com") {
		t.Errorf("output = %q, want endpoint configuration reminder", output.String())
	}
}

func TestGetProcessCredentialsHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := GetProcessCredentials(ctx, ProcessRequestOptions{RequestOptions: RequestOptions{
		ProfileName:     "profile",
		ProfileConfig:   processTestProfile(),
		SessionDuration: time.Hour,
		Output:          io.Discard,
	}})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("GetProcessCredentials() error = %v, want context cancellation", err)
	}
}

func TestGetProcessCredentialsCachesResolvedProfile(t *testing.T) {
	profileConfig := &config.ProfileConfig{SourceProfile: "base", RoleArn: "arn:derived"}
	effectiveConfig := processTestProfile()
	want := processTestResult()
	cache := &testProcessCredentialCache{retrieve: true}
	dependencies := processTestDependencies(t)
	dependencies.resolveSourceProfile = func(gotProfile *config.ProfileConfig, gotConfig *ini.File, verbose bool) (*config.ProfileConfig, error) {
		if gotProfile != profileConfig || gotConfig != nil || verbose {
			t.Error("resolveSourceProfile() received unexpected arguments")
		}
		return effectiveConfig, nil
	}
	dependencies.getenv = func(name string) string {
		if name != "RADOSGW_OIDC_TOKEN" {
			t.Errorf("getenv() name = %q", name)
		}
		return "ignored-device-token"
	}
	dependencies.newCache = func(duration time.Duration) (processCredentialCache, error) {
		if duration != time.Hour {
			t.Errorf("newCache() duration = %v, want 1h", duration)
		}
		return cache, nil
	}
	dependencies.getCredentials = func(context.Context, RequestOptions) (*config.AssumeRoleResult, error) {
		return want, nil
	}

	result, err := getProcessCredentials(t.Context(), ProcessRequestOptions{RequestOptions: RequestOptions{
		ProfileName:     "profile",
		ProfileConfig:   profileConfig,
		SessionDuration: time.Hour,
		Output:          &bytes.Buffer{},
	}}, dependencies)
	if err != nil {
		t.Fatalf("getProcessCredentials() error = %v", err)
	}
	if result != want || cache.key == "" {
		t.Errorf("getProcessCredentials() = (%p, key %q), want fresh cached result", result, cache.key)
	}
}

func TestGetProcessCredentialsReportsCacheHit(t *testing.T) {
	want := processTestResult()
	cache := &testProcessCredentialCache{result: want, hit: true}
	dependencies := processTestDependencies(t)
	dependencies.resolveSourceProfile = func(profile *config.ProfileConfig, _ *ini.File, _ bool) (*config.ProfileConfig, error) {
		return profile, nil
	}
	dependencies.getenv = func(string) string { return "" }
	dependencies.newCache = func(time.Duration) (processCredentialCache, error) { return cache, nil }
	var output bytes.Buffer

	result, err := getProcessCredentials(t.Context(), ProcessRequestOptions{RequestOptions: RequestOptions{
		ProfileName:     "profile",
		ProfileConfig:   processTestProfile(),
		Verbose:         true,
		SessionDuration: time.Hour,
		Output:          &output,
	}}, dependencies)
	if err != nil {
		t.Fatalf("getProcessCredentials() error = %v", err)
	}
	if result != want {
		t.Errorf("getProcessCredentials() result = %p, want %p", result, want)
	}
	if !strings.Contains(output.String(), "# Using cached credentials for profile: profile") {
		t.Errorf("output = %q, want cache hit message", output.String())
	}
	if strings.Contains(output.String(), "consumer endpoint") {
		t.Errorf("output = %q, must not repeat endpoint configuration reminder on a cache hit", output.String())
	}
}

func TestGetProcessCredentialsHidesEndpointReminderWithoutVerbose(t *testing.T) {
	want := processTestResult()
	cache := &testProcessCredentialCache{result: want, hit: true}
	dependencies := processTestDependencies(t)
	dependencies.resolveSourceProfile = func(profile *config.ProfileConfig, _ *ini.File, _ bool) (*config.ProfileConfig, error) {
		return profile, nil
	}
	dependencies.getenv = func(string) string { return "" }
	dependencies.newCache = func(time.Duration) (processCredentialCache, error) { return cache, nil }
	var output bytes.Buffer

	if _, err := getProcessCredentials(t.Context(), ProcessRequestOptions{RequestOptions: RequestOptions{
		ProfileName:     "profile",
		ProfileConfig:   processTestProfile(),
		SessionDuration: time.Hour,
		Output:          &output,
	}}, dependencies); err != nil {
		t.Fatalf("getProcessCredentials() error = %v", err)
	}
	if output.Len() != 0 {
		t.Errorf("output = %q, want no non-verbose output", output.String())
	}
}

func TestGetProcessCredentialsUsesDefaultCache(t *testing.T) {
	cacheRoot := t.TempDir()
	t.Setenv("HOME", cacheRoot)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(cacheRoot, "cache"))
	profile := processTestProfile()
	want := processTestResult()
	want.Expiration = time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	key, err := credentialcache.Key("profile", profile, time.Hour, "")
	if err != nil {
		t.Fatalf("credentialcache.Key() error = %v", err)
	}
	cache, err := credentialcache.New(time.Hour)
	if err != nil {
		t.Fatalf("credentialcache.New() error = %v", err)
	}
	if _, _, err := cache.GetOrRetrieve(t.Context(), key, func() (*config.AssumeRoleResult, error) { return want, nil }); err != nil {
		t.Fatalf("populate cache: %v", err)
	}

	var output bytes.Buffer
	result, err := GetProcessCredentials(t.Context(), ProcessRequestOptions{RequestOptions: RequestOptions{
		ProfileName:     "profile",
		ProfileConfig:   profile,
		Verbose:         true,
		SessionDuration: time.Hour,
		Output:          &output,
	}})
	if err != nil {
		t.Fatalf("GetProcessCredentials() error = %v", err)
	}
	if result.AccessKeyID != want.AccessKeyID {
		t.Errorf("GetProcessCredentials() access key = %q, want cached value", result.AccessKeyID)
	}
	if !strings.Contains(output.String(), "# Using cached credentials for profile: profile") {
		t.Errorf("output = %q, want cache hit message", output.String())
	}
}

func TestGetProcessCredentialsInvalidatesCacheOnTokenFileRotation(t *testing.T) {
	cacheRoot := t.TempDir()
	t.Setenv("HOME", cacheRoot)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(cacheRoot, "cache"))
	t.Setenv("RADOSGW_OIDC_TOKEN", "")
	t.Setenv("RADOSGW_OIDC_TOKEN_FILE", "")

	tokenFile := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(tokenFile, []byte("projected-token-v1\n"), 0o600); err != nil {
		t.Fatalf("write initial token: %v", err)
	}

	profile := &config.ProfileConfig{
		EndpointURL:          "https://storage.example.com",
		RadosGWOIDCAuthType:  config.AuthTypeToken,
		WebIdentityTokenFile: tokenFile,
		RoleArn:              "arn:aws:iam::123456789012:role/K8sRole",
		RoleSessionName:      "k8s-session",
	}

	retrievals := 0
	dependencies := newProcessCredentialDependencies()
	dependencies.getCredentials = func(_ context.Context, _ RequestOptions) (*config.AssumeRoleResult, error) {
		retrievals++
		result := processTestResult()
		result.AccessKeyID = "access-key-" + string(rune('0'+retrievals))
		result.Expiration = time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
		return result, nil
	}

	request := ProcessRequestOptions{RequestOptions: RequestOptions{
		ProfileName:     "k8s",
		ProfileConfig:   profile,
		SessionDuration: time.Hour,
		Output:          io.Discard,
	}}

	first, err := getProcessCredentials(t.Context(), request, dependencies)
	if err != nil {
		t.Fatalf("first getProcessCredentials() error = %v", err)
	}
	second, err := getProcessCredentials(t.Context(), request, dependencies)
	if err != nil {
		t.Fatalf("second getProcessCredentials() error = %v", err)
	}
	if retrievals != 1 || second.AccessKeyID != first.AccessKeyID {
		t.Fatalf("expected cache hit before token rotation: retrievals=%d, keys=(%q, %q)", retrievals, first.AccessKeyID, second.AccessKeyID)
	}

	if err := os.WriteFile(tokenFile, []byte("projected-token-v2\n"), 0o600); err != nil {
		t.Fatalf("rotate token: %v", err)
	}

	third, err := getProcessCredentials(t.Context(), request, dependencies)
	if err != nil {
		t.Fatalf("third getProcessCredentials() error = %v", err)
	}
	if retrievals != 2 || third.AccessKeyID == first.AccessKeyID {
		t.Fatalf("expected cache miss after token rotation: retrievals=%d, keys=(%q, %q)", retrievals, first.AccessKeyID, third.AccessKeyID)
	}
}

func TestGetProcessCredentialsTokenFileConflictError(t *testing.T) {
	dependencies := processTestDependencies(t)
	dependencies.resolveSourceProfile = func(profile *config.ProfileConfig, _ *ini.File, _ bool) (*config.ProfileConfig, error) {
		return profile, nil
	}
	dependencies.getenv = func(key string) string {
		switch key {
		case "RADOSGW_OIDC_TOKEN":
			return "direct-token"
		case "RADOSGW_OIDC_TOKEN_FILE":
			return "/var/run/token"
		default:
			return ""
		}
	}

	_, err := getProcessCredentials(t.Context(), ProcessRequestOptions{RequestOptions: RequestOptions{
		ProfileName: "token-profile",
		ProfileConfig: &config.ProfileConfig{
			EndpointURL:         "https://storage.example.com",
			RadosGWOIDCAuthType: config.AuthTypeToken,
			RoleArn:             "arn:role",
		},
		SessionDuration: time.Hour,
		Output:          &bytes.Buffer{},
	}}, dependencies)
	if err == nil || !strings.Contains(err.Error(), "cannot be used together") {
		t.Errorf("getProcessCredentials() error = %v, want token conflict error", err)
	}
}

func TestGetProcessCredentialsUsesProfileDurationWhenUnset(t *testing.T) {
	profile := processTestProfile()
	profile.DurationSeconds = "7200"

	cache := &testProcessCredentialCache{retrieve: true}
	dependencies := processTestDependencies(t)
	dependencies.resolveSourceProfile = func(p *config.ProfileConfig, _ *ini.File, _ bool) (*config.ProfileConfig, error) {
		return p, nil
	}
	var gotCacheDuration time.Duration
	dependencies.newCache = func(duration time.Duration) (processCredentialCache, error) {
		gotCacheDuration = duration
		return cache, nil
	}
	var gotRetrieveDuration time.Duration
	dependencies.getCredentials = func(_ context.Context, options RequestOptions) (*config.AssumeRoleResult, error) {
		gotRetrieveDuration = options.SessionDuration
		return processTestResult(), nil
	}

	if _, err := getProcessCredentials(t.Context(), ProcessRequestOptions{RequestOptions: RequestOptions{
		ProfileName:     "profile",
		ProfileConfig:   profile,
		SessionDuration: 0,
		Output:          io.Discard,
	}}, dependencies); err != nil {
		t.Fatalf("getProcessCredentials() error = %v", err)
	}
	if gotCacheDuration != 2*time.Hour {
		t.Errorf("newCache() duration = %v, want 2h", gotCacheDuration)
	}
	if gotRetrieveDuration != 2*time.Hour {
		t.Errorf("getCredentials() duration = %v, want 2h", gotRetrieveDuration)
	}
	wantKey, err := credentialcache.Key("profile", profile, 2*time.Hour, "")
	if err != nil {
		t.Fatalf("credentialcache.Key() error = %v", err)
	}
	if cache.key != wantKey {
		t.Errorf("cache key = %q, want %q (matching 2h profile duration)", cache.key, wantKey)
	}
}

func TestGetCachedCredentialsFallbackOnCacheError(t *testing.T) {
	t.Run("falls back when cache initialization fails", func(t *testing.T) {
		want := processTestResult()
		dependencies := processTestDependencies(t)
		dependencies.resolveSourceProfile = func(profile *config.ProfileConfig, _ *ini.File, _ bool) (*config.ProfileConfig, error) {
			return profile, nil
		}
		dependencies.newCache = func(time.Duration) (processCredentialCache, error) {
			return nil, errors.New("read-only filesystem")
		}
		dependencies.getCredentials = func(context.Context, RequestOptions) (*config.AssumeRoleResult, error) {
			return want, nil
		}

		var output bytes.Buffer
		result, cacheHit, err := getCachedCredentials(t.Context(), CachedRequestOptions{
			RequestOptions: RequestOptions{
				ProfileName:     "profile",
				ProfileConfig:   processTestProfile(),
				Verbose:         true,
				SessionDuration: time.Hour,
				Output:          &output,
			},
			FallbackOnError: true,
		}, dependencies)
		if err != nil {
			t.Fatalf("getCachedCredentials() error = %v", err)
		}
		if cacheHit || result != want {
			t.Errorf("getCachedCredentials() = (%p, hit=%v), want uncached fallback result", result, cacheHit)
		}
		if !strings.Contains(output.String(), "credential cache unavailable (read-only filesystem)") {
			t.Errorf("output = %q, want cache fallback warning", output.String())
		}
	})

	t.Run("does not retry when retrieval itself failed inside cache", func(t *testing.T) {
		calls := 0
		cache := &testProcessCredentialCache{retrieve: true}
		dependencies := processTestDependencies(t)
		dependencies.resolveSourceProfile = func(profile *config.ProfileConfig, _ *ini.File, _ bool) (*config.ProfileConfig, error) {
			return profile, nil
		}
		dependencies.newCache = func(time.Duration) (processCredentialCache, error) { return cache, nil }
		dependencies.getCredentials = func(context.Context, RequestOptions) (*config.AssumeRoleResult, error) {
			calls++
			return nil, errors.New("oidc auth failed")
		}

		_, _, err := getCachedCredentials(t.Context(), CachedRequestOptions{
			RequestOptions: RequestOptions{
				ProfileName:     "profile",
				ProfileConfig:   processTestProfile(),
				SessionDuration: time.Hour,
				Output:          io.Discard,
			},
			FallbackOnError: true,
		}, dependencies)
		if err == nil || !strings.Contains(err.Error(), "oidc auth failed") {
			t.Fatalf("getCachedCredentials() error = %v, want oidc auth failed", err)
		}
		if calls != 1 {
			t.Errorf("getCredentials calls = %d, want 1", calls)
		}
	})
}

func TestGetCachedCredentialsSharesCacheWithProcessCredentials(t *testing.T) {
	cacheRoot := t.TempDir()
	t.Setenv("HOME", cacheRoot)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(cacheRoot, "cache"))

	profile := processTestProfile()
	want := processTestResult()
	want.Expiration = time.Now().Add(time.Hour).UTC().Format(time.RFC3339)

	dependencies := newProcessCredentialDependencies()
	retrievals := 0
	dependencies.getCredentials = func(context.Context, RequestOptions) (*config.AssumeRoleResult, error) {
		retrievals++
		return want, nil
	}

	first, hit, err := getCachedCredentials(t.Context(), CachedRequestOptions{
		RequestOptions: RequestOptions{
			ProfileName:     "profile",
			ProfileConfig:   profile,
			SessionDuration: time.Hour,
			Output:          io.Discard,
		},
		FallbackOnError: true,
	}, dependencies)
	if err != nil {
		t.Fatalf("first getCachedCredentials() error = %v", err)
	}
	if hit || first.AccessKeyID != want.AccessKeyID || retrievals != 1 {
		t.Fatalf("first call = (hit=%v, key=%q, retrievals=%d), want miss and 1 retrieval", hit, first.AccessKeyID, retrievals)
	}

	var output bytes.Buffer
	second, err := GetProcessCredentials(t.Context(), ProcessRequestOptions{
		RequestOptions: RequestOptions{
			ProfileName:     "profile",
			ProfileConfig:   profile,
			Verbose:         true,
			SessionDuration: time.Hour,
			Output:          &output,
		},
	})
	if err != nil {
		t.Fatalf("GetProcessCredentials() error = %v", err)
	}
	if second.AccessKeyID != want.AccessKeyID || !strings.Contains(output.String(), "# Using cached credentials for profile: profile") {
		t.Errorf("GetProcessCredentials() = (%q, output=%q), want shared cache hit", second.AccessKeyID, output.String())
	}
}

func TestGetProcessCredentialsErrors(t *testing.T) {
	tests := []struct {
		name        string
		configure   func(*processCredentialDependencies)
		wantMessage string
	}{
		{
			name: "source profile",
			configure: func(dependencies *processCredentialDependencies) {
				dependencies.resolveSourceProfile = func(*config.ProfileConfig, *ini.File, bool) (*config.ProfileConfig, error) {
					return nil, errors.New("source failure")
				}
			},
			wantMessage: "source failure",
		},
		{
			name: "cache initialization",
			configure: func(dependencies *processCredentialDependencies) {
				dependencies.resolveSourceProfile = func(profile *config.ProfileConfig, _ *ini.File, _ bool) (*config.ProfileConfig, error) {
					return profile, nil
				}
				dependencies.getenv = func(string) string { return "" }
				dependencies.newCache = func(time.Duration) (processCredentialCache, error) { return nil, errors.New("cache failure") }
			},
			wantMessage: "initialize credential cache: cache failure",
		},
		{
			name: "cache operation",
			configure: func(dependencies *processCredentialDependencies) {
				dependencies.resolveSourceProfile = func(profile *config.ProfileConfig, _ *ini.File, _ bool) (*config.ProfileConfig, error) {
					return profile, nil
				}
				dependencies.getenv = func(string) string { return "" }
				dependencies.newCache = func(time.Duration) (processCredentialCache, error) {
					return &testProcessCredentialCache{err: errors.New("operation failure")}, nil
				}
			},
			wantMessage: "operation failure",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dependencies := processTestDependencies(t)
			test.configure(&dependencies)
			_, err := getProcessCredentials(t.Context(), ProcessRequestOptions{RequestOptions: RequestOptions{
				ProfileName:     "profile",
				ProfileConfig:   processTestProfile(),
				SessionDuration: time.Hour,
				Output:          &bytes.Buffer{},
			}}, dependencies)
			if err == nil || !strings.Contains(err.Error(), test.wantMessage) {
				t.Errorf("getProcessCredentials() error = %v, want %q", err, test.wantMessage)
			}
		})
	}
}

func processTestDependencies(t *testing.T) processCredentialDependencies {
	t.Helper()
	return processCredentialDependencies{
		resolveSourceProfile: func(*config.ProfileConfig, *ini.File, bool) (*config.ProfileConfig, error) {
			t.Fatal("unexpected resolveSourceProfile() call")
			return nil, nil
		},
		getenv: func(string) string {
			t.Fatal("unexpected getenv() call")
			return ""
		},
		newCache: func(time.Duration) (processCredentialCache, error) {
			t.Fatal("unexpected newCache() call")
			return nil, nil
		},
		getCredentials: func(context.Context, RequestOptions) (*config.AssumeRoleResult, error) {
			t.Fatal("unexpected getCredentials() call")
			return nil, nil
		},
	}
}

func processTestProfile() *config.ProfileConfig {
	return &config.ProfileConfig{
		EndpointURL:           "https://storage.example.com",
		RadosGWOIDCProvider:   "https://idp.example.com/realms/test",
		RadosGWOIDCClientID:   "client",
		RadosGWOIDCAuthType:   "device",
		RadosGWOIDCScope:      "openid",
		RadosGWOIDCPKCEMethod: "S256",
		RadosGWSSLVerify:      "true",
		RoleArn:               "arn:role",
		RoleSessionName:       "session",
	}
}

func processTestResult() *config.AssumeRoleResult {
	return &config.AssumeRoleResult{
		AccessKeyID:     "access-key",
		SecretAccessKey: "secret-key",
		SessionToken:    "session-token",
		Expiration:      "2030-01-01T01:00:00Z",
		ProfileName:     "profile",
		EndpointURL:     "https://storage.example.com",
	}
}

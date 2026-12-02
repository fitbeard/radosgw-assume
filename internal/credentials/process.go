package credentials

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/config"
	"github.com/fitbeard/radosgw-assume/internal/credentialcache"

	"gopkg.in/ini.v1"
)

type processCredentialCache interface {
	GetOrRetrieve(context.Context, string, func() (*config.AssumeRoleResult, error)) (*config.AssumeRoleResult, bool, error)
}

type processCredentialDependencies struct {
	resolveSourceProfile func(*config.ProfileConfig, *ini.File, bool) (*config.ProfileConfig, error)
	getenv               func(string) string
	readTokenFile        func(string) (string, error)
	newCache             func(time.Duration) (processCredentialCache, error)
	getCredentials       func(context.Context, RequestOptions) (*config.AssumeRoleResult, error)
}

func newProcessCredentialDependencies() processCredentialDependencies {
	return processCredentialDependencies{
		resolveSourceProfile: config.ResolveSourceProfile,
		getenv:               os.Getenv,
		readTokenFile:        readOIDCTokenFile,
		newCache: func(sessionDuration time.Duration) (processCredentialCache, error) {
			return credentialcache.New(sessionDuration)
		},
		getCredentials: GetCredentials,
	}
}

// GetCachedCredentials obtains RadosGW credentials, reusing securely cached
// STS credentials unless caching is disabled.
func GetCachedCredentials(ctx context.Context, options CachedRequestOptions) (*config.AssumeRoleResult, error) {
	result, _, err := getCachedCredentials(ctx, options, newProcessCredentialDependencies())
	return result, err
}

// GetProcessCredentials obtains credentials for the AWS process provider,
// reusing securely cached STS credentials unless caching is disabled.
func GetProcessCredentials(ctx context.Context, options ProcessRequestOptions) (*config.AssumeRoleResult, error) {
	return getProcessCredentials(ctx, options, newProcessCredentialDependencies())
}

func getProcessCredentials(ctx context.Context, options ProcessRequestOptions, dependencies processCredentialDependencies) (*config.AssumeRoleResult, error) {
	output := options.Output
	if output == nil {
		output = os.Stderr
	}
	options.Output = output

	result, cacheHit, err := getCachedCredentials(ctx, CachedRequestOptions{
		RequestOptions: options.RequestOptions,
		NoCache:        options.NoCache,
	}, dependencies)
	if err != nil {
		return nil, err
	}
	if !cacheHit {
		reportProcessEndpoint(output, options.Verbose, result)
	}
	return result, nil
}

func getCachedCredentials(ctx context.Context, options CachedRequestOptions, dependencies processCredentialDependencies) (*config.AssumeRoleResult, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	output := options.Output
	if output == nil {
		output = os.Stderr
	}
	options.Output = output

	retrieved := false
	retrieve := func() (*config.AssumeRoleResult, error) {
		retrieved = true
		return dependencies.getCredentials(ctx, options.RequestOptions)
	}
	if options.NoCache {
		result, err := retrieve()
		return result, false, err
	}

	effectiveConfig, err := dependencies.resolveSourceProfile(options.ProfileConfig, options.AWSConfig, false)
	if err != nil {
		return nil, false, err
	}
	normalizedConfig, err := effectiveConfig.Normalize()
	if err != nil {
		return nil, false, err
	}
	sessionDuration, err := resolveSessionDuration(options.SessionDuration, normalizedConfig)
	if err != nil {
		return nil, false, fmt.Errorf("profile '%s': %w", options.ProfileName, err)
	}
	options.SessionDuration = sessionDuration

	oidcToken := ""
	if normalizedConfig.RadosGWOIDCAuthType == config.AuthTypeToken {
		tokenSource, err := resolveOIDCToken(normalizedConfig.EffectiveTokenFile(), dependencies.getenv, dependencies.readTokenFile)
		if err != nil {
			return nil, false, err
		}
		oidcToken = tokenSource.token
	}
	cacheKey, err := credentialcache.Key(options.ProfileName, normalizedConfig, sessionDuration, oidcToken)
	if err != nil {
		return nil, false, err
	}
	cache, err := dependencies.newCache(sessionDuration)
	if err != nil {
		if options.FallbackOnError {
			verbosef(output, options.Verbose, "# Warning: credential cache unavailable (%v); continuing without cache\n", err)
			result, retrieveErr := retrieve()
			return result, false, retrieveErr
		}
		return nil, false, fmt.Errorf("initialize credential cache: %w", err)
	}

	result, cacheHit, err := cache.GetOrRetrieve(ctx, cacheKey, retrieve)
	if err != nil {
		if !retrieved && options.FallbackOnError && ctx.Err() == nil {
			verbosef(output, options.Verbose, "# Warning: credential cache unavailable (%v); continuing without cache\n", err)
			result, retrieveErr := retrieve()
			return result, false, retrieveErr
		}
		return nil, false, err
	}
	if cacheHit {
		verbosef(output, options.Verbose, "# Using cached credentials for profile: %s\n", options.ProfileName)
	}
	return result, cacheHit, nil
}

func reportProcessEndpoint(output io.Writer, verboseMode bool, result *config.AssumeRoleResult) {
	if result == nil || result.EndpointURL == "" {
		return
	}
	verbosef(output, verboseMode, "# Configure the AWS consumer endpoint separately: %s\n", result.EndpointURL)
}

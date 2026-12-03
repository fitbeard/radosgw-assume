package main

import (
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/config"
	"github.com/fitbeard/radosgw-assume/internal/credentialcache"
	"github.com/fitbeard/radosgw-assume/internal/ui"

	"gopkg.in/ini.v1"
)

func buildProfileOptions(
	profiles []string,
	awsConfig *ini.File,
	includeCache bool,
	inspectCache func() (credentialcache.Summary, error),
) []ui.ProfileOption {
	cacheTTLByProfile := make(map[string]time.Duration)
	if includeCache && inspectCache != nil {
		if summary, err := inspectCache(); err == nil {
			for _, entry := range summary.Entries {
				if entry.ProfileName == "" || entry.Expired || entry.Remaining <= 0 {
					continue
				}
				if entry.Remaining > cacheTTLByProfile[entry.ProfileName] {
					cacheTTLByProfile[entry.ProfileName] = entry.Remaining
				}
			}
		}
	}

	options := make([]ui.ProfileOption, len(profiles))
	for i, name := range profiles {
		opt := ui.ProfileOption{
			Name:           name,
			CacheRemaining: cacheTTLByProfile[name],
		}
		if awsConfig != nil {
			populateProfileOptionMetadata(&opt, awsConfig)
		}
		options[i] = opt
	}
	return options
}

func populateProfileOptionMetadata(opt *ui.ProfileOption, awsConfig *ini.File) {
	profileCfg, err := config.GetProfileConfig(opt.Name, awsConfig)
	if err != nil {
		return
	}
	opt.RoleName = extractRoleName(profileCfg.RoleArn)

	resolved := profileCfg
	if profileCfg.SourceProfile != "" {
		if inherited, resolveErr := config.ResolveSourceProfileWithOutput(profileCfg, awsConfig, false, io.Discard); resolveErr == nil {
			resolved = inherited
		}
	}
	if normalized, normErr := resolved.Normalize(); normErr == nil {
		resolved = normalized
	}

	opt.AuthType = string(resolved.RadosGWOIDCAuthType)
	opt.EndpointHost = extractEndpointHost(resolved.EndpointURL)
}

func extractEndpointHost(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return ""
	}
	parsed, err := url.Parse(rawURL)
	if err == nil && parsed.Host != "" {
		return parsed.Host
	}
	return rawURL
}

func extractRoleName(roleARN string) string {
	roleARN = strings.TrimSpace(roleARN)
	if roleARN == "" {
		return ""
	}
	if _, name, ok := strings.Cut(roleARN, ":role/"); ok && name != "" {
		return name
	}
	if idx := strings.LastIndex(roleARN, "/"); idx >= 0 && idx+1 < len(roleARN) {
		return roleARN[idx+1:]
	}
	return roleARN
}

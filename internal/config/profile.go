package config

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/ini.v1"
)

// GetRadosGWProfiles returns a sorted list of assumable RadosGW profiles.
func GetRadosGWProfiles(awsConfig *ini.File) []string {
	var profiles []string

	for _, section := range awsConfig.Sections() {
		profileName, ok := profileSectionName(section.Name())
		if !ok {
			continue
		}

		// Every assumable profile must define the role_arn it assumes.
		if !section.HasKey("role_arn") || strings.TrimSpace(section.Key("role_arn").String()) == "" {
			continue
		}

		// Direct profiles define endpoint_url locally without inheriting from a source_profile.
		if !section.HasKey("source_profile") {
			if section.HasKey("endpoint_url") && strings.TrimSpace(section.Key("endpoint_url").String()) != "" {
				profiles = append(profiles, profileName)
			}
			continue
		}

		profileConfig := &ProfileConfig{}
		if err := section.MapTo(profileConfig); err != nil {
			continue
		}
		if profileConfig.SourceProfile == "" {
			if profileConfig.EndpointURL != "" {
				profiles = append(profiles, profileName)
			}
			continue
		}
		resolvedConfig, err := ResolveSourceProfile(profileConfig, awsConfig, false)
		if err != nil {
			continue
		}
		if resolvedConfig.EndpointURL != "" {
			profiles = append(profiles, profileName)
		}
	}

	slices.Sort(profiles)
	return profiles
}

func profileSectionName(sectionName string) (string, bool) {
	if sectionName == "default" {
		return "default", true
	}
	if profileName, found := strings.CutPrefix(sectionName, "profile "); found && profileName != "" {
		return profileName, true
	}
	return "", false
}

// GetProfileConfig retrieves configuration for a specific profile
func GetProfileConfig(profileName string, awsConfig *ini.File) (*ProfileConfig, error) {
	var configSection string

	if profileName == "default" {
		configSection = "default"
	} else {
		configSection = "profile " + profileName
	}

	profileConfig := &ProfileConfig{}

	// Load from config file
	if sec, err := awsConfig.GetSection(configSection); err == nil {
		err = sec.MapTo(profileConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to parse profile config: %w", err)
		}
		if err := profileConfig.ValidateValues(); err != nil {
			return nil, fmt.Errorf("profile '%s': %w", profileName, err)
		}
	} else {
		availableProfiles := GetRadosGWProfiles(awsConfig)
		if len(availableProfiles) == 0 {
			return nil, fmt.Errorf("profile '%s' not found. No RadosGW profiles configured in ~/.aws/config", profileName)
		}
		return nil, fmt.Errorf("profile '%s' not found. Available RadosGW profiles: %s", profileName, strings.Join(availableProfiles, ", "))
	}

	return profileConfig, nil
}

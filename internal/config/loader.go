package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/ini.v1"
)

type configLoadDependencies struct {
	getenv      func(string) string
	userHomeDir func() (string, error)
	loadINIFile func(string) (*ini.File, error)
}

func newConfigLoadDependencies() configLoadDependencies {
	return configLoadDependencies{
		getenv:      os.Getenv,
		userHomeDir: os.UserHomeDir,
		loadINIFile: func(path string) (*ini.File, error) { return ini.Load(path) },
	}
}

// LoadAWSConfig loads the AWS configuration file from AWS_CONFIG_FILE when set,
// falling back to ~/.aws/config.
func LoadAWSConfig() (*ini.File, error) {
	return loadAWSConfig(newConfigLoadDependencies())
}

// LoadAWSConfigFromPath loads the AWS configuration file from an explicit path.
// Unlike LoadAWSConfig, a missing file returns an error.
func LoadAWSConfigFromPath(path string) (*ini.File, error) {
	return loadAWSConfigFromPath(path, newConfigLoadDependencies())
}

func loadAWSConfig(dependencies configLoadDependencies) (*ini.File, error) {
	configPath := dependencies.getenv("AWS_CONFIG_FILE")
	if configPath == "" {
		homeDir, err := dependencies.userHomeDir()
		if err != nil {
			return nil, fmt.Errorf("could not find home directory: %w", err)
		}
		configPath = filepath.Join(homeDir, ".aws", "config")
	}

	config, err := dependencies.loadINIFile(configPath)
	if err == nil {
		return config, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return ini.Empty(), nil
	}

	return nil, fmt.Errorf("failed to load AWS config: %w", err)
}

func loadAWSConfigFromPath(path string, dependencies configLoadDependencies) (*ini.File, error) {
	if path == "" {
		return nil, fmt.Errorf("AWS config file path cannot be empty")
	}

	config, err := dependencies.loadINIFile(path)
	if err == nil {
		return config, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("AWS config file not found: %w", err)
	}

	return nil, fmt.Errorf("failed to load AWS config: %w", err)
}

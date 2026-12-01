package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/ini.v1"
)

func TestLoadAWSConfig(t *testing.T) {
	t.Run("loads config from home directory", func(t *testing.T) {
		homeDirectory := t.TempDir()
		writeTestAWSConfig(t, homeDirectory, `[profile test-profile]
endpoint_url = https://test.example.com
radosgw_oidc_provider = https://oidc.example.com
`)

		config, err := loadAWSConfig(testConfigLoadDependencies(homeDirectory))
		if err != nil {
			t.Fatalf("loadAWSConfig() error = %v", err)
		}
		section, err := config.GetSection("profile test-profile")
		if err != nil {
			t.Fatalf("loaded config does not contain test profile: %v", err)
		}
		if got := section.Key("endpoint_url").String(); got != "https://test.example.com" {
			t.Errorf("endpoint_url = %q, want https://test.example.com", got)
		}
	})

	t.Run("missing config returns empty config", func(t *testing.T) {
		config, err := loadAWSConfig(testConfigLoadDependencies(t.TempDir()))
		if err != nil {
			t.Fatalf("loadAWSConfig() error = %v", err)
		}
		if config == nil {
			t.Fatal("loadAWSConfig() returned nil config")
		}
		if profiles := GetRadosGWProfiles(config); len(profiles) != 0 {
			t.Errorf("profiles = %v, want empty", profiles)
		}
	})

	for _, test := range []struct {
		name    string
		content string
	}{
		{name: "unclosed section", content: "[profile broken"},
		{name: "prefixed section", content: "i[profile system-prd]"},
	} {
		t.Run(test.name+" returns error", func(t *testing.T) {
			homeDirectory := t.TempDir()
			writeTestAWSConfig(t, homeDirectory, test.content)

			_, err := loadAWSConfig(testConfigLoadDependencies(homeDirectory))
			if err == nil || !strings.Contains(err.Error(), "failed to load AWS config") {
				t.Errorf("loadAWSConfig() error = %v, want malformed config error", err)
			}
		})
	}

	t.Run("home lookup failure returns error", func(t *testing.T) {
		dependencies := testConfigLoadDependencies("")
		dependencies.userHomeDir = func() (string, error) {
			return "", errors.New("home lookup failed")
		}

		_, err := loadAWSConfig(dependencies)
		if err == nil || !strings.Contains(err.Error(), "could not find home directory") {
			t.Errorf("loadAWSConfig() error = %v, want home lookup error", err)
		}
	})

	t.Run("filesystem failure is not treated as missing", func(t *testing.T) {
		homeDirectory := t.TempDir()
		dependencies := testConfigLoadDependencies(homeDirectory)
		var loadedPath string
		dependencies.loadINIFile = func(path string) (*ini.File, error) {
			loadedPath = path
			return nil, os.ErrPermission
		}

		_, err := loadAWSConfig(dependencies)
		if err == nil || !errors.Is(err, os.ErrPermission) {
			t.Errorf("loadAWSConfig() error = %v, want permission error", err)
		}
		wantPath := filepath.Join(homeDirectory, ".aws", "config")
		if loadedPath != wantPath {
			t.Errorf("loaded path = %q, want %q", loadedPath, wantPath)
		}
	})

	t.Run("public loader uses home directory", func(t *testing.T) {
		homeDirectory := t.TempDir()
		t.Setenv("AWS_CONFIG_FILE", "")
		t.Setenv("HOME", homeDirectory)
		config, err := LoadAWSConfig()
		if err != nil {
			t.Fatalf("LoadAWSConfig() error = %v", err)
		}
		if config == nil {
			t.Fatal("LoadAWSConfig() returned nil config")
		}
	})

	t.Run("uses AWS_CONFIG_FILE over home directory", func(t *testing.T) {
		customPath := filepath.Join(t.TempDir(), "custom-aws-config")
		if err := os.WriteFile(customPath, []byte("[profile env-file]\nendpoint_url = https://env-file.example.com\n"), 0o600); err != nil {
			t.Fatalf("write custom config: %v", err)
		}
		dependencies := testConfigLoadDependencies("")
		dependencies.getenv = func(key string) string {
			if key == "AWS_CONFIG_FILE" {
				return customPath
			}
			return ""
		}
		dependencies.userHomeDir = func() (string, error) {
			t.Fatal("userHomeDir() must not be called when AWS_CONFIG_FILE is set")
			return "", nil
		}

		loaded, err := loadAWSConfig(dependencies)
		if err != nil {
			t.Fatalf("loadAWSConfig() error = %v", err)
		}
		section, err := loaded.GetSection("profile env-file")
		if err != nil {
			t.Fatalf("missing profile from AWS_CONFIG_FILE: %v", err)
		}
		if got := section.Key("endpoint_url").String(); got != "https://env-file.example.com" {
			t.Errorf("endpoint_url = %q, want https://env-file.example.com", got)
		}
	})

	t.Run("public loader respects AWS_CONFIG_FILE", func(t *testing.T) {
		customPath := filepath.Join(t.TempDir(), "aws.ini")
		if err := os.WriteFile(customPath, []byte("[profile custom]\nendpoint_url = https://custom.example.com\n"), 0o600); err != nil {
			t.Fatalf("write custom config: %v", err)
		}
		t.Setenv("AWS_CONFIG_FILE", customPath)

		loaded, err := LoadAWSConfig()
		if err != nil {
			t.Fatalf("LoadAWSConfig() error = %v", err)
		}
		if _, err := loaded.GetSection("profile custom"); err != nil {
			t.Errorf("LoadAWSConfig() did not load profile from AWS_CONFIG_FILE: %v", err)
		}
	})
}

func TestLoadAWSConfigFromPath(t *testing.T) {
	t.Run("loads explicit config file", func(t *testing.T) {
		customPath := filepath.Join(t.TempDir(), "explicit.ini")
		if err := os.WriteFile(customPath, []byte("[profile explicit]\nendpoint_url = https://explicit.example.com\n"), 0o600); err != nil {
			t.Fatalf("write explicit config: %v", err)
		}

		loaded, err := LoadAWSConfigFromPath(customPath)
		if err != nil {
			t.Fatalf("LoadAWSConfigFromPath() error = %v", err)
		}
		section, err := loaded.GetSection("profile explicit")
		if err != nil {
			t.Fatalf("missing profile from explicit config: %v", err)
		}
		if got := section.Key("endpoint_url").String(); got != "https://explicit.example.com" {
			t.Errorf("endpoint_url = %q, want https://explicit.example.com", got)
		}
	})

	t.Run("missing explicit file returns error", func(t *testing.T) {
		missingPath := filepath.Join(t.TempDir(), "does-not-exist.ini")
		_, err := LoadAWSConfigFromPath(missingPath)
		if err == nil || !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "AWS config file not found") {
			t.Errorf("LoadAWSConfigFromPath() error = %v, want not found error", err)
		}
	})

	t.Run("empty path returns error", func(t *testing.T) {
		_, err := LoadAWSConfigFromPath("")
		if err == nil || !strings.Contains(err.Error(), "path cannot be empty") {
			t.Errorf("LoadAWSConfigFromPath(\"\") error = %v, want empty path error", err)
		}
	})
}

func testConfigLoadDependencies(homeDirectory string) configLoadDependencies {
	dependencies := newConfigLoadDependencies()
	dependencies.getenv = func(string) string { return "" }
	dependencies.userHomeDir = func() (string, error) { return homeDirectory, nil }
	return dependencies
}

func writeTestAWSConfig(t *testing.T, homeDirectory, content string) {
	t.Helper()
	configDirectory := filepath.Join(homeDirectory, ".aws")
	if err := os.MkdirAll(configDirectory, 0o700); err != nil {
		t.Fatalf("create test AWS config directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(configDirectory, "config"), []byte(content), 0o600); err != nil {
		t.Fatalf("write test AWS config: %v", err)
	}
}

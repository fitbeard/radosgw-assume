package ui

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

const (
	profileSelectorMaxVisibleOptions = 10
	profileSelectorChromeHeight      = 2
)

// ErrSelectionCancelled indicates that the interactive selector was dismissed.
var ErrSelectionCancelled = errors.New("profile selection cancelled")

// ProfileOption represents a selectable RadosGW profile along with optional
// non-secret metadata displayed alongside the profile name.
type ProfileOption struct {
	Name           string
	AuthType       string
	EndpointHost   string
	RoleName       string
	CacheRemaining time.Duration
}

// SelectProfileInteractively shows an interactive profile selector for plain
// profile names.
func SelectProfileInteractively(profiles []string) (string, error) {
	options := make([]ProfileOption, len(profiles))
	for i, name := range profiles {
		options[i] = ProfileOption{Name: name}
	}
	return SelectProfileOptionInteractively(options)
}

// SelectProfileOptionInteractively shows an interactive profile selector with
// aligned non-secret metadata and returns the selected plain profile name.
func SelectProfileOptionInteractively(options []ProfileOption) (string, error) {
	if len(options) == 0 {
		return "", fmt.Errorf("no profiles found in ~/.aws/config")
	}

	keyMap := newProfileSelectorKeyMap()
	var result string
	selector := huh.NewSelect[string]().
		Title("Please select the profile you would like to assume:").
		Description("Press / to filter, Esc or Ctrl+C to cancel.").
		Options(buildProfileSelectOptions(options)...).
		Value(&result).
		Height(profileSelectorHeight(len(options)))

	err := huh.NewForm(huh.NewGroup(selector)).
		WithKeyMap(keyMap).
		WithTheme(huh.ThemeFunc(profileSelectorTheme)).
		WithOutput(os.Stderr).
		Run()
	if err != nil {
		return "", normalizeSelectionError(err)
	}

	return result, nil
}

func buildProfileSelectOptions(options []ProfileOption) []huh.Option[string] {
	var nameWidth, authWidth, hostWidth, roleWidth int
	for _, opt := range options {
		nameWidth = max(nameWidth, utf8.RuneCountInString(opt.Name))
		authWidth = max(authWidth, utf8.RuneCountInString(opt.AuthType))
		hostWidth = max(hostWidth, utf8.RuneCountInString(opt.EndpointHost))
		roleWidth = max(roleWidth, utf8.RuneCountInString(opt.RoleName))
	}

	items := make([]huh.Option[string], len(options))
	for i, opt := range options {
		label := formatProfileOptionLabel(opt, nameWidth, authWidth, hostWidth, roleWidth)
		items[i] = huh.NewOption(label, opt.Name)
	}
	return items
}

func formatProfileOptionLabel(opt ProfileOption, nameWidth, authWidth, hostWidth, roleWidth int) string {
	hasMetadata := authWidth > 0 || hostWidth > 0 || roleWidth > 0 || opt.CacheRemaining > 0
	if !hasMetadata {
		return opt.Name
	}

	var b strings.Builder
	b.WriteString(padRight(opt.Name, nameWidth))
	if authWidth > 0 {
		b.WriteString("  ")
		b.WriteString(padRight(opt.AuthType, authWidth))
	}
	if hostWidth > 0 {
		b.WriteString("  ")
		b.WriteString(padRight(opt.EndpointHost, hostWidth))
	}
	if roleWidth > 0 {
		b.WriteString("  ")
		b.WriteString(padRight(opt.RoleName, roleWidth))
	}
	if opt.CacheRemaining > 0 {
		b.WriteString("  [cached ")
		b.WriteString(formatShortCacheTTL(opt.CacheRemaining))
		b.WriteString("]")
	}
	return strings.TrimRight(b.String(), " ")
}

func padRight(value string, width int) string {
	n := utf8.RuneCountInString(value)
	if n >= width {
		return value
	}
	return value + strings.Repeat(" ", width-n)
}

func formatShortCacheTTL(remaining time.Duration) string {
	if remaining < time.Minute {
		return "<1m"
	}
	totalMinutes := int(remaining / time.Minute)
	hours := totalMinutes / 60
	minutes := totalMinutes % 60
	if hours > 0 && minutes > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dm", minutes)
}

func profileSelectorHeight(profileCount int) int {
	visibleOptions := min(profileCount, profileSelectorMaxVisibleOptions)
	return visibleOptions + profileSelectorChromeHeight
}

func profileSelectorTheme(isDark bool) *huh.Styles {
	styles := huh.ThemeCharm(isDark)
	cyan := lipgloss.Color("6")
	normal := lipgloss.Color("7")
	muted := lipgloss.Color("8")

	styles.Focused.Title = styles.Focused.Title.Foreground(normal).Bold(false)
	styles.Focused.Description = styles.Focused.Description.Foreground(muted)
	styles.Focused.SelectSelector = styles.Focused.SelectSelector.Foreground(cyan)
	styles.Focused.SelectedOption = styles.Focused.SelectedOption.Foreground(cyan).Bold(true)
	styles.Focused.UnselectedOption = styles.Focused.UnselectedOption.Foreground(normal)
	styles.Focused.TextInput.Cursor = styles.Focused.TextInput.Cursor.Foreground(cyan)
	styles.Focused.TextInput.Prompt = styles.Focused.TextInput.Prompt.Foreground(cyan)
	styles.Focused.TextInput.Text = styles.Focused.TextInput.Text.Foreground(normal)

	styles.Group.Title = styles.Focused.Title
	styles.Group.Description = styles.Focused.Description
	return styles
}

func newProfileSelectorKeyMap() *huh.KeyMap {
	keyMap := huh.NewDefaultKeyMap()
	keyMap.Quit.SetKeys("ctrl+c", "esc")
	keyMap.Quit.SetHelp("esc/ctrl+c", "cancel")
	return keyMap
}

func normalizeSelectionError(err error) error {
	if errors.Is(err, huh.ErrUserAborted) {
		return ErrSelectionCancelled
	}
	return err
}

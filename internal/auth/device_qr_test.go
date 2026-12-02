package auth

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRenderQRCodeLines(t *testing.T) {
	t.Run("plain half-block output has consistent width and quiet zone", func(t *testing.T) {
		lines, err := renderQRCodeLines("https://oidc.example.com/device?user_code=ABCD-EFGH", false)
		if err != nil {
			t.Fatalf("renderQRCodeLines() error = %v", err)
		}
		if len(lines) < 10 {
			t.Fatalf("len(lines) = %d, want compact multi-row QR code", len(lines))
		}

		width := utf8.RuneCountInString(lines[0])
		if width < 21+2*qrQuietZone {
			t.Fatalf("width = %d, want at least %d", width, 21+2*qrQuietZone)
		}

		// Top row encodes two quiet-zone rows so every cell must be light (space).
		if strings.Trim(lines[0], " ") != "" {
			t.Errorf("top quiet-zone row %q contains dark modules", lines[0])
		}
		// Bottom row is also entirely quiet-zone padding.
		if strings.Trim(lines[len(lines)-1], " ") != "" {
			t.Errorf("bottom quiet-zone row %q contains dark modules", lines[len(lines)-1])
		}

		hasDarkModule := false
		for i, line := range lines {
			if gotWidth := utf8.RuneCountInString(line); gotWidth != width {
				t.Errorf("line %d width = %d, want %d", i, gotWidth, width)
			}
			if !strings.HasPrefix(line, "  ") || !strings.HasSuffix(line, "  ") {
				t.Errorf("line %d missing 2-column quiet zone: %q", i, line)
			}
			for _, r := range line {
				switch r {
				case qrBlockBoth, qrBlockTop, qrBlockBottom:
					hasDarkModule = true
				case qrBlockNone:
				default:
					t.Errorf("line %d contains unexpected rune %q", i, r)
				}
			}
		}
		if !hasDarkModule {
			t.Error("rendered QR code contains no dark modules")
		}
	})

	t.Run("color mode wraps every line in ANSI black-on-white", func(t *testing.T) {
		lines, err := renderQRCodeLines("https://oidc.example.com/device", true)
		if err != nil {
			t.Fatalf("renderQRCodeLines() error = %v", err)
		}
		for i, line := range lines {
			if !strings.HasPrefix(line, qrColorPrefix) || !strings.HasSuffix(line, qrColorReset) {
				t.Errorf("line %d missing ANSI black-on-white wrapper: %q", i, line)
			}
		}
	})

	t.Run("rejects empty or oversized payload", func(t *testing.T) {
		if _, err := renderQRCodeLines("", false); err == nil {
			t.Error("renderQRCodeLines(\"\") expected error")
		}
		if _, err := renderQRCodeLines(strings.Repeat("a", qrMaxInputLength+1), false); err == nil {
			t.Error("renderQRCodeLines(oversized) expected error")
		}
	})
}

func TestPrintDeviceAuthenticationInstructionsQR(t *testing.T) {
	response := DeviceAuthResponse{
		VerificationURI:         "https://oidc.example.com/device",
		VerificationURIComplete: "https://oidc.example.com/device?user_code=TEST-CODE",
		UserCode:                "TEST-CODE",
		ExpiresIn:               600,
	}

	t.Run("disabled by default keeps clickable URLs only", func(t *testing.T) {
		var stderr bytes.Buffer
		printDeviceAuthenticationInstructions(&stderr, response, false)

		output := stderr.String()
		if !strings.Contains(output, response.VerificationURIComplete) {
			t.Errorf("output missing verification_uri_complete:\n%s", output)
		}
		if strings.Contains(output, "Or scan this QR code:") || strings.ContainsRune(output, qrBlockBoth) {
			t.Errorf("output unexpectedly included QR code when disabled:\n%s", output)
		}
	})

	t.Run("opt-in prints shell-commented QR code with URLs", func(t *testing.T) {
		t.Setenv("NO_COLOR", "")
		var stderr bytes.Buffer
		printDeviceAuthenticationInstructions(&stderr, response, true)

		output := stderr.String()
		if !strings.Contains(output, response.VerificationURIComplete) {
			t.Errorf("output missing clickable URL:\n%s", output)
		}
		if !strings.Contains(output, "# 📱 Or scan this QR code:") {
			t.Errorf("output missing QR header:\n%s", output)
		}
		if !strings.Contains(output, qrColorPrefix) {
			t.Errorf("output missing ANSI color wrapper when NO_COLOR is unset")
		}
		for _, line := range strings.Split(strings.TrimSuffix(output, "\n"), "\n") {
			if !strings.HasPrefix(line, "#") {
				t.Errorf("line is not shell-comment prefixed: %q", line)
			}
		}
	})

	t.Run("falls back to verification_uri when verification_uri_complete is empty", func(t *testing.T) {
		t.Setenv("NO_COLOR", "1")
		noComplete := response
		noComplete.VerificationURIComplete = ""

		var stderr bytes.Buffer
		printDeviceAuthenticationInstructions(&stderr, noComplete, true)

		output := stderr.String()
		if !strings.Contains(output, "# 📱 Or scan this QR code:") {
			t.Errorf("output missing QR header when falling back to verification_uri:\n%s", output)
		}
		if strings.Contains(output, qrColorPrefix) {
			t.Errorf("output should omit ANSI escape codes when NO_COLOR is set")
		}
		if !strings.ContainsRune(output, qrBlockBoth) {
			t.Errorf("output missing QR block runes:\n%s", output)
		}
	})
}

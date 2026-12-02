package auth

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/fitbeard/radosgw-assume/pkg/duration"
)

func printDeviceAuthenticationInstructions(stderr io.Writer, response DeviceAuthResponse, showQR bool) {
	_, _ = fmt.Fprintln(stderr, "#")
	_, _ = fmt.Fprintln(stderr, "# 🔐 AUTHENTICATION REQUIRED")
	_, _ = fmt.Fprintln(stderr, "#")
	_, _ = fmt.Fprintln(stderr, "# Please authenticate using your browser:")
	_, _ = fmt.Fprintln(stderr, "#")
	_, _ = fmt.Fprintf(stderr, "# 1. Open this URL: %s\n", response.VerificationURI)
	_, _ = fmt.Fprintf(stderr, "# 2. Enter this code: %s\n", response.UserCode)
	if response.VerificationURIComplete != "" {
		_, _ = fmt.Fprintln(stderr, "#")
		_, _ = fmt.Fprintf(stderr, "#    OR use this direct link: %s\n", response.VerificationURIComplete)
	}
	if showQR {
		qrTarget := response.VerificationURIComplete
		if qrTarget == "" {
			qrTarget = response.VerificationURI
		}
		if lines, err := renderQRCodeLines(qrTarget, os.Getenv("NO_COLOR") == ""); err == nil {
			_, _ = fmt.Fprintln(stderr, "#")
			_, _ = fmt.Fprintln(stderr, "# 📱 Or scan this QR code:")
			_, _ = fmt.Fprintln(stderr, "#")
			for _, line := range lines {
				_, _ = fmt.Fprintf(stderr, "#   %s\n", line)
			}
		}
	}
	_, _ = fmt.Fprintln(stderr, "#")
	lifetime := time.Duration(response.ExpiresIn) * time.Second
	_, _ = fmt.Fprintf(stderr, "# ⏰ You have %d seconds (%s) to complete authentication\n", response.ExpiresIn, duration.Format(lifetime))
	_, _ = fmt.Fprintln(stderr, "#")
	_, _ = fmt.Fprintln(stderr, "# Waiting for authentication...")
}

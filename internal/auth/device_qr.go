package auth

import (
	"fmt"
	"strings"

	"rsc.io/qr"
)

const (
	qrQuietZone      = 2
	qrColorPrefix    = "\x1b[30;107m"
	qrColorReset     = "\x1b[0m"
	qrBlockBoth      = '█'
	qrBlockTop       = '▀'
	qrBlockBottom    = '▄'
	qrBlockNone      = ' '
	qrMaxInputLength = 2048
)

// renderQRCodeLines encodes text as a compact UTF-8 half-block QR code.
// Each returned line represents two vertical QR module rows using Unicode
// block elements, with a quiet zone around all four edges.
// When useColor is true, lines are wrapped in black-on-bright-white ANSI
// escape sequences so the QR code remains high-contrast on both dark and light
// terminal themes.
func renderQRCodeLines(text string, useColor bool) ([]string, error) {
	if text == "" {
		return nil, fmt.Errorf("cannot encode empty QR code payload")
	}
	if len(text) > qrMaxInputLength {
		return nil, fmt.Errorf("QR code payload length %d exceeds maximum %d", len(text), qrMaxInputLength)
	}

	code, err := qr.Encode(text, qr.L)
	if err != nil {
		return nil, fmt.Errorf("encode QR code: %w", err)
	}

	total := code.Size + 2*qrQuietZone
	isDark := func(x, y int) bool {
		mx := x - qrQuietZone
		my := y - qrQuietZone
		if mx < 0 || my < 0 || mx >= code.Size || my >= code.Size {
			return false
		}
		return code.Black(mx, my)
	}

	lines := make([]string, 0, (total+1)/2)
	var row strings.Builder
	for y := 0; y < total; y += 2 {
		row.Reset()
		if useColor {
			row.WriteString(qrColorPrefix)
		}
		for x := 0; x < total; x++ {
			topDark := isDark(x, y)
			bottomDark := isDark(x, y+1)
			switch {
			case topDark && bottomDark:
				row.WriteRune(qrBlockBoth)
			case topDark:
				row.WriteRune(qrBlockTop)
			case bottomDark:
				row.WriteRune(qrBlockBottom)
			default:
				row.WriteRune(qrBlockNone)
			}
		}
		if useColor {
			row.WriteString(qrColorReset)
		}
		lines = append(lines, row.String())
	}

	return lines, nil
}

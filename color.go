package hexcolor

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrInvalidHex = errors.New("invalid hex color")

// FormatRGB returns an ANSI 24-bit foreground sequence.
// Channels outside [0, 255] are supposed to be clamped per README.
func FormatRGB(r, g, b int) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
}

// ParseHex parses a 3-digit #RGB or 6-digit #RRGGBB hex string into RGB components.
func ParseHex(raw string) (int, int, int, error) {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "#")
	if len(s) != 3 && len(s) != 6 {
		return 0, 0, 0, ErrInvalidHex
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0, ErrInvalidHex
	}
	return int((v >> 16) & 0xff), int((v >> 8) & 0xff), int(v & 0xff), nil
}

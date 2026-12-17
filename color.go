package hexcolor

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrInvalidHex = errors.New("invalid hex color")

// FormatRGB returns an ANSI 24-bit foreground sequence.
// Channels outside [0, 255] are clamped into that range.
func FormatRGB(r, g, b int) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", clamp(r), clamp(g), clamp(b))
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

// ParseHex parses a 6-digit #RRGGBB hex string into RGB components.
func ParseHex(raw string) (int, int, int, error) {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "#")
	if len(s) != 6 {
		return 0, 0, 0, ErrInvalidHex
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0, ErrInvalidHex
	}
	return int((v >> 16) & 0xff), int((v >> 8) & 0xff), int(v & 0xff), nil
}

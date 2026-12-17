# hexcolor

Tiny Go helpers for ANSI RGB formatting and hex color parsing.

## Usage

- `FormatRGB(r, g, b)` formats 24-bit ANSI foreground sequences with channels clamped to `[0, 255]`.
- `ParseHex(s)` parses 6-digit `#RRGGBB` and 3-digit `#RGB` hex colors. Shorthand is expanded by doubling each nibble, so `#f0a` becomes `(255, 0, 170)`.

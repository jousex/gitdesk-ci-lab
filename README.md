# hexcolor

Tiny Go helpers for ANSI RGB formatting and hex color parsing.

## Usage

- `FormatRGB(r, g, b)` formats 24-bit ANSI foreground sequences with channels clamped to `[0, 255]`.
- `ParseHex(s)` parses 6-digit `#RRGGBB` hex colors.

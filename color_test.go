package hexcolor

import "testing"

func TestFormatRGBValid(t *testing.T) {
	got := FormatRGB(12, 34, 56)
	want := "\x1b[38;2;12;34;56m"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestParseHexValid(t *testing.T) {
	r, g, b, err := ParseHex("#1a2b3c")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if r != 0x1a || g != 0x2b || b != 0x3c {
		t.Fatalf("got (%d,%d,%d)", r, g, b)
	}
}

func TestParseHexShorthand(t *testing.T) {
	r, g, b, err := ParseHex("#f0a")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if r != 0xff || g != 0x00 || b != 0xaa {
		t.Fatalf("expected (255,0,170), got (%d,%d,%d)", r, g, b)
	}
}

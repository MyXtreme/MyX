package jsstr

import "testing"

func TestLengthsCountUTF16Units(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"abc", 3},
		{"é", 1}, // 2 bytes in Go, 1 unit in JS
		{"😀", 2}, // 4 bytes in Go, 2 units (a surrogate pair) in JS
	}
	for _, tt := range tests {
		if got := Len(tt.in); got != tt.want {
			t.Errorf("Len(%q) = %d, want %d", tt.in, got, tt.want)
		}
		if got := len(From(tt.in)); got != tt.want {
			t.Errorf("len(From(%q)) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestIsSpaceMatchesJS(t *testing.T) {
	for _, c := range []rune{' ', '\t', '\n', '\v', '\f', '\r', 0xa0, 0x2003, 0x3000, 0xfeff} {
		if !IsSpace(uint16(c)) {
			t.Errorf("IsSpace(%U) = false, JS \\s matches it", c)
		}
	}
	// unicode.IsSpace says true for U+0085; JS \s does not.
	for _, c := range []rune{'a', '_', 0x85, 0x200b} {
		if IsSpace(uint16(c)) {
			t.Errorf("IsSpace(%U) = true, JS \\s does not match it", c)
		}
	}
}

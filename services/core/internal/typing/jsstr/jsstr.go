// Package jsstr reproduces the few JavaScript string semantics the typing
// port depends on, so indexes and character tests match the client exactly.
//
// Why this exists: a JS string is a sequence of UTF-16 code units.
// text.length, text[i] and every textIndex in a session count those units.
// A Go string is a sequence of bytes, so len(s) and s[i] count bytes, and
// for "é" or "😀" the two disagree. The port therefore works on String
// (UTF-16 units), never on a raw Go string, whenever it indexes text.
package jsstr

import "unicode/utf16"

// String is a JavaScript string: UTF-16 code units.
type String []uint16

// From converts a Go string (UTF-8) to its JS form.
func From(s string) String { return utf16.Encode([]rune(s)) }

// Go converts back to a Go string. A lone surrogate becomes U+FFFD, as it
// does when Go decodes such a string from JSON.
func (s String) Go() string { return string(utf16.Decode(s)) }

// At is text[i] in JS: one code unit, as a Go string.
func (s String) At(i int) string { return s[i : i+1].Go() }

// Len counts the UTF-16 code units of a Go string: JS "s.length".
func Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// IsSpace reports whether a code unit matches the JS regex class \s.
// Go's unicode.IsSpace is a different set: it includes U+0085 and leaves
// out U+FEFF, so it must not be used where the client used /\s/.
func IsSpace(u uint16) bool {
	switch {
	case u == ' ', u >= '\t' && u <= '\r', u == 0x00a0, u == 0x1680,
		u >= 0x2000 && u <= 0x200a, u == 0x2028, u == 0x2029,
		u == 0x202f, u == 0x205f, u == 0x3000, u == 0xfeff:
		return true
	}
	return false
}

// IsSpaceString is /\s/.test(c) for a one-character string.
func IsSpaceString(c string) bool {
	s := From(c)
	return len(s) == 1 && IsSpace(s[0])
}

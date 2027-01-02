package recording

import "testing"

func TestTypistPosition(t *testing.T) {
	tests := []struct {
		typed     string // "\b" is a backspace
		position  int
		completed bool
	}{
		{"", 0, false},
		{"th", 2, false},
		{"thexx", 3, false},  // extras hang off the word
		{"thexx ", 4, false}, // and its space goes on to the next
		{"the q ", 10, false},
		{"the q\b", 4, false},
		{"the quick fo", 12, false},
		{"the quick foz", 13, true}, // full length counts, right or wrong
	}
	for _, tt := range tests {
		typist := NewTypist("the quick fox")
		for _, char := range tt.typed {
			key := string(char)
			if key == "\b" {
				key = "Backspace"
			}
			typist.Press(key, KeyTime{})
		}
		if typist.Position() != tt.position || typist.Completed() != tt.completed {
			t.Errorf("%q: at %d, completed %v; want %d, %v",
				tt.typed, typist.Position(), typist.Completed(), tt.position, tt.completed)
		}
	}
}

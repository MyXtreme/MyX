package identity

import (
	"errors"
	"slices"
	"testing"
)

func TestReservedUsernames(t *testing.T) {
	t.Parallel()
	for _, username := range []string{
		"admin", "ADMIN", "Admin_1", "_moderator_", "support_team", "MyX", "myx2027", "MyX_Ada", "MyXSupport", "guest_4821",
		"Iks", "iks_7", "MyXtreme", "Adm1n", "TheAdmin", "System32", "Ada_official", "You", "null",
	} {
		if err := checkUsername(username); !errors.Is(err, ErrUsernameTaken) {
			t.Errorf("%s: %v, want it taken", username, err)
		}
	}
	for _, username := range []string{
		"badminton", "modest", "guesthouse", "helper", "mastermind", "Iksander", "you_wish", "settings", "1234", "___",
	} {
		if err := checkUsername(username); err != nil {
			t.Errorf("%s: %v", username, err)
		}
	}
	for _, word := range slices.Concat(reservedWords, reservedNames) {
		if !isReserved(word) {
			t.Errorf("%q never matches: write it in lower case and without digits", word)
		}
	}
}

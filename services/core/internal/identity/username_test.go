package identity

import (
	"errors"
	"testing"
)

func TestReservedUsernames(t *testing.T) {
	t.Parallel()
	for _, username := range []string{
		"admin", "ADMIN", "Admin_1", "_moderator_", "support_team", "MyX", "myx2027", "MyX_Ada", "MyXSupport", "guest_4821",
	} {
		if err := checkUsername(username); !errors.Is(err, ErrUsernameTaken) {
			t.Errorf("%s: %v, want it taken", username, err)
		}
	}
	for _, username := range []string{"Iks", "MyXtreme", "badminton", "modest", "guesthouse", "1234", "___"} {
		if err := checkUsername(username); err != nil {
			t.Errorf("%s: %v", username, err)
		}
	}
}

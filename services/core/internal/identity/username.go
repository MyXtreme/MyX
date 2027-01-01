package identity

import (
	"regexp"
	"slices"
	"strings"
)

// usernamePattern allows only ASCII: other alphabets have letters that look
// the same, and one user could pass for another.
var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,20}$`)

// reservedWords would let a user pass for MyX, its staff or a guest. Guests
// are called guest-4821 and the like.
var reservedWords = []string{
	"admin", "administrator", "guest", "mod", "moderator", "staff", "support",
	"myx", "myxtype", "myxread", "myxevoke", "myxadmin", "myxstaff", "myxsupport", "myxteam",
}

// checkUsername says whether someone may take the username. A reserved one
// counts as taken.
func checkUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return ErrInvalidUsername
	}
	if isReserved(username) {
		return ErrUsernameTaken
	}
	return nil
}

// isReserved looks at each word between digits and underscores: Admin_1 and
// MyX_Ada are reserved, badminton is not.
func isReserved(username string) bool {
	words := strings.FieldsFunc(strings.ToLower(username), func(r rune) bool {
		return r == '_' || '0' <= r && r <= '9'
	})
	return slices.ContainsFunc(words, func(word string) bool {
		return slices.Contains(reservedWords, word)
	})
}

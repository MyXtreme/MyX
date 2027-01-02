package identity

import (
	"regexp"
	"slices"
	"strings"
)

// usernamePattern allows only ASCII: other alphabets have letters that look
// the same, and one user could pass for another.
var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,20}$`)

// reservedWords would let a user pass for MyX, its mascot, its staff or a
// guest, who is called guest-4821 or the like. In lower case and without
// digits, or they never match: Adm1n is caught by "adm".
var reservedWords = []string{
	"adm", "admin", "administrator", "founder", "help", "master", "mod", "moderator", "official", "owner",
	"root", "staff", "support", "sysadmin", "system", "theadmin",
	"anon", "anonymous", "guest",
	"iks", "myx", "myxtreme", "myxtype", "myxread", "myxevoke", "myxadmin", "myxstaff", "myxsupport", "myxteam",
}

// reservedNames are only wrong on their own: a leaderboard marks your own row
// with "you", and the others read like a bug.
//
// Words like "login" or "settings" need no reserving, because a username never
// becomes an address: a page of a user would go under /u/.
var reservedNames = []string{"null", "undefined", "you"}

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

// isReserved finds a reserved word between digits and underscores too: Admin_1
// and MyX_Ada are reserved, badminton is not.
func isReserved(username string) bool {
	username = strings.ToLower(username)
	words := strings.FieldsFunc(username, func(r rune) bool {
		return r == '_' || '0' <= r && r <= '9'
	})
	return slices.Contains(reservedNames, username) ||
		slices.ContainsFunc(words, func(word string) bool { return slices.Contains(reservedWords, word) })
}

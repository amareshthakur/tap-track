package api

import (
	"regexp"
	"unicode/utf8"
)

// validator collects field errors, so the client gets every problem
// in one response instead of fixing them one at a time.
type validator struct {
	errors map[string]string
}

// newValidator returns an empty validator.
func newValidator() *validator {
	return &validator{errors: map[string]string{}}
}

// check adds message for field when ok is false.
// Only the first message for each field is kept.
func (v *validator) check(ok bool, field, message string) {
	if ok {
		return
	}
	if _, exists := v.errors[field]; !exists {
		v.errors[field] = message
	}
}

// valid reports whether no check failed.
func (v *validator) valid() bool {
	return len(v.errors) == 0
}

// lengthBetween reports whether s has min to max characters.
// It counts characters (runes), not bytes, the same way PostgreSQL's
// length() does, so "पश्चिमाञ्चल" is not counted as 33.
func lengthBetween(s string, minLen, maxLen int) bool {
	n := utf8.RuneCountInString(s)
	return n >= minLen && n <= maxLen
}

// uuidPattern matches the text form of a UUID, like
// 0193e5a4-7b1c-7f00-9a2b-3c4d5e6f7a8b.
var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// validID reports whether id looks like a UUID. We check this before
// asking the database, because PostgreSQL answers a bad UUID with an
// error (22P02), not with "no rows".
func validID(id string) bool {
	return uuidPattern.MatchString(id)
}

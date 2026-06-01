package utils

import (
	"regexp"
	"strings"
)

// IsValidEmail checks whether the given string is a valid email address.
func IsValidEmail(email string) bool {
	email = strings.TrimSpace(email)
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}

// SanitizeString trims whitespace from a string.
func SanitizeString(s string) string {
	return strings.TrimSpace(s)
}

// IsEmpty returns true if the string is empty after trimming.
func IsEmpty(s string) bool {
	return strings.TrimSpace(s) == ""
}

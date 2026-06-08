// Package validator provides small helpers used across domain packages for
// validating common constraints that go beyond struct-tag validation.
package validator

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	ErrEmpty        = errors.New("value must not be empty")
	ErrTooLong      = errors.New("value exceeds maximum length")
	ErrInvalidEmail = errors.New("invalid email address")
	ErrInvalidSlug  = errors.New("slug must be lowercase alphanumeric with hyphens only")
)

var (
	emailRE = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	slugRE  = regexp.MustCompile(`^[a-z0-9][a-z0-9\-]{0,62}[a-z0-9]$|^[a-z0-9]$`)
)

func NotEmpty(s string) error {
	if strings.TrimSpace(s) == "" {
		return ErrEmpty
	}
	return nil
}

func MaxLength(s string, max int) error {
	if utf8.RuneCountInString(s) > max {
		return ErrTooLong
	}
	return nil
}

func Email(s string) error {
	if !emailRE.MatchString(s) {
		return ErrInvalidEmail
	}
	return nil
}

func Slug(s string) error {
	if !slugRE.MatchString(s) {
		return ErrInvalidSlug
	}
	return nil
}

// Password checks the minimum password requirements (8+ chars, 1 digit).
func Password(s string) error {
	if utf8.RuneCountInString(s) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	hasDigit := false
	for _, r := range s {
		if r >= '0' && r <= '9' {
			hasDigit = true
			break
		}
	}
	if !hasDigit {
		return errors.New("password must contain at least one digit")
	}
	return nil
}

package admin

import "strings"

func ValidateUsername(s string) error {
	if s == "" {
		return ErrUsernameEmpty
	}
	if len(s) < MinUsername {
		return ErrUsernameTooShort()
	}
	if len(s) > MaxUsername {
		return ErrUsernameTooLong()
	}
	for _, r := range s {
		if !isUsernameChar(r) {
			return ErrUsernameInvalid
		}
	}
	return nil
}

func ValidatePassword(s string) error {
	if s == "" {
		return ErrPasswordEmpty
	}
	if len(s) < MinPassword {
		return ErrPasswordTooShort()
	}
	if len(s) > MaxPassword {
		return ErrPasswordTooLong()
	}
	return nil
}

func ValidateSubdomain(s string) error {
	if s == "" {
		return ErrSubdomainEmpty
	}
	if len(s) > SubdomainMax {
		return ErrSubdomainTooLong()
	}
	if strings.HasPrefix(s, "-") || strings.HasSuffix(s, "-") {
		return ErrSubdomainEdgeHyphen
	}
	for _, r := range s {
		if !isSubdomainChar(r) {
			return ErrSubdomainInvalid
		}
	}
	return nil
}

func isUsernameChar(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z':
		return true
	case r >= 'A' && r <= 'Z':
		return true
	case r >= '0' && r <= '9':
		return true
	case r == '_':
		return true
	}
	return false
}

func isSubdomainChar(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z':
		return true
	case r >= '0' && r <= '9':
		return true
	case r == '-':
		return true
	}
	return false
}
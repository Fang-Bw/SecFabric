package auth

import (
	_ "embed"
	"strings"
	"unicode/utf8"
)

//go:embed data/common-passwords.txt
var commonPasswordData string
var commonPasswords = strings.Fields(commonPasswordData)

// PasswordPolicy is shared by every password writer and the console's live validation.
type PasswordPolicy struct {
	MinLength       int      `json:"minLength"`
	MaxLength       int      `json:"maxLength"`
	CommonPasswords []string `json:"commonPasswords"`
}

func (s *Service) PasswordPolicy() PasswordPolicy {
	minimum := s.config.PasswordMinLength
	if minimum == 0 {
		minimum = 12
	}
	if minimum < 8 {
		minimum = 8
	}
	return PasswordPolicy{min(minimum, 1024), 1024, append([]string(nil), commonPasswords...)}
}
func (s *Service) ValidatePassword(username, password string) error {
	policy := s.PasswordPolicy()
	rules := []string{}
	if utf8.RuneCountInString(password) < policy.MinLength {
		rules = append(rules, "min_length")
	}
	if len(password) > policy.MaxLength {
		rules = append(rules, "max_bytes")
	}
	if username != "" && strings.Contains(strings.ToLower(password), strings.ToLower(username)) {
		rules = append(rules, "username")
	}
	for _, weak := range commonPasswords {
		if strings.EqualFold(password, weak) {
			rules = append(rules, "common_password")
			break
		}
	}
	if len(rules) == 0 {
		return nil
	}
	return &Error{Code: "SF_PASSWORD_POLICY", Message: "Password does not meet the configured policy", Status: 400, Details: map[string]any{"rules": rules, "minLength": policy.MinLength, "maxLength": policy.MaxLength}}
}

// NewPassword generates a policy-compliant credential, including unusually long configured minimums.
func (s *Service) NewPassword(username string) (string, error) {
	for {
		password := ""
		for len(password) < max(43, s.PasswordPolicy().MinLength) {
			part, err := RandomSecret()
			if err != nil {
				return "", err
			}
			password += part
		}
		password = password[:min(len(password), 1024)]
		// Excluding the username's first ASCII letter/digit guarantees a generated
		// password cannot contain it, even for a one-character username at 1024 bytes.
		if username != "" {
			first := username[:1]
			password = strings.ReplaceAll(password, strings.ToLower(first), "_")
			password = strings.ReplaceAll(password, strings.ToUpper(first), "_")
		}
		if s.ValidatePassword(username, password) == nil {
			return password, nil
		}
	}
}

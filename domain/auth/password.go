package auth

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/artpar/apigate/domain/settings"
)

// DefaultPasswordMinLength is the minimum password length in characters.
const DefaultPasswordMinLength = 16

// PasswordRule is a character class a user-set password must contain.
type PasswordRule string

// Supported password rules (stored comma-separated in auth.password_rules).
const (
	RuleUpper   PasswordRule = "upper"
	RuleLower   PasswordRule = "lower"
	RuleDigit   PasswordRule = "digit"
	RuleSpecial PasswordRule = "special"
)

// passwordRules defines, per rule, the Go check, the browser pattern fragment and the label.
// The browser fragment uses Unicode property escapes matching the same categories as the Go check.
var passwordRules = []struct {
	rule    PasswordRule
	match   func(rune) bool
	pattern string
	label   string
}{
	{RuleUpper, unicode.IsUpper, `(?=.*\p{Lu})`, "an uppercase letter"},
	{RuleLower, unicode.IsLower, `(?=.*\p{Ll})`, "a lowercase letter"},
	{RuleDigit, unicode.IsDigit, `(?=.*\p{Nd})`, "a numeric character"},
	{RuleSpecial, func(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) }, `(?=.*[\p{P}\p{S}])`, "a special character"},
}

// PasswordPolicy describes password requirements.
//
// MinLength and the no-whitespace rule apply to every password.
// Rules apply only to passwords users set for themselves (see Check).
type PasswordPolicy struct {
	MinLength int
	Rules     []PasswordRule
}

// DefaultPasswordPolicy returns the policy used when no settings are available.
func DefaultPasswordPolicy() PasswordPolicy {
	return PasswordPolicy{MinLength: DefaultPasswordMinLength}
}

// PasswordPolicyFromSettings builds the policy from auth.password_min_length and auth.password_rules.
func PasswordPolicyFromSettings(s settings.Settings) PasswordPolicy {
	p := DefaultPasswordPolicy()
	if n, err := strconv.Atoi(strings.TrimSpace(s.Get(settings.KeyAuthPasswordMinLength))); err == nil && n > 0 {
		p.MinLength = n
	}
	p.Rules = ParsePasswordRules(s.Get(settings.KeyAuthPasswordRules))
	return p
}

// ParsePasswordRules parses a comma-separated rule list, ignoring unknown and duplicate entries.
func ParsePasswordRules(value string) []PasswordRule {
	var rules []PasswordRule
	for _, def := range passwordRules {
		for _, part := range strings.Split(value, ",") {
			if PasswordRule(strings.TrimSpace(part)) == def.rule {
				rules = append(rules, def.rule)
				break
			}
		}
	}
	return rules
}

// FormatPasswordRules returns the comma-separated form stored in settings.
func FormatPasswordRules(rules []PasswordRule) string {
	parts := make([]string, len(rules))
	for i, r := range rules {
		parts[i] = string(r)
	}
	return strings.Join(parts, ",")
}

// Has reports whether the policy contains the given rule.
func (p PasswordPolicy) Has(rule PasswordRule) bool {
	for _, r := range p.Rules {
		if r == rule {
			return true
		}
	}
	return false
}

// Check validates a password. applyRules is true for passwords a user sets for themselves
// and false for passwords set by an admin (for themselves or for another account).
// It returns an empty string if the password is valid, otherwise a user-facing message.
func (p PasswordPolicy) Check(password string, applyRules bool) string {
	if password == "" {
		return "Password is required"
	}
	if utf8.RuneCountInString(password) < p.minLength() {
		return "Password must be at least " + strconv.Itoa(p.minLength()) + " characters"
	}
	for _, r := range password {
		if unicode.IsSpace(r) {
			return "Password must not contain spaces"
		}
	}
	if !applyRules {
		return ""
	}
	var missing []string
	for _, def := range passwordRules {
		if !p.Has(def.rule) {
			continue
		}
		found := false
		for _, r := range password {
			if def.match(r) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, def.label)
		}
	}
	if len(missing) > 0 {
		return "Password must contain " + joinLabels(missing)
	}
	return ""
}

// Pattern returns the value for the HTML input pattern attribute.
// Browsers anchor the pattern to the whole value and evaluate it with Unicode support.
func (p PasswordPolicy) Pattern(applyRules bool) string {
	var b strings.Builder
	if applyRules {
		for _, def := range passwordRules {
			if p.Has(def.rule) {
				b.WriteString(def.pattern)
			}
		}
	}
	b.WriteString(`\S{`)
	b.WriteString(strconv.Itoa(p.minLength()))
	b.WriteString(`,}`)
	return b.String()
}

// Hint returns a short description of the requirements for display below a password field.
func (p PasswordPolicy) Hint(applyRules bool) string {
	hint := "At least " + strconv.Itoa(p.minLength()) + " characters, no spaces"
	if !applyRules {
		return hint
	}
	var labels []string
	for _, def := range passwordRules {
		if p.Has(def.rule) {
			labels = append(labels, def.label)
		}
	}
	if len(labels) > 0 {
		hint += ", including " + joinLabels(labels)
	}
	return hint
}

func (p PasswordPolicy) minLength() int {
	if p.MinLength > 0 {
		return p.MinLength
	}
	return DefaultPasswordMinLength
}

func joinLabels(labels []string) string {
	switch len(labels) {
	case 0:
		return ""
	case 1:
		return labels[0]
	default:
		return strings.Join(labels[:len(labels)-1], ", ") + " and " + labels[len(labels)-1]
	}
}

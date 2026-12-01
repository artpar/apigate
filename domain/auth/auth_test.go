package auth

import (
	"testing"
	"time"

	"github.com/artpar/apigate/domain/settings"
)

func TestGenerateToken(t *testing.T) {
	result := GenerateToken("user123", "test@example.com", TokenTypeEmailVerification, time.Hour)

	// Token should have correct fields
	if result.Token.UserID != "user123" {
		t.Errorf("UserID = %s, want user123", result.Token.UserID)
	}
	if result.Token.Email != "test@example.com" {
		t.Errorf("Email = %s, want test@example.com", result.Token.Email)
	}
	if result.Token.Type != TokenTypeEmailVerification {
		t.Errorf("Type = %s, want %s", result.Token.Type, TokenTypeEmailVerification)
	}

	// Token ID should be prefixed
	if len(result.Token.ID) < 20 || result.Token.ID[:4] != "tok_" {
		t.Errorf("Invalid token ID format: %s", result.Token.ID)
	}

	// Raw token should be 64 hex chars
	if len(result.RawToken) != 64 {
		t.Errorf("RawToken length = %d, want 64", len(result.RawToken))
	}

	// Expiry should be in the future
	if !result.Token.ExpiresAt.After(time.Now()) {
		t.Error("Token should expire in the future")
	}

	// Token should not be used
	if result.Token.UsedAt != nil {
		t.Error("New token should not be used")
	}
}

func TestToken_IsExpired(t *testing.T) {
	tests := []struct {
		name      string
		expiresAt time.Time
		want      bool
	}{
		{
			name:      "not expired",
			expiresAt: time.Now().Add(time.Hour),
			want:      false,
		},
		{
			name:      "expired",
			expiresAt: time.Now().Add(-time.Hour),
			want:      true,
		},
		{
			name:      "just expired",
			expiresAt: time.Now().Add(-time.Second),
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := Token{ExpiresAt: tt.expiresAt}
			if got := token.IsExpired(); got != tt.want {
				t.Errorf("IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToken_IsUsed(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name   string
		usedAt *time.Time
		want   bool
	}{
		{
			name:   "not used",
			usedAt: nil,
			want:   false,
		},
		{
			name:   "used",
			usedAt: &now,
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := Token{UsedAt: tt.usedAt}
			if got := token.IsUsed(); got != tt.want {
				t.Errorf("IsUsed() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToken_IsValid(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name      string
		expiresAt time.Time
		usedAt    *time.Time
		want      bool
	}{
		{
			name:      "valid - not expired, not used",
			expiresAt: time.Now().Add(time.Hour),
			usedAt:    nil,
			want:      true,
		},
		{
			name:      "invalid - expired",
			expiresAt: time.Now().Add(-time.Hour),
			usedAt:    nil,
			want:      false,
		},
		{
			name:      "invalid - used",
			expiresAt: time.Now().Add(time.Hour),
			usedAt:    &now,
			want:      false,
		},
		{
			name:      "invalid - expired and used",
			expiresAt: time.Now().Add(-time.Hour),
			usedAt:    &now,
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := Token{ExpiresAt: tt.expiresAt, UsedAt: tt.usedAt}
			if got := token.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToken_WithHash(t *testing.T) {
	token := Token{ID: "tok_123", UserID: "user1"}
	hash := []byte("somehash")

	newToken := token.WithHash(hash)

	// Original should be unchanged
	if token.Hash != nil {
		t.Error("Original token should not have hash")
	}

	// New token should have hash
	if string(newToken.Hash) != "somehash" {
		t.Errorf("NewToken hash = %s, want somehash", newToken.Hash)
	}

	// Other fields should be preserved
	if newToken.ID != "tok_123" {
		t.Errorf("ID not preserved: %s", newToken.ID)
	}
}

func TestToken_MarkUsed(t *testing.T) {
	token := Token{ID: "tok_123"}
	usedAt := time.Now()

	newToken := token.MarkUsed(usedAt)

	// Original should be unchanged
	if token.UsedAt != nil {
		t.Error("Original token should not be marked used")
	}

	// New token should be marked used
	if newToken.UsedAt == nil || !newToken.UsedAt.Equal(usedAt) {
		t.Error("NewToken should be marked used with correct time")
	}
}

func TestGenerateSession(t *testing.T) {
	session := GenerateSession("user123", "test@example.com", "192.168.1.1", "Mozilla/5.0", 24*time.Hour)

	if session.UserID != "user123" {
		t.Errorf("UserID = %s, want user123", session.UserID)
	}
	if session.Email != "test@example.com" {
		t.Errorf("Email = %s, want test@example.com", session.Email)
	}
	if session.IPAddress != "192.168.1.1" {
		t.Errorf("IPAddress = %s, want 192.168.1.1", session.IPAddress)
	}
	if session.UserAgent != "Mozilla/5.0" {
		t.Errorf("UserAgent = %s, want Mozilla/5.0", session.UserAgent)
	}

	// Session ID should be prefixed
	if len(session.ID) < 37 || session.ID[:5] != "sess_" {
		t.Errorf("Invalid session ID format: %s", session.ID)
	}

	// Expiry should be ~24 hours from now
	expectedExpiry := time.Now().Add(24 * time.Hour)
	if session.ExpiresAt.Before(expectedExpiry.Add(-time.Minute)) ||
		session.ExpiresAt.After(expectedExpiry.Add(time.Minute)) {
		t.Errorf("ExpiresAt not approximately 24h from now: %v", session.ExpiresAt)
	}
}

func TestSession_IsExpired(t *testing.T) {
	tests := []struct {
		name      string
		expiresAt time.Time
		want      bool
	}{
		{
			name:      "not expired",
			expiresAt: time.Now().Add(time.Hour),
			want:      false,
		},
		{
			name:      "expired",
			expiresAt: time.Now().Add(-time.Hour),
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := Session{ExpiresAt: tt.expiresAt}
			if got := session.IsExpired(); got != tt.want {
				t.Errorf("IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateSignup(t *testing.T) {
	tests := []struct {
		name       string
		req        SignupRequest
		wantValid  bool
		wantErrors []string // fields that should have errors
	}{
		{
			name: "valid signup",
			req: SignupRequest{
				Email:    "test@example.com",
				Password: "SecurePass123456",
				Name:     "John Doe",
			},
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name: "missing email",
			req: SignupRequest{
				Email:    "",
				Password: "SecurePass123456",
				Name:     "John Doe",
			},
			wantValid:  false,
			wantErrors: []string{"email"},
		},
		{
			name: "invalid email format",
			req: SignupRequest{
				Email:    "notanemail",
				Password: "SecurePass123456",
				Name:     "John Doe",
			},
			wantValid:  false,
			wantErrors: []string{"email"},
		},
		{
			name: "password too short",
			req: SignupRequest{
				Email:    "test@example.com",
				Password: "Short1",
				Name:     "John Doe",
			},
			wantValid:  false,
			wantErrors: []string{"password"},
		},
		{
			name: "password missing uppercase",
			req: SignupRequest{
				Email:    "test@example.com",
				Password: "weakpassword1234",
				Name:     "John Doe",
				Policy:   PasswordPolicy{MinLength: 16, Rules: []PasswordRule{RuleUpper, RuleLower, RuleDigit}},
			},
			wantValid:  false,
			wantErrors: []string{"password"},
		},
		{
			name: "password missing lowercase",
			req: SignupRequest{
				Email:    "test@example.com",
				Password: "WEAKPASSWORD1234",
				Name:     "John Doe",
				Policy:   PasswordPolicy{MinLength: 16, Rules: []PasswordRule{RuleUpper, RuleLower, RuleDigit}},
			},
			wantValid:  false,
			wantErrors: []string{"password"},
		},
		{
			name: "password missing number",
			req: SignupRequest{
				Email:    "test@example.com",
				Password: "WeakPasswordAbcd",
				Name:     "John Doe",
				Policy:   PasswordPolicy{MinLength: 16, Rules: []PasswordRule{RuleUpper, RuleLower, RuleDigit}},
			},
			wantValid:  false,
			wantErrors: []string{"password"},
		},
		{
			name: "name too short",
			req: SignupRequest{
				Email:    "test@example.com",
				Password: "SecurePass123456",
				Name:     "J",
			},
			wantValid:  false,
			wantErrors: []string{"name"},
		},
		{
			name: "multiple errors",
			req: SignupRequest{
				Email:    "",
				Password: "",
				Name:     "",
			},
			wantValid:  false,
			wantErrors: []string{"email", "password", "name"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateSignup(tt.req)

			if result.Valid != tt.wantValid {
				t.Errorf("Valid = %v, want %v", result.Valid, tt.wantValid)
			}

			for _, field := range tt.wantErrors {
				if _, ok := result.Errors[field]; !ok {
					t.Errorf("Expected error for field %s, got none", field)
				}
			}

			if tt.wantValid && len(result.Errors) > 0 {
				t.Errorf("Expected no errors but got: %v", result.Errors)
			}
		})
	}
}

func TestValidateLogin(t *testing.T) {
	tests := []struct {
		name       string
		req        LoginRequest
		wantValid  bool
		wantErrors []string
	}{
		{
			name: "valid login",
			req: LoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name: "missing email",
			req: LoginRequest{
				Email:    "",
				Password: "password123",
			},
			wantValid:  false,
			wantErrors: []string{"email"},
		},
		{
			name: "missing password",
			req: LoginRequest{
				Email:    "test@example.com",
				Password: "",
			},
			wantValid:  false,
			wantErrors: []string{"password"},
		},
		{
			name: "both missing",
			req: LoginRequest{
				Email:    "",
				Password: "",
			},
			wantValid:  false,
			wantErrors: []string{"email", "password"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateLogin(tt.req)

			if result.Valid != tt.wantValid {
				t.Errorf("Valid = %v, want %v", result.Valid, tt.wantValid)
			}

			for _, field := range tt.wantErrors {
				if _, ok := result.Errors[field]; !ok {
					t.Errorf("Expected error for field %s", field)
				}
			}
		})
	}
}

func TestValidatePasswordResetRequest(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		wantValid bool
	}{
		{
			name:      "valid email",
			email:     "test@example.com",
			wantValid: true,
		},
		{
			name:      "empty email",
			email:     "",
			wantValid: false,
		},
		{
			name:      "invalid email format",
			email:     "notanemail",
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := PasswordResetRequest{Email: tt.email}
			valid, _ := ValidatePasswordResetRequest(req)

			if valid != tt.wantValid {
				t.Errorf("Valid = %v, want %v", valid, tt.wantValid)
			}
		})
	}
}

func TestValidatePasswordResetConfirm(t *testing.T) {
	tests := []struct {
		name       string
		req        PasswordResetConfirm
		wantValid  bool
		wantErrors []string
	}{
		{
			name: "valid reset",
			req: PasswordResetConfirm{
				Token:       "abc123",
				NewPassword: "SecurePass123456",
			},
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name: "missing token",
			req: PasswordResetConfirm{
				Token:       "",
				NewPassword: "SecurePass123456",
			},
			wantValid:  false,
			wantErrors: []string{"token"},
		},
		{
			name: "weak password",
			req: PasswordResetConfirm{
				Token:       "abc123",
				NewPassword: "weak",
			},
			wantValid:  false,
			wantErrors: []string{"password"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidatePasswordResetConfirm(tt.req)

			if result.Valid != tt.wantValid {
				t.Errorf("Valid = %v, want %v", result.Valid, tt.wantValid)
			}

			for _, field := range tt.wantErrors {
				if _, ok := result.Errors[field]; !ok {
					t.Errorf("Expected error for field %s", field)
				}
			}
		})
	}
}

func TestValidateChangePassword(t *testing.T) {
	tests := []struct {
		name       string
		req        ChangePasswordRequest
		wantValid  bool
		wantErrors []string
	}{
		{
			name: "valid change",
			req: ChangePasswordRequest{
				CurrentPassword: "OldPassword12345",
				NewPassword:     "NewPassword45678",
			},
			wantValid:  true,
			wantErrors: nil,
		},
		{
			name: "missing current password",
			req: ChangePasswordRequest{
				CurrentPassword: "",
				NewPassword:     "NewPassword45678",
			},
			wantValid:  false,
			wantErrors: []string{"current_password"},
		},
		{
			name: "same password",
			req: ChangePasswordRequest{
				CurrentPassword: "SamePassword1234",
				NewPassword:     "SamePassword1234",
			},
			wantValid:  false,
			wantErrors: []string{"new_password"},
		},
		{
			name: "weak new password",
			req: ChangePasswordRequest{
				CurrentPassword: "OldPassword12345",
				NewPassword:     "weak",
			},
			wantValid:  false,
			wantErrors: []string{"new_password"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateChangePassword(tt.req)

			if result.Valid != tt.wantValid {
				t.Errorf("Valid = %v, want %v", result.Valid, tt.wantValid)
			}

			for _, field := range tt.wantErrors {
				if _, ok := result.Errors[field]; !ok {
					t.Errorf("Expected error for field %s", field)
				}
			}
		})
	}
}

func TestPasswordStrength(t *testing.T) {
	tests := []struct {
		password string
		minScore int
		maxScore int
	}{
		{"short", 0, 0},
		{"eightchr", 1, 1},
		{"Eightchr", 1, 2},
		{"Eightchr1", 1, 2},
		{"TwelveChars1", 2, 3},
		{"TwelveChars1!", 3, 4},
		{"VerySecure123!", 4, 4},
	}

	for _, tt := range tests {
		t.Run(tt.password, func(t *testing.T) {
			score := PasswordStrength(tt.password)
			if score < tt.minScore || score > tt.maxScore {
				t.Errorf("PasswordStrength(%s) = %d, want between %d and %d",
					tt.password, score, tt.minScore, tt.maxScore)
			}
		})
	}
}

func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		email string
		valid bool
	}{
		{"test@example.com", true},
		{"user.name@domain.co.uk", true},
		{"user+tag@example.com", true},
		{"", false},
		{"notanemail", false},
		{"@nodomain.com", false},
		{"noat.com", false},
		{"spaces in@email.com", false},
	}

	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			if got := isValidEmail(tt.email); got != tt.valid {
				t.Errorf("isValidEmail(%s) = %v, want %v", tt.email, got, tt.valid)
			}
		})
	}
}

func TestPasswordPolicy_Check(t *testing.T) {
	all := PasswordPolicy{MinLength: 16, Rules: []PasswordRule{RuleUpper, RuleLower, RuleDigit, RuleSpecial}}
	tests := []struct {
		name       string
		policy     PasswordPolicy
		password   string
		applyRules bool
		wantOK     bool
	}{
		{"default policy, 16 chars", PasswordPolicy{}, "abcdefghijklmnop", true, true},
		{"default policy, 15 chars", PasswordPolicy{}, "abcdefghijklmno", true, false},
		{"length counts characters not bytes", PasswordPolicy{}, "ääääääääääääääää", true, true},
		{"empty", PasswordPolicy{}, "", false, false},
		{"space rejected", PasswordPolicy{}, "abcdefgh ijklmnop", true, false},
		{"space rejected for admins too", PasswordPolicy{}, "abcdefgh ijklmnop", false, false},
		{"tab rejected", PasswordPolicy{}, "abcdefgh\tijklmnop", true, false},
		{"custom min length", PasswordPolicy{MinLength: 20}, "abcdefghijklmnopqrs", true, false},
		{"all rules satisfied", all, "Abcdefghijklmn1!", true, true},
		{"unicode upper/lower/digit/special", all, "Ärger-über-Öl-٣٣٣", true, true},
		{"missing upper", all, "abcdefghijklmn1!", true, false},
		{"missing lower", all, "ABCDEFGHIJKLMN1!", true, false},
		{"missing digit", all, "Abcdefghijklmno!", true, false},
		{"superscript is not a digit", all, "Abcdefghijklmn²!", true, false},
		{"missing special", all, "Abcdefghijklmno1", true, false},
		{"rules skipped for admin-set passwords", all, "abcdefghijklmnop", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := tt.policy.Check(tt.password, tt.applyRules)
			if (msg == "") != tt.wantOK {
				t.Errorf("Check(%q, %v) = %q, wantOK %v", tt.password, tt.applyRules, msg, tt.wantOK)
			}
		})
	}
}

func TestPasswordPolicy_CheckMessageNamesMissingRules(t *testing.T) {
	p := PasswordPolicy{MinLength: 16, Rules: []PasswordRule{RuleUpper, RuleDigit}}
	got := p.Check("abcdefghijklmnop", true)
	want := "Password must contain an uppercase letter and a numeric character"
	if got != want {
		t.Errorf("Check() = %q, want %q", got, want)
	}
}

func TestPasswordPolicy_PatternAndHint(t *testing.T) {
	p := PasswordPolicy{MinLength: 16, Rules: []PasswordRule{RuleDigit, RuleUpper}}
	if got, want := p.Pattern(true), `(?=.*\p{Lu})(?=.*\p{Nd})\S{16,}`; got != want {
		t.Errorf("Pattern(true) = %q, want %q", got, want)
	}
	if got, want := p.Pattern(false), `\S{16,}`; got != want {
		t.Errorf("Pattern(false) = %q, want %q", got, want)
	}
	if got, want := p.Hint(true), "At least 16 characters, no spaces, including an uppercase letter and a numeric character"; got != want {
		t.Errorf("Hint(true) = %q, want %q", got, want)
	}
	if got, want := p.Hint(false), "At least 16 characters, no spaces"; got != want {
		t.Errorf("Hint(false) = %q, want %q", got, want)
	}
}

func TestPasswordPolicyFromSettings(t *testing.T) {
	p := PasswordPolicyFromSettings(settings.Settings{
		settings.KeyAuthPasswordMinLength: "20",
		settings.KeyAuthPasswordRules:     "special, upper,unknown,upper",
	})
	if p.MinLength != 20 {
		t.Errorf("MinLength = %d, want 20", p.MinLength)
	}
	if got := FormatPasswordRules(p.Rules); got != "upper,special" {
		t.Errorf("Rules = %q, want upper,special", got)
	}
	if d := PasswordPolicyFromSettings(settings.Settings{settings.KeyAuthPasswordMinLength: "x"}); d.MinLength != DefaultPasswordMinLength || len(d.Rules) != 0 {
		t.Errorf("invalid settings: got %+v, want default policy", d)
	}
}

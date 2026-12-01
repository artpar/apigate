// Package settings provides value types for application settings.
// Settings are stored in the database and loaded at runtime.
package settings

import (
	"encoding/json"
	"time"
)

// Setting represents a single configuration setting (immutable value type).
type Setting struct {
	Key       string
	Value     string
	Encrypted bool
	UpdatedAt time.Time
}

// Settings is a collection of settings with helper methods.
type Settings map[string]string

// Get returns a setting value or empty string if not found.
func (s Settings) Get(key string) string {
	return s[key]
}

// GetOrDefault returns a setting value or the default if not found.
func (s Settings) GetOrDefault(key, defaultValue string) string {
	if v, ok := s[key]; ok && v != "" {
		return v
	}
	return defaultValue
}

// GetBool returns a setting as bool (true if "true", "1", "yes", "on").
func (s Settings) GetBool(key string) bool {
	v := s[key]
	return v == "true" || v == "1" || v == "yes" || v == "on"
}

// GetInt returns a setting as int or default if not found/invalid.
func (s Settings) GetInt(key string, defaultValue int) int {
	v := s[key]
	if v == "" {
		return defaultValue
	}
	var i int
	if err := json.Unmarshal([]byte(v), &i); err != nil {
		return defaultValue
	}
	return i
}

// GetDuration returns a setting as duration or default if not found/invalid.
func (s Settings) GetDuration(key string, defaultValue time.Duration) time.Duration {
	v := s[key]
	if v == "" {
		return defaultValue
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return defaultValue
	}
	return d
}

// Known setting keys (namespaced by category).
const (
	// Server settings
	KeyServerHost         = "server.host"
	KeyServerPort         = "server.port"
	KeyServerReadTimeout  = "server.read_timeout"
	KeyServerWriteTimeout = "server.write_timeout"

	// Portal settings
	KeyPortalEnabled = "portal.enabled"
	KeyPortalBaseURL = "portal.base_url"
	KeyPortalAppName = "portal.app_name"

	// Web UI settings
	KeyWebUIEnabled  = "webui.enabled"   // Enable/disable web UI entirely
	KeyWebUIBasePath = "webui.base_path" // Base path to mount UI (empty = root)

	// Handler route path settings
	KeyAdminBasePath          = "routes.admin_base_path"
	KeyAuthBasePath           = "routes.auth_base_path"
	KeyPortalBasePath         = "routes.portal_base_path"
	KeyPortalAuthBasePath     = "routes.portal_auth_base_path"
	KeyDocsBasePath           = "routes.docs_base_path"
	KeyModuleBasePath         = "routes.module_base_path"
	KeyPaymentWebhookBasePath = "routes.payment_webhook_base_path"
	KeyMeterBasePath          = "routes.meter_base_path"

	// Optional handler enable/disable
	KeyDocsEnabled            = "routes.docs_enabled"
	KeyModuleEnabled          = "routes.module_enabled"
	KeyPaymentWebhookEnabled  = "routes.payment_webhook_enabled"
	KeyMeterEnabled           = "routes.meter_enabled"

	// Customization settings (HTML/CSS for branding)
	KeyCustomDocsHomeHTML     = "custom.docs_home_html"      // Full HTML override for docs home page
	KeyCustomDocsCSS          = "custom.docs_css"            // Custom CSS injected into all docs pages
	KeyCustomPortalWelcome    = "custom.portal_welcome_html" // Custom welcome section HTML for portal
	KeyCustomPortalCSS        = "custom.portal_css"          // Custom CSS injected into all portal pages
	KeyCustomLogoURL          = "custom.logo_url"            // Custom logo URL
	KeyCustomPrimaryColor     = "custom.primary_color"       // Primary brand color (hex)
	KeyCustomSupportEmail     = "custom.support_email"       // Support email shown in docs/portal
	KeyCustomSupportURL       = "custom.support_url"         // Support URL/docs link
	KeyCustomFooterHTML       = "custom.footer_html"         // Custom footer HTML
	KeyCustomDocsHeroTitle    = "custom.docs_hero_title"     // Custom docs hero title
	KeyCustomDocsHeroSubtitle = "custom.docs_hero_subtitle"  // Custom docs hero subtitle

	// Email settings
	KeyEmailProvider     = "email.provider" // smtp, sendgrid, ses, postmark, none
	KeyEmailFromAddress  = "email.from_address"
	KeyEmailFromName     = "email.from_name"
	KeyEmailSMTPHost     = "email.smtp.host"
	KeyEmailSMTPPort     = "email.smtp.port"
	KeyEmailSMTPUsername = "email.smtp.username"
	KeyEmailSMTPPassword = "email.smtp.password"
	KeyEmailSMTPUseTLS   = "email.smtp.use_tls"
	KeyEmailSendGridKey  = "email.sendgrid.api_key"
	KeyEmailSESRegion    = "email.ses.region"
	KeyEmailSESAccessKey = "email.ses.access_key"
	KeyEmailSESSecretKey = "email.ses.secret_key"

	// Payment settings
	KeyPaymentProvider           = "payment.provider" // stripe, paddle, lemonsqueezy, none
	KeyPaymentStripeSecretKey    = "payment.stripe.secret_key"
	KeyPaymentStripePublicKey    = "payment.stripe.public_key"
	KeyPaymentStripeWebhookSecret = "payment.stripe.webhook_secret"
	KeyPaymentPaddleVendorID     = "payment.paddle.vendor_id"
	KeyPaymentPaddleAPIKey       = "payment.paddle.api_key"
	KeyPaymentPaddlePublicKey    = "payment.paddle.public_key"
	KeyPaymentPaddleWebhookSecret = "payment.paddle.webhook_secret"
	KeyPaymentLemonAPIKey        = "payment.lemonsqueezy.api_key"
	KeyPaymentLemonStoreID       = "payment.lemonsqueezy.store_id"
	KeyPaymentLemonWebhookSecret = "payment.lemonsqueezy.webhook_secret"

	// Auth settings
	KeyAuthMode                     = "auth.mode"
	KeyAuthHeader                   = "auth.header"
	KeyAuthJWTSecret                = "auth.jwt_secret"
	KeyAuthKeyPrefix                = "auth.key_prefix"
	KeyAuthSessionTTL               = "auth.session_ttl"
	KeyAuthRequireEmailVerification = "auth.require_email_verification"
	KeyAuthPasswordMinLength        = "auth.password_min_length" // characters, applies to every password
	KeyAuthPasswordRules            = "auth.password_rules"      // comma-separated: upper,lower,digit,special (user-set passwords only)

	// Rate limit settings
	KeyRateLimitEnabled     = "ratelimit.enabled"
	KeyRateLimitBurstTokens = "ratelimit.burst_tokens"
	KeyRateLimitWindowSecs  = "ratelimit.window_secs"

	// Upstream settings (default upstream when no route matches)
	KeyUpstreamURL            = "upstream.url"
	KeyUpstreamTimeout        = "upstream.timeout"
	KeyUpstreamMaxIdleConns   = "upstream.max_idle_conns"
	KeyUpstreamIdleConnTimeout = "upstream.idle_conn_timeout"

	// Terminology settings (customize UI labels for different metering modes)
	KeyMeteringUnit = "metering.unit" // requests, tokens, data_points, bytes

	// Groups settings
	KeyGroupsEnabled         = "groups.enabled"
	KeyGroupsMaxPerUser      = "groups.max_per_user"      // Max groups a user can own
	KeyGroupsMaxMembers      = "groups.max_members"       // Max members per group
	KeyGroupsAllowMemberKeys = "groups.allow_member_keys" // Can members create group keys?
	KeyGroupsInviteTTL       = "groups.invite_ttl"        // Invite expiration duration

	// TLS settings
	KeyTLSEnabled      = "tls.enabled"
	KeyTLSMode         = "tls.mode"         // acme, manual, none
	KeyTLSDomain       = "tls.domain"       // Domain for ACME
	KeyTLSEmail        = "tls.acme_email"   // Contact email for ACME
	KeyTLSCertPath     = "tls.cert_path"    // Manual mode: cert file
	KeyTLSKeyPath      = "tls.key_path"     // Manual mode: key file
	KeyTLSHTTPRedirect = "tls.http_redirect"
	KeyTLSMinVersion   = "tls.min_version"  // TLS 1.2 or 1.3
	KeyTLSACMEStaging  = "tls.acme_staging" // Use staging for testing

	// OAuth settings
	KeyOAuthEnabled           = "oauth.enabled"
	KeyOAuthAutoLinkEmail     = "oauth.auto_link_email"     // Auto-link by email
	KeyOAuthAllowRegistration = "oauth.allow_registration"  // Create new users via OAuth

	// Google OAuth
	KeyOAuthGoogleEnabled      = "oauth.google.enabled"
	KeyOAuthGoogleClientID     = "oauth.google.client_id"
	KeyOAuthGoogleClientSecret = "oauth.google.client_secret"

	// GitHub OAuth
	KeyOAuthGitHubEnabled      = "oauth.github.enabled"
	KeyOAuthGitHubClientID     = "oauth.github.client_id"
	KeyOAuthGitHubClientSecret = "oauth.github.client_secret"

	// Generic OIDC
	KeyOAuthOIDCEnabled      = "oauth.oidc.enabled"
	KeyOAuthOIDCName         = "oauth.oidc.name"          // Display name
	KeyOAuthOIDCIssuerURL    = "oauth.oidc.issuer_url"    // Discovery URL
	KeyOAuthOIDCClientID     = "oauth.oidc.client_id"
	KeyOAuthOIDCClientSecret = "oauth.oidc.client_secret"
	KeyOAuthOIDCScopes       = "oauth.oidc.scopes"        // Space-separated
)

// SensitiveKeys returns keys that contain secrets and should be encrypted.
func SensitiveKeys() []string {
	return []string{
		KeyAuthJWTSecret,
		KeyEmailSMTPPassword,
		KeyEmailSendGridKey,
		KeyEmailSESSecretKey,
		KeyPaymentStripeSecretKey,
		KeyPaymentStripeWebhookSecret,
		KeyPaymentPaddleAPIKey,
		KeyPaymentPaddleWebhookSecret,
		KeyPaymentLemonAPIKey,
		KeyPaymentLemonWebhookSecret,
		KeyOAuthGoogleClientSecret,
		KeyOAuthGitHubClientSecret,
		KeyOAuthOIDCClientSecret,
	}
}

// IsSensitive returns true if the key contains sensitive data.
func IsSensitive(key string) bool {
	for _, k := range SensitiveKeys() {
		if k == key {
			return true
		}
	}
	return false
}

// Defaults returns default values for settings.
func Defaults() Settings {
	return Settings{
		KeyServerHost:                   "0.0.0.0",
		KeyServerPort:                   "8080",
		KeyServerReadTimeout:            "30s",
		KeyServerWriteTimeout:           "60s",
		KeyPortalEnabled:                "true",
		KeyPortalAppName:                "APIGate",
		KeyWebUIEnabled:                 "true", // Web UI enabled by default (backward compatible)
		KeyWebUIBasePath:                "",     // Empty = root mount (backward compatible)
		// Handler paths (backward compatible)
		KeyAdminBasePath:          "/admin",
		KeyAuthBasePath:           "/auth",
		KeyPortalBasePath:         "/portal",
		KeyPortalAuthBasePath:     "/api/portal/auth",
		KeyDocsBasePath:           "/docs",
		KeyModuleBasePath:         "/mod",
		KeyPaymentWebhookBasePath: "/payment-webhooks",
		KeyMeterBasePath:          "/api/v1/meter",
		// Optional handlers (enabled by default)
		KeyDocsEnabled:            "true",
		KeyModuleEnabled:          "true",
		KeyPaymentWebhookEnabled:  "true",
		KeyMeterEnabled:           "true",
		KeyAuthRequireEmailVerification: "false",
		KeyAuthPasswordMinLength:        "16",
		KeyAuthPasswordRules:            "",
		KeyEmailProvider:       "none",
		KeyPaymentProvider:     "none",
		KeyAuthMode:            "local",
		KeyAuthHeader:          "X-API-Key",
		KeyAuthKeyPrefix:       "ak_",
		KeyAuthSessionTTL:      "168h", // 7 days
		KeyRateLimitEnabled:    "true",
		KeyRateLimitBurstTokens: "5",
		KeyRateLimitWindowSecs:  "60",
		KeyUpstreamTimeout:      "30s",
		KeyUpstreamMaxIdleConns: "100",
		KeyUpstreamIdleConnTimeout: "90s",
		KeyMeteringUnit:         "requests",
		// Groups defaults
		KeyGroupsEnabled:         "true",
		KeyGroupsMaxPerUser:      "10",
		KeyGroupsMaxMembers:      "50",
		KeyGroupsAllowMemberKeys: "false",
		KeyGroupsInviteTTL:       "168h", // 7 days
		// TLS defaults
		KeyTLSEnabled:      "false",
		KeyTLSMode:         "none",
		KeyTLSHTTPRedirect: "true",
		KeyTLSMinVersion:   "1.2",
		KeyTLSACMEStaging:  "false",
		// OAuth defaults
		KeyOAuthEnabled:           "false",
		KeyOAuthAutoLinkEmail:     "true",
		KeyOAuthAllowRegistration: "true",
		KeyOAuthGoogleEnabled:     "false",
		KeyOAuthGitHubEnabled:     "false",
		KeyOAuthOIDCEnabled:       "false",
	}
}

// Merge merges defaults with loaded settings, preferring loaded values.
func Merge(loaded Settings) Settings {
	result := Defaults()
	for k, v := range loaded {
		result[k] = v
	}
	return result
}

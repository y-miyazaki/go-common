package logger

import (
	"net/url"
	"strings"

	"github.com/sirupsen/logrus"
)

// redacted replaces a sensitive value in logs.
const redacted = "[REDACTED]"

// LoggerConfig controls logger behavior related to sensitive data output.
type LoggerConfig struct {
	// AllowSensitive controls whether sensitive fields (password, token, etc.)
	// are allowed to be output in clear text. Default: false (do not allow).
	AllowSensitive bool
}

// SanitizeFields returns a copy of fields where sensitive keys are redacted
// according to the provided config. If cfg.AllowSensitive is true, fields
// are returned unchanged. Values that match sensitive patterns (e.g., Bearer
// tokens) are also redacted regardless of key name.
func SanitizeFields(fields logrus.Fields, cfg *LoggerConfig) logrus.Fields {
	cfgLocal := defaultConfig(cfg)
	if cfgLocal.AllowSensitive || fields == nil {
		return fields
	}
	out := logrus.Fields{}
	for k, v := range fields {
		if isSensitiveKey(k) {
			out[k] = redacted
			continue
		}
		if s, ok := v.(string); ok && isSensitiveValue(s) {
			out[k] = redacted
			continue
		}
		out[k] = v
	}
	return out
}

// SanitizeURL returns u as a string for logging. The user password, the fragment, and the values of
// query parameters that carry credentials or signatures (for example in presigned URLs) are redacted.
// A value that is itself a URL with a query, a fragment, or user info is redacted as a whole.
func SanitizeURL(u *url.URL) string {
	if u == nil {
		return ""
	}
	out := *u
	if u.RawQuery != "" {
		params := strings.Split(u.RawQuery, "&")
		for i, param := range params {
			rawKey, value, _ := strings.Cut(param, "=")
			key, keyErr := url.QueryUnescape(rawKey)
			decoded, valueErr := url.QueryUnescape(value)
			if keyErr != nil || valueErr != nil || isSensitiveQueryKey(key) || isSensitiveQueryValue(decoded) {
				params[i] = rawKey + "=REDACTED"
			}
		}
		out.RawQuery = strings.Join(params, "&")
	}
	// A fragment can hold tokens (OAuth implicit flow) and has no use in a request log.
	if out.Fragment != "" {
		out.Fragment, out.RawFragment = "REDACTED", ""
	}
	return out.Redacted()
}

// SanitizeURLString is SanitizeURL for a raw URL, such as a Referer header.
// A value that is not a valid URL is redacted as a whole.
func SanitizeURLString(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return redacted
	}
	return SanitizeURL(u)
}

// SanitizeValue returns "[REDACTED]" if the key is sensitive or the value
// matches a sensitive pattern; otherwise it returns the value unchanged.
// Use this to sanitize individual header values before logging.
func SanitizeValue(key, value string) string {
	if isSensitiveKey(key) || isSensitiveValue(value) {
		return redacted
	}
	return value
}

// defaultConfig returns a non-nil config with default values.
func defaultConfig(c *LoggerConfig) *LoggerConfig {
	if c == nil {
		return &LoggerConfig{AllowSensitive: false}
	}
	return c
}

// isSensitiveKey checks whether a key likely holds sensitive data.
// This is a conservative, case-insensitive substring match for common secret key names.
func isSensitiveKey(key string) bool {
	k := strings.ToLower(key)
	sensitiveSubstrings := []string{
		"password", "passwd", "pwd", "secret", "token", "access_token",
		"api_key", "apikey", "credential", "credentials", "auth", "private_key",
		"secret_key", "session_token", "clientip", "client_ip", "authorization", "set-cookie", "cookie", "x-forwarded-for",
	}
	for _, s := range sensitiveSubstrings {
		if strings.Contains(k, s) {
			return true
		}
	}
	return false
}

// isSensitiveQueryKey checks whether a query parameter likely holds a credential or a signature.
func isSensitiveQueryKey(key string) bool {
	k := strings.ToLower(key)
	switch k {
	case "sig", "key", "code", "jwt", "samlresponse", "samlrequest":
		return true
	default:
		return strings.Contains(k, "signature") || strings.Contains(k, "assertion") || isSensitiveKey(k)
	}
}

// isSensitiveQueryValue checks whether a decoded query value is a credential or a nested URL that can carry one.
// The value is decoded again because a nested URL may be escaped more than once.
func isSensitiveQueryValue(value string) bool {
	const maxDecodes = 3
	v := value
	for range maxDecodes {
		hasParams := strings.ContainsAny(v, "?#") && strings.Contains(v, "=")
		hasUserInfo := strings.Contains(v, "://") && strings.Contains(v, "@")
		if hasParams || hasUserInfo || isSensitiveValue(v) {
			return true
		}
		next, err := url.QueryUnescape(v)
		if err != nil || next == v {
			return false
		}
		v = next
	}
	// Still escaped after maxDecodes: the content is unknown, so redact it.
	return true
}

// isSensitiveValue checks whether a value looks like it contains sensitive
// data such as a Bearer token or a basic auth credential.
func isSensitiveValue(value string) bool {
	v := strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(v, "bearer ") || strings.HasPrefix(v, "basic ") || strings.HasPrefix(v, "token ")
}

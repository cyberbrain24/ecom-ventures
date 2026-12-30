package audit

import (
	"net"
	"net/http"
	"strings"
)

var sensitiveKeyFragments = []string{
	"password",
	"secret",
	"token",
	"api_key",
	"private_key",
	"access_key",
	"credential",
	"otp",
	"hash",
	"salt",
}

// IsSensitiveKey reports whether a JSON field name should be redacted in audit snapshots.
func IsSensitiveKey(key string) bool {
	low := strings.ToLower(strings.TrimSpace(key))
	for _, frag := range sensitiveKeyFragments {
		if strings.Contains(low, frag) {
			return true
		}
	}
	return false
}

// RedactValue recursively masks sensitive fields inside maps and slices.
func RedactValue(v interface{}) interface{} {
	switch val := v.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(val))
		for k, item := range val {
			if IsSensitiveKey(k) {
				out[k] = "[REDACTED]"
			} else {
				out[k] = RedactValue(item)
			}
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(val))
		for i, item := range val {
			out[i] = RedactValue(item)
		}
		return out
	default:
		return v
	}
}

// ExtractClientIP inspects Cloudflare/proxy headers before falling back to RemoteAddr.
func ExtractClientIP(r *http.Request) string {
	for _, header := range []string{"CF-Connecting-IP", "True-Client-IP", "X-Forwarded-For"} {
		if raw := strings.TrimSpace(r.Header.Get(header)); raw != "" {
			parts := strings.Split(raw, ",")
			return strings.TrimSpace(parts[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

// ParseModuleAndRecord extracts the module name and optional record ID from a store admin path.
func ParseModuleAndRecord(path string) (moduleName, recordID string) {
	trimmed := strings.Trim(path, "/")
	parts := strings.Split(trimmed, "/")
	// Expected: api/v1/store/{store_slug}/{module}/{optional_id}/...
	for i := 0; i < len(parts)-1; i++ {
		if parts[i] == "store" && i+2 < len(parts) {
			moduleName = parts[i+2]
			if i+3 < len(parts) && parts[i+3] != "" {
				recordID = parts[i+3]
			}
			return moduleName, recordID
		}
	}
	if len(parts) > 0 {
		return parts[0], ""
	}
	return "unknown", ""
}

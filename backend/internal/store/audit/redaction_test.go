package audit

import (
	"net/http/httptest"
	"testing"
)

func TestRedactValueMasksNestedSecrets(t *testing.T) {
	in := map[string]interface{}{
		"name":     "Acme Corp",
		"password": "plain-password",
		"nested": map[string]interface{}{
			"api_key":     "sk-12345",
			"pin_hash":    "argon2id",
			"public_note": "keep me",
		},
	}
	out := RedactValue(in).(map[string]interface{})
	if out["name"] != "Acme Corp" {
		t.Fatalf("expected name preserved, got %v", out["name"])
	}
	if out["password"] != "[REDACTED]" {
		t.Fatalf("expected password redacted, got %v", out["password"])
	}
	nested := out["nested"].(map[string]interface{})
	if nested["api_key"] != "[REDACTED]" || nested["pin_hash"] != "[REDACTED]" {
		t.Fatalf("expected nested secrets redacted, got %+v", nested)
	}
	if nested["public_note"] != "keep me" {
		t.Fatalf("expected public_note preserved, got %v", nested["public_note"])
	}
}

func TestExtractClientIPAndPathParsing(t *testing.T) {
	req := httptest.NewRequest("DELETE", "/api/v1/store/cyberbrain/projects/abc-123", nil)
	req.Header.Set("CF-Connecting-IP", "203.0.113.10")
	if got := ExtractClientIP(req); got != "203.0.113.10" {
		t.Fatalf("expected CF IP, got %s", got)
	}
	mod, id := ParseModuleAndRecord(req.URL.Path)
	if mod != "projects" || id != "abc-123" {
		t.Fatalf("expected projects/abc-123, got %s/%s", mod, id)
	}
}

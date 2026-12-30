package audit

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"ecom-ventures/backend/internal/middleware"
	storeCtx "ecom-ventures/backend/internal/store/context"
	pkgAuth "ecom-ventures/backend/pkg/auth"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func actionFromMethod(method string) string {
	switch method {
	case http.MethodDelete:
		return "DELETE"
	case http.MethodPost:
		return "CREATE"
	case http.MethodPut, http.MethodPatch:
		return "UPDATE"
	default:
		return ""
	}
}

// Middleware automatically captures non-blocking, redacted audit records for authenticated
// admin/staff DELETE, CREATE, and UPDATE requests inside a tenant store context.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := actionFromMethod(r.Method)
		if action == "" || strings.Contains(r.URL.Path, "/audit-logs") {
			next.ServeHTTP(w, r)
			return
		}

		// Snapshot small JSON request payloads for audit inspection without altering downstream reads.
		var rawBody []byte
		if r.Body != nil && r.ContentLength > 0 && r.ContentLength <= 64*1024 &&
			strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
			rawBody, _ = io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(rawBody))
		}

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		if rec.status >= 400 {
			return
		}

		claims, ok := r.Context().Value(middleware.AuthClaimsKey).(*pkgAuth.Claims)
		if !ok || claims == nil || strings.EqualFold(claims.Role, "CUSTOMER") {
			return
		}

		sc, err := storeCtx.FromContext(r.Context())
		if err != nil || sc == nil || sc.TenantDB == nil {
			return
		}

		snapshot := map[string]interface{}{}
		if len(rawBody) > 0 {
			var parsed interface{}
			if err := json.Unmarshal(rawBody, &parsed); err == nil {
				if m, ok := RedactValue(parsed).(map[string]interface{}); ok {
					snapshot = m
				} else {
					snapshot["payload"] = RedactValue(parsed)
				}
			}
		}
		snapBytes, err := json.Marshal(snapshot)
		if err != nil {
			snapBytes = []byte("{}")
		}

		moduleName, recordID := ParseModuleAndRecord(r.URL.Path)
		ua := r.UserAgent()
		if len(ua) > 250 {
			ua = ua[:250]
		}
		ip := ExtractClientIP(r)
		reqMethod := r.Method
		reqPath := r.URL.Path
		statusCode := rec.status
		actorID := claims.UserID
		actorEmail := claims.Email
		actorRole := claims.Role
		db := sc.TenantDB

		// Write asynchronously so audit persistence never blocks or breaks admin mutations.
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_, _ = db.ExecContext(ctx, `
				INSERT INTO store_audit_logs (
					action, module_name, record_id, record_label,
					actor_id, actor_email, actor_role,
					request_method, request_path, ip_address, user_agent,
					status_code, snapshot, created_at
				) VALUES (
					$1, $2, $3, '',
					$4, $5, $6,
					$7, $8, $9, $10,
					$11, $12::jsonb, NOW()
				);`,
				action, moduleName, recordID,
				actorID, actorEmail, actorRole,
				reqMethod, reqPath, ip, ua,
				statusCode, string(snapBytes),
			)
		}()
	})
}

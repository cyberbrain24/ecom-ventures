package audit

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ecom-ventures/backend/internal/middleware"
	storeCtx "ecom-ventures/backend/internal/store/context"
	pkgAuth "ecom-ventures/backend/pkg/auth"
	"ecom-ventures/backend/pkg/response"
)

// AuditLogEntry represents one immutable deletion or mutation log row.
type AuditLogEntry struct {
	ID            string          `json:"id"`
	Action        string          `json:"action"`
	ModuleName    string          `json:"module_name"`
	RecordID      string          `json:"record_id"`
	RecordLabel   string          `json:"record_label"`
	ActorID       string          `json:"actor_id"`
	ActorEmail    string          `json:"actor_email"`
	ActorRole     string          `json:"actor_role"`
	RequestMethod string          `json:"request_method"`
	RequestPath   string          `json:"request_path"`
	IPAddress     string          `json:"ip_address"`
	UserAgent     string          `json:"user_agent"`
	StatusCode    int             `json:"status_code"`
	Snapshot      json.RawMessage `json:"snapshot"`
	CreatedAt     time.Time       `json:"created_at"`
}

// AuditKPIs provides operational deletion counters for the audit dashboard header.
type AuditKPIs struct {
	TotalDeletes  int `json:"total_deletes"`
	DeletesToday  int `json:"deletes_today"`
	UniqueUsers   int `json:"unique_users"`
	UniqueModules int `json:"unique_modules"`
}

// Handler exposes HTTP endpoints for Store Deletion & Audit Logs.
type Handler struct{}

// NewHandler constructs a store audit log HTTP handler.
func NewHandler() *Handler {
	return &Handler{}
}

func isOwnerOrSuper(r *http.Request) bool {
	if claims, ok := r.Context().Value(middleware.AuthClaimsKey).(*pkgAuth.Claims); ok && claims != nil {
		role := strings.ToUpper(strings.TrimSpace(claims.Role))
		return role == "SUPER_ADMIN" || role == "STORE_OWNER"
	}
	return false
}

// ListLogs handles GET /api/v1/store/{store_slug}/audit-logs.
func (h *Handler) ListLogs(w http.ResponseWriter, r *http.Request) {
	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	q := r.URL.Query()
	action := strings.ToUpper(strings.TrimSpace(q.Get("action")))
	if action == "ALL" {
		action = ""
	}
	moduleName := strings.TrimSpace(q.Get("module_name"))
	search := strings.TrimSpace(q.Get("search"))
	dateFrom := strings.TrimSpace(q.Get("date_from"))
	dateTo := strings.TrimSpace(q.Get("date_to"))

	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 25
	}
	offset := (page - 1) * limit

	var kpis AuditKPIs
	_ = sc.TenantDB.QueryRowContext(r.Context(), `
		SELECT
			COUNT(*) FILTER (WHERE action = 'DELETE'),
			COUNT(*) FILTER (WHERE action = 'DELETE' AND created_at::DATE = CURRENT_DATE),
			COUNT(DISTINCT actor_email) FILTER (WHERE action = 'DELETE' AND actor_email <> ''),
			COUNT(DISTINCT module_name) FILTER (WHERE action = 'DELETE' AND module_name <> '')
		FROM store_audit_logs;`).Scan(
		&kpis.TotalDeletes, &kpis.DeletesToday, &kpis.UniqueUsers, &kpis.UniqueModules,
	)

	whereSQL := `
		WHERE ($1 = '' OR action = $1)
		  AND ($2 = '' OR module_name = $2)
		  AND ($3 = '' OR record_id ILIKE '%' || $3 || '%' OR record_label ILIKE '%' || $3 || '%' OR actor_email ILIKE '%' || $3 || '%' OR module_name ILIKE '%' || $3 || '%' OR snapshot::TEXT ILIKE '%' || $3 || '%')
		  AND ($4 = '' OR created_at::DATE >= $4::DATE)
		  AND ($5 = '' OR created_at::DATE <= $5::DATE)`

	var total int
	if err := sc.TenantDB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM store_audit_logs `+whereSQL,
		action, moduleName, search, dateFrom, dateTo,
	).Scan(&total); err != nil {
		response.WriteInternalError(w, r, "Failed to count audit logs: "+err.Error())
		return
	}

	rows, err := sc.TenantDB.QueryContext(r.Context(), `
		SELECT id, action, module_name, record_id, record_label,
		       actor_id, actor_email, actor_role,
		       request_method, request_path, ip_address, user_agent,
		       status_code, snapshot, created_at
		FROM store_audit_logs `+whereSQL+`
		ORDER BY created_at DESC
		LIMIT $6 OFFSET $7;`,
		action, moduleName, search, dateFrom, dateTo, limit, offset,
	)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to query audit logs: "+err.Error())
		return
	}
	defer rows.Close()

	items := make([]AuditLogEntry, 0)
	for rows.Next() {
		var e AuditLogEntry
		if err := rows.Scan(
			&e.ID, &e.Action, &e.ModuleName, &e.RecordID, &e.RecordLabel,
			&e.ActorID, &e.ActorEmail, &e.ActorRole,
			&e.RequestMethod, &e.RequestPath, &e.IPAddress, &e.UserAgent,
			&e.StatusCode, &e.Snapshot, &e.CreatedAt,
		); err != nil {
			response.WriteInternalError(w, r, "Failed to scan audit log: "+err.Error())
			return
		}
		items = append(items, e)
	}

	response.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"items": items,
		"kpis":  kpis,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// ListModules handles GET /api/v1/store/{store_slug}/audit-logs/modules.
func (h *Handler) ListModules(w http.ResponseWriter, r *http.Request) {
	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	rows, err := sc.TenantDB.QueryContext(r.Context(), `
		SELECT DISTINCT module_name FROM store_audit_logs
		WHERE module_name <> '' ORDER BY module_name ASC;`)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to fetch audit modules")
		return
	}
	defer rows.Close()

	out := make([]string, 0)
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err == nil {
			out = append(out, m)
		}
	}
	response.WriteJSON(w, http.StatusOK, out)
}

// ExportLogs handles GET /api/v1/store/{store_slug}/audit-logs/export?format=jsonl|csv|json.
// Restricted strictly to SUPER_ADMIN or STORE_OWNER.
func (h *Handler) ExportLogs(w http.ResponseWriter, r *http.Request) {
	if !isOwnerOrSuper(r) {
		response.Problem(w, r, http.StatusForbidden, "AUDIT_EXPORT_FORBIDDEN", "Forbidden", "Only store owners or super admins can export audit logs.")
		return
	}
	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}

	q := r.URL.Query()
	format := strings.ToLower(strings.TrimSpace(q.Get("format")))
	if format != "csv" && format != "json" {
		format = "jsonl"
	}
	action := strings.ToUpper(strings.TrimSpace(q.Get("action")))
	if action == "ALL" {
		action = ""
	}
	moduleName := strings.TrimSpace(q.Get("module_name"))

	rows, err := sc.TenantDB.QueryContext(r.Context(), `
		SELECT id, action, module_name, record_id, record_label,
		       actor_id, actor_email, actor_role,
		       request_method, request_path, ip_address, user_agent,
		       status_code, snapshot, created_at
		FROM store_audit_logs
		WHERE ($1 = '' OR action = $1)
		  AND ($2 = '' OR module_name = $2)
		ORDER BY created_at DESC
		LIMIT 10000;`, action, moduleName)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to export audit logs")
		return
	}
	defer rows.Close()

	entries := make([]AuditLogEntry, 0)
	for rows.Next() {
		var e AuditLogEntry
		if err := rows.Scan(
			&e.ID, &e.Action, &e.ModuleName, &e.RecordID, &e.RecordLabel,
			&e.ActorID, &e.ActorEmail, &e.ActorRole,
			&e.RequestMethod, &e.RequestPath, &e.IPAddress, &e.UserAgent,
			&e.StatusCode, &e.Snapshot, &e.CreatedAt,
		); err == nil {
			entries = append(entries, e)
		}
	}

	ts := time.Now().Format("20060102-150405")
	switch format {
	case "csv":
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="audit-logs-%s.csv"`, ts))
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"id", "created_at", "action", "module_name", "record_id", "actor_email", "actor_role", "request_method", "request_path", "ip_address", "status_code", "snapshot"})
		for _, e := range entries {
			_ = cw.Write([]string{
				e.ID, e.CreatedAt.Format(time.RFC3339), e.Action, e.ModuleName, e.RecordID,
				e.ActorEmail, e.ActorRole, e.RequestMethod, e.RequestPath, e.IPAddress,
				strconv.Itoa(e.StatusCode), string(e.Snapshot),
			})
		}
		cw.Flush()
	case "json":
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="audit-logs-%s.json"`, ts))
		_ = json.NewEncoder(w).Encode(entries)
	default:
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="audit-logs-%s.log"`, ts))
		enc := json.NewEncoder(w)
		for _, e := range entries {
			_ = enc.Encode(e)
		}
	}
}

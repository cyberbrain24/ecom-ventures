package leads

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"ecom-ventures/backend/internal/middleware"
	storeCtx "ecom-ventures/backend/internal/store/context"
	pkgAuth "ecom-ventures/backend/pkg/auth"
	"ecom-ventures/backend/pkg/response"
)

// Handler serves universal Leads CRM, Unified Inbox, Saved Replies, and Automation Settings endpoints.
type Handler struct{}

// NewHandler constructs a leads HTTP handler.
func NewHandler() *Handler {
	return &Handler{}
}

func getClaims(r *http.Request) (id, email, role string) {
	if claims, ok := r.Context().Value(middleware.AuthClaimsKey).(*pkgAuth.Claims); ok && claims != nil {
		return claims.UserID, strings.TrimSpace(claims.Email), strings.ToUpper(strings.TrimSpace(claims.Role))
	}
	return "", "", ""
}

func isAdminRole(role string) bool {
	return role == "STORE_OWNER" || role == "STORE_ADMIN" || role == "SUPER_ADMIN"
}

func loadSettings(ctx context.Context, db *sql.DB) (AutomationSettings, error) {
	s := AutomationSettings{
		StoreMode:         "B2B",
		AIEnabled:         true,
		AIHandoffKeywords: make([]string, 0),
		FollowupDays:      []int{2, 5, 10},
		DailyEmailLimit:   50,
	}
	var kwRaw, daysRaw []byte
	err := db.QueryRowContext(ctx, `
		SELECT store_mode, ai_enabled, ai_brand_voice, ai_services_summary,
		       ai_handoff_keywords, followup_days, auto_assign_default_email,
		       daily_email_limit, updated_at
		FROM lead_automation_settings WHERE id = 1
	`).Scan(
		&s.StoreMode, &s.AIEnabled, &s.AIBrandVoice, &s.AIServicesSummary,
		&kwRaw, &daysRaw, &s.AutoAssignDefaultEmail,
		&s.DailyEmailLimit, &s.UpdatedAt,
	)
	if err != nil {
		return s, err
	}
	_ = json.Unmarshal(kwRaw, &s.AIHandoffKeywords)
	_ = json.Unmarshal(daysRaw, &s.FollowupDays)
	s.FollowupDays = CleanFollowupDays(s.FollowupDays)
	return s, nil
}

func findDuplicates(ctx context.Context, db *sql.DB, phoneNorm, email, company, excludeID string) ([]DuplicateMatch, error) {
	matches := make([]DuplicateMatch, 0)
	if phoneNorm == "" && email == "" && company == "" {
		return matches, nil
	}
	rows, err := db.QueryContext(ctx, `
		SELECT id, lead_code, contact_name, company_name, phone, email,
		       CASE
		           WHEN $1 <> '' AND phone_normalized = $1 THEN 'PHONE'
		           WHEN $2 <> '' AND LOWER(email) = LOWER($2) THEN 'EMAIL'
		           ELSE 'COMPANY'
		       END AS matched_by
		FROM leads
		WHERE ($4 = '' OR id::text <> $4)
		  AND (
		      ($1 <> '' AND phone_normalized = $1) OR
		      ($2 <> '' AND LOWER(email) = LOWER($2)) OR
		      ($3 <> '' AND LOWER(company_name) = LOWER($3))
		  )
		ORDER BY created_at DESC
		LIMIT 5
	`, phoneNorm, strings.TrimSpace(email), strings.TrimSpace(company), excludeID)
	if err != nil {
		return matches, err
	}
	defer rows.Close()
	for rows.Next() {
		var m DuplicateMatch
		if err := rows.Scan(&m.ID, &m.LeadCode, &m.ContactName, &m.CompanyName, &m.Phone, &m.Email, &m.MatchedBy); err != nil {
			return matches, err
		}
		matches = append(matches, m)
	}
	return matches, rows.Err()
}

func scanLead(scanner interface {
	Scan(dest ...interface{}) error
}) (Lead, error) {
	var l Lead
	var nextFollowup, lastMsgAt sql.NullTime
	var convOrder, convProject sql.NullString
	err := scanner.Scan(
		&l.ID, &l.LeadCode, &l.Mode, &l.CompanyName, &l.ContactName,
		&l.Phone, &l.PhoneNormalized, &l.Email, &l.Address, &l.Area,
		&l.Industry, &l.ServiceNeeded, &l.JobSize, &l.Timeline, &l.EstimatedValue,
		&l.Source, &l.Status, &l.AssignedToID, &l.AssignedToEmail, &l.Notes,
		&nextFollowup, &l.FollowupStep, &l.FollowupPaused, &l.AIEnabled, &l.AIHandoffReason,
		&l.UnreadCount, &lastMsgAt, &l.LastMessagePreview,
		&convOrder, &convProject, &l.CreatedAt, &l.UpdatedAt,
	)
	if nextFollowup.Valid {
		t := nextFollowup.Time
		l.NextFollowupAt = &t
	}
	if lastMsgAt.Valid {
		t := lastMsgAt.Time
		l.LastMessageAt = &t
	}
	if convOrder.Valid {
		s := convOrder.String
		l.ConvertedOrderID = &s
	}
	if convProject.Valid {
		s := convProject.String
		l.ConvertedProjectID = &s
	}
	return l, err
}

const leadSelectCols = `
	id, lead_code, mode, company_name, contact_name,
	phone, phone_normalized, email, address, area,
	industry, service_needed, job_size, timeline, estimated_value,
	source, status, assigned_to_id, assigned_to_email, notes,
	next_followup_at, followup_step, followup_paused, ai_enabled, ai_handoff_reason,
	unread_count, last_message_at, last_message_preview,
	converted_order_id, converted_project_id, created_at, updated_at
`

// SubmitContactForm handles public POST /api/v1/storefront/leads/contact.
// Includes honeypot spam protection, persists before returning success, deduplicates, and triggers AI handoff check.
func (h *Handler) SubmitContactForm(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}

	var req struct {
		ContactName   string `json:"contact_name"`
		CompanyName   string `json:"company_name"`
		Phone         string `json:"phone"`
		Email         string `json:"email"`
		Address       string `json:"address"`
		Area          string `json:"area"`
		Industry      string `json:"industry"`
		ServiceNeeded string `json:"service_needed"`
		JobSize       string `json:"job_size"`
		Timeline      string `json:"timeline"`
		Message       string `json:"message"`
		WebsiteTrap   string `json:"website"` // Honeypot field: must remain empty
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		response.BadRequest(w, r, "invalid request body")
		return
	}
	// Honeypot check: silently reject automated bots without writing to DB.
	if strings.TrimSpace(req.WebsiteTrap) != "" {
		response.JSON(w, http.StatusOK, map[string]interface{}{"saved": true})
		return
	}
	contactName := strings.TrimSpace(req.ContactName)
	phone := strings.TrimSpace(req.Phone)
	email := strings.TrimSpace(req.Email)
	message := strings.TrimSpace(req.Message)
	if contactName == "" {
		response.BadRequest(w, r, "contact_name is required")
		return
	}
	if phone == "" && email == "" {
		response.BadRequest(w, r, "phone or email is required")
		return
	}
	if message == "" {
		response.BadRequest(w, r, "message is required")
		return
	}

	phoneNorm := NormalizeBDPhone(phone)
	settings, _ := loadSettings(r.Context(), db)
	handoff, handoffReason := DetectAIHandoff(message, settings.AIHandoffKeywords)
	aiEnabled := settings.AIEnabled && !handoff
	preview := PreviewText(message, 160)

	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		response.WriteInternalError(w, r, "failed to start transaction")
		return
	}
	defer func() { _ = tx.Rollback() }()

	// Deduplicate by normalized phone or email before creating a brand-new row.
	var leadID, leadCode string
	lookupErr := tx.QueryRowContext(r.Context(), `
		SELECT id, lead_code FROM leads
		WHERE ($1 <> '' AND phone_normalized = $1)
		   OR ($2 <> '' AND LOWER(email) = LOWER($2))
		ORDER BY created_at DESC LIMIT 1
	`, phoneNorm, email).Scan(&leadID, &leadCode)

	if errors.Is(lookupErr, sql.ErrNoRows) {
		leadCode = GenerateLeadCode()
		nextFollowup := time.Now().Add(time.Duration(settings.FollowupDays[0]) * 24 * time.Hour)
		err = tx.QueryRowContext(r.Context(), `
			INSERT INTO leads (
				lead_code, mode, company_name, contact_name, phone, phone_normalized,
				email, address, area, industry, service_needed, job_size, timeline,
				source, status, assigned_to_email, next_followup_at,
				ai_enabled, ai_handoff_reason, unread_count, last_message_at, last_message_preview
			) VALUES (
				$1, $2, $3, $4, $5, $6,
				$7, $8, $9, $10, $11, $12, $13,
				'WEBSITE_FORM', 'NEW', $14, $15,
				$16, $17, 1, NOW(), $18
			) RETURNING id
		`,
			leadCode, settings.StoreMode, strings.TrimSpace(req.CompanyName), contactName, phone, phoneNorm,
			email, strings.TrimSpace(req.Address), strings.TrimSpace(req.Area), strings.TrimSpace(req.Industry),
			strings.TrimSpace(req.ServiceNeeded), strings.TrimSpace(req.JobSize), strings.TrimSpace(req.Timeline),
			settings.AutoAssignDefaultEmail, nextFollowup,
			aiEnabled, handoffReason, preview,
		).Scan(&leadID)
		if err != nil {
			response.WriteInternalError(w, r, "failed to save inquiry")
			return
		}
	} else if lookupErr != nil {
		response.WriteInternalError(w, r, "failed to check existing inquiries")
		return
	} else {
		_, err = tx.ExecContext(r.Context(), `
			UPDATE leads
			SET unread_count = unread_count + 1,
			    last_message_at = NOW(),
			    last_message_preview = $1,
			    ai_enabled = CASE WHEN $2 THEN FALSE ELSE ai_enabled END,
			    ai_handoff_reason = CASE WHEN $2 THEN $3 ELSE ai_handoff_reason END,
			    updated_at = NOW()
			WHERE id = $4
		`, preview, handoff, handoffReason, leadID)
		if err != nil {
			response.WriteInternalError(w, r, "failed to update lead with new message")
			return
		}
	}

	_, err = tx.ExecContext(r.Context(), `
		INSERT INTO lead_messages (lead_id, channel, direction, sender_type, sender_name, body, is_read)
		VALUES ($1, 'WEBSITE_FORM', 'INBOUND', 'CUSTOMER', $2, $3, FALSE)
	`, leadID, contactName, message)
	if err != nil {
		response.WriteInternalError(w, r, "failed to save inquiry message")
		return
	}

	if err := tx.Commit(); err != nil {
		response.WriteInternalError(w, r, "failed to commit inquiry")
		return
	}

	response.JSON(w, http.StatusCreated, map[string]interface{}{
		"saved":     true,
		"lead_id":   leadID,
		"lead_code": leadCode,
	})
}

// GetKPIs serves GET /leads/kpis.
func (h *Handler) GetKPIs(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	var k LeadKPIs
	err = db.QueryRowContext(r.Context(), `
		SELECT
			COUNT(*)::int,
			COUNT(*) FILTER (WHERE status = 'NEW')::int,
			COALESCE(SUM(unread_count), 0)::int,
			COUNT(*) FILTER (WHERE status = 'SITE_VISIT')::int,
			COUNT(*) FILTER (WHERE status = 'QUOTATION_SENT')::int,
			COUNT(*) FILTER (WHERE status = 'WON')::int,
			COALESCE(SUM(estimated_value) FILTER (WHERE status = 'WON'), 0)::float8,
			COUNT(*) FILTER (WHERE next_followup_at IS NOT NULL AND next_followup_at < NOW() AND status NOT IN ('WON', 'LOST'))::int,
			COUNT(*) FILTER (WHERE ai_enabled = FALSE AND status NOT IN ('WON', 'LOST'))::int
		FROM leads
	`).Scan(
		&k.TotalLeads, &k.NewLeads, &k.UnreadChats, &k.SiteVisits,
		&k.QuotationsSent, &k.WonCount, &k.WonValue, &k.OverdueFollowups, &k.HumanTakeovers,
	)
	if err != nil {
		response.WriteInternalError(w, r, "failed to compute lead KPIs")
		return
	}
	response.JSON(w, http.StatusOK, k)
}

// ListLeads serves GET /leads.
func (h *Handler) ListLeads(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	_, email, role := getClaims(r)
	q := r.URL.Query()
	status := strings.ToUpper(strings.TrimSpace(q.Get("status")))
	source := strings.ToUpper(strings.TrimSpace(q.Get("source")))
	search := strings.TrimSpace(q.Get("search"))
	overdue := q.Get("overdue") == "true"

	clauses := make([]string, 0)
	args := make([]interface{}, 0)
	idx := 1

	// Non-admin staff see their own assigned leads plus unassigned leads.
	if !isAdminRole(role) && email != "" {
		clauses = append(clauses, fmt.Sprintf("(LOWER(assigned_to_email) = LOWER($%d) OR assigned_to_email = '')", idx))
		args = append(args, email)
		idx++
	}
	if status != "" && status != "ALL" {
		clauses = append(clauses, fmt.Sprintf("status = $%d", idx))
		args = append(args, status)
		idx++
	}
	if source != "" && source != "ALL" {
		clauses = append(clauses, fmt.Sprintf("source = $%d", idx))
		args = append(args, source)
		idx++
	}
	if overdue {
		clauses = append(clauses, "next_followup_at IS NOT NULL AND next_followup_at < NOW() AND status NOT IN ('WON', 'LOST')")
	}
	if search != "" {
		clauses = append(clauses, fmt.Sprintf("(LOWER(contact_name) LIKE $%d OR LOWER(company_name) LIKE $%d OR phone LIKE $%d OR LOWER(email) LIKE $%d OR LOWER(lead_code) LIKE $%d)", idx, idx, idx, idx, idx))
		args = append(args, "%"+strings.ToLower(search)+"%")
		idx++
	}

	whereSQL := ""
	if len(clauses) > 0 {
		whereSQL = " WHERE " + strings.Join(clauses, " AND ")
	}
	query := "SELECT " + leadSelectCols + " FROM leads" + whereSQL + " ORDER BY COALESCE(last_message_at, created_at) DESC LIMIT 200"
	rows, err := db.QueryContext(r.Context(), query, args...)
	if err != nil {
		response.WriteInternalError(w, r, "failed to list leads")
		return
	}
	defer rows.Close()

	items := make([]Lead, 0)
	for rows.Next() {
		l, scanErr := scanLead(rows)
		if scanErr != nil {
			response.WriteInternalError(w, r, "failed to scan lead row")
			return
		}
		items = append(items, l)
	}
	response.JSON(w, http.StatusOK, items)
}

// CreateLead serves POST /leads.
func (h *Handler) CreateLead(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	var req struct {
		Mode            string  `json:"mode"`
		CompanyName     string  `json:"company_name"`
		ContactName     string  `json:"contact_name"`
		Phone           string  `json:"phone"`
		Email           string  `json:"email"`
		Address         string  `json:"address"`
		Area            string  `json:"area"`
		Industry        string  `json:"industry"`
		ServiceNeeded   string  `json:"service_needed"`
		JobSize         string  `json:"job_size"`
		Timeline        string  `json:"timeline"`
		EstimatedValue  float64 `json:"estimated_value"`
		Source          string  `json:"source"`
		Status          string  `json:"status"`
		AssignedToEmail string  `json:"assigned_to_email"`
		Notes           string  `json:"notes"`
		NextFollowupAt  *string `json:"next_followup_at"`
		ForceCreate     bool    `json:"force_create"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		response.BadRequest(w, r, "invalid request body")
		return
	}
	contactName := strings.TrimSpace(req.ContactName)
	if contactName == "" {
		response.BadRequest(w, r, "contact_name is required")
		return
	}
	mode := strings.ToUpper(strings.TrimSpace(req.Mode))
	if !IsValidMode(mode) {
		mode = "B2B"
	}
	source := strings.ToUpper(strings.TrimSpace(req.Source))
	if !IsValidSource(source) {
		source = "MANUAL"
	}
	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if !IsValidStatus(status) {
		status = "NEW"
	}
	phoneNorm := NormalizeBDPhone(req.Phone)

	if !req.ForceCreate {
		dupes, _ := findDuplicates(r.Context(), db, phoneNorm, req.Email, req.CompanyName, "")
		if len(dupes) > 0 {
			response.JSON(w, http.StatusConflict, map[string]interface{}{
				"error":      "duplicate_detected",
				"message":    "Matching lead(s) already exist. Pass force_create=true to create anyway.",
				"duplicates": dupes,
			})
			return
		}
	}

	var nextFollowup *time.Time
	if req.NextFollowupAt != nil && strings.TrimSpace(*req.NextFollowupAt) != "" {
		if parsed, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(*req.NextFollowupAt)); parseErr == nil {
			nextFollowup = &parsed
		}
	}

	leadCode := GenerateLeadCode()
	query := `
		INSERT INTO leads (
			lead_code, mode, company_name, contact_name, phone, phone_normalized,
			email, address, area, industry, service_needed, job_size, timeline,
			estimated_value, source, status, assigned_to_email, notes, next_followup_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12, $13,
			$14, $15, $16, $17, $18, $19
		) RETURNING ` + leadSelectCols
	row := db.QueryRowContext(r.Context(), query,
		leadCode, mode, strings.TrimSpace(req.CompanyName), contactName, strings.TrimSpace(req.Phone), phoneNorm,
		strings.TrimSpace(req.Email), strings.TrimSpace(req.Address), strings.TrimSpace(req.Area),
		strings.TrimSpace(req.Industry), strings.TrimSpace(req.ServiceNeeded),
		strings.TrimSpace(req.JobSize), strings.TrimSpace(req.Timeline),
		req.EstimatedValue, source, status, strings.TrimSpace(req.AssignedToEmail),
		strings.TrimSpace(req.Notes), nextFollowup,
	)
	created, err := scanLead(row)
	if err != nil {
		response.WriteInternalError(w, r, "failed to create lead")
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

// GetLead serves GET /leads/{id} with full conversation history.
func (h *Handler) GetLead(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	lead, err := scanLead(db.QueryRowContext(r.Context(), "SELECT "+leadSelectCols+" FROM leads WHERE id = $1", id))
	if errors.Is(err, sql.ErrNoRows) {
		response.NotFound(w, r, "lead not found")
		return
	}
	if err != nil {
		response.WriteInternalError(w, r, "failed to fetch lead")
		return
	}

	rows, err := db.QueryContext(r.Context(), `
		SELECT id, lead_id, channel, direction, sender_type, sender_name,
		       body, attachments, external_message_id, is_read, created_at
		FROM lead_messages
		WHERE lead_id = $1
		ORDER BY created_at ASC
	`, id)
	if err != nil {
		response.WriteInternalError(w, r, "failed to fetch messages")
		return
	}
	defer rows.Close()

	messages := make([]LeadMessage, 0)
	for rows.Next() {
		var m LeadMessage
		if err := rows.Scan(
			&m.ID, &m.LeadID, &m.Channel, &m.Direction, &m.SenderType,
			&m.SenderName, &m.Body, &m.Attachments, &m.ExternalMessageID,
			&m.IsRead, &m.CreatedAt,
		); err != nil {
			response.WriteInternalError(w, r, "failed to scan message")
			return
		}
		messages = append(messages, m)
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"lead":     lead,
		"messages": messages,
	})
}

// UpdateLead serves PATCH /leads/{id}.
func (h *Handler) UpdateLead(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	var req struct {
		CompanyName     *string  `json:"company_name"`
		ContactName     *string  `json:"contact_name"`
		Phone           *string  `json:"phone"`
		Email           *string  `json:"email"`
		Address         *string  `json:"address"`
		Area            *string  `json:"area"`
		Industry        *string  `json:"industry"`
		ServiceNeeded   *string  `json:"service_needed"`
		JobSize         *string  `json:"job_size"`
		Timeline        *string  `json:"timeline"`
		EstimatedValue  *float64 `json:"estimated_value"`
		Status          *string  `json:"status"`
		AssignedToEmail *string  `json:"assigned_to_email"`
		Notes           *string  `json:"notes"`
		FollowupPaused  *bool    `json:"followup_paused"`
		NextFollowupAt  *string  `json:"next_followup_at"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		response.BadRequest(w, r, "invalid request body")
		return
	}

	existing, err := scanLead(db.QueryRowContext(r.Context(), "SELECT "+leadSelectCols+" FROM leads WHERE id = $1", id))
	if errors.Is(err, sql.ErrNoRows) {
		response.NotFound(w, r, "lead not found")
		return
	}
	if err != nil {
		response.WriteInternalError(w, r, "failed to load lead")
		return
	}

	if req.CompanyName != nil {
		existing.CompanyName = strings.TrimSpace(*req.CompanyName)
	}
	if req.ContactName != nil && strings.TrimSpace(*req.ContactName) != "" {
		existing.ContactName = strings.TrimSpace(*req.ContactName)
	}
	if req.Phone != nil {
		existing.Phone = strings.TrimSpace(*req.Phone)
		existing.PhoneNormalized = NormalizeBDPhone(existing.Phone)
	}
	if req.Email != nil {
		existing.Email = strings.TrimSpace(*req.Email)
	}
	if req.Address != nil {
		existing.Address = strings.TrimSpace(*req.Address)
	}
	if req.Area != nil {
		existing.Area = strings.TrimSpace(*req.Area)
	}
	if req.Industry != nil {
		existing.Industry = strings.TrimSpace(*req.Industry)
	}
	if req.ServiceNeeded != nil {
		existing.ServiceNeeded = strings.TrimSpace(*req.ServiceNeeded)
	}
	if req.JobSize != nil {
		existing.JobSize = strings.TrimSpace(*req.JobSize)
	}
	if req.Timeline != nil {
		existing.Timeline = strings.TrimSpace(*req.Timeline)
	}
	if req.EstimatedValue != nil {
		existing.EstimatedValue = *req.EstimatedValue
	}
	if req.Status != nil {
		st := strings.ToUpper(strings.TrimSpace(*req.Status))
		if !IsValidStatus(st) {
			response.BadRequest(w, r, "invalid status value")
			return
		}
		existing.Status = st
		// Auto-pause follow-ups when deal closes.
		if st == "WON" || st == "LOST" {
			existing.FollowupPaused = true
		}
	}
	if req.AssignedToEmail != nil {
		existing.AssignedToEmail = strings.TrimSpace(*req.AssignedToEmail)
	}
	if req.Notes != nil {
		existing.Notes = strings.TrimSpace(*req.Notes)
	}
	if req.FollowupPaused != nil {
		existing.FollowupPaused = *req.FollowupPaused
	}
	if req.NextFollowupAt != nil {
		raw := strings.TrimSpace(*req.NextFollowupAt)
		if raw == "" {
			existing.NextFollowupAt = nil
		} else if parsed, parseErr := time.Parse(time.RFC3339, raw); parseErr == nil {
			existing.NextFollowupAt = &parsed
		}
	}

	query := `
		UPDATE leads SET
			company_name = $1, contact_name = $2, phone = $3, phone_normalized = $4,
			email = $5, address = $6, area = $7, industry = $8, service_needed = $9,
			job_size = $10, timeline = $11, estimated_value = $12, status = $13,
			assigned_to_email = $14, notes = $15, followup_paused = $16,
			next_followup_at = $17, updated_at = NOW()
		WHERE id = $18
		RETURNING ` + leadSelectCols
	row := db.QueryRowContext(r.Context(), query,
		existing.CompanyName, existing.ContactName, existing.Phone, existing.PhoneNormalized,
		existing.Email, existing.Address, existing.Area, existing.Industry, existing.ServiceNeeded,
		existing.JobSize, existing.Timeline, existing.EstimatedValue, existing.Status,
		existing.AssignedToEmail, existing.Notes, existing.FollowupPaused,
		existing.NextFollowupAt, id,
	)
	updated, err := scanLead(row)
	if err != nil {
		response.WriteInternalError(w, r, "failed to update lead")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

// DeleteLead serves DELETE /leads/{id} (admin/owner only).
func (h *Handler) DeleteLead(w http.ResponseWriter, r *http.Request) {
	_, _, role := getClaims(r)
	if !isAdminRole(role) {
		response.Forbidden(w, r, "only store owner or admin can delete leads")
		return
	}
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	res, err := db.ExecContext(r.Context(), "DELETE FROM leads WHERE id = $1", id)
	if err != nil {
		response.WriteInternalError(w, r, "failed to delete lead")
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		response.NotFound(w, r, "lead not found")
		return
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{"deleted": true, "id": id})
}

// PostMessage serves POST /leads/{id}/messages (outbound reply, manual LinkedIn log, or internal note).
func (h *Handler) PostMessage(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	_, email, _ := getClaims(r)
	var req struct {
		Channel     string          `json:"channel"`
		Direction   string          `json:"direction"`
		Body        string          `json:"body"`
		Attachments json.RawMessage `json:"attachments"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		response.BadRequest(w, r, "invalid request body")
		return
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		response.BadRequest(w, r, "message body is required")
		return
	}
	channel := strings.ToUpper(strings.TrimSpace(req.Channel))
	if !IsValidChannel(channel) {
		channel = "EMAIL"
	}
	direction := "OUTBOUND"
	if channel == "INTERNAL_NOTE" {
		direction = "INTERNAL"
	} else if strings.ToUpper(strings.TrimSpace(req.Direction)) == "INBOUND" {
		direction = "INBOUND"
	}
	senderType := "STAFF"
	if direction == "INBOUND" {
		senderType = "CUSTOMER"
	}
	attachments := req.Attachments
	if len(attachments) == 0 {
		attachments = json.RawMessage("[]")
	}

	var msg LeadMessage
	err = db.QueryRowContext(r.Context(), `
		INSERT INTO lead_messages (lead_id, channel, direction, sender_type, sender_name, body, attachments, is_read)
		VALUES ($1, $2, $3, $4, $5, $6, $7, TRUE)
		RETURNING id, lead_id, channel, direction, sender_type, sender_name, body, attachments, external_message_id, is_read, created_at
	`, id, channel, direction, senderType, email, body, attachments).Scan(
		&msg.ID, &msg.LeadID, &msg.Channel, &msg.Direction, &msg.SenderType,
		&msg.SenderName, &msg.Body, &msg.Attachments, &msg.ExternalMessageID,
		&msg.IsRead, &msg.CreatedAt,
	)
	if err != nil {
		response.WriteInternalError(w, r, "failed to save message")
		return
	}

	if direction != "INTERNAL" {
		_, _ = db.ExecContext(r.Context(), `
			UPDATE leads
			SET last_message_at = NOW(),
			    last_message_preview = $1,
			    unread_count = 0,
			    status = CASE WHEN status = 'NEW' AND $2 = 'OUTBOUND' THEN 'CONTACTED' ELSE status END,
			    updated_at = NOW()
			WHERE id = $3
		`, PreviewText(body, 160), direction, id)
	}
	response.JSON(w, http.StatusCreated, msg)
}

// ToggleAI serves POST /leads/{id}/ai-toggle ("Take Over" / "Return to AI").
func (h *Handler) ToggleAI(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	_, email, _ := getClaims(r)
	var req struct {
		AIEnabled bool   `json:"ai_enabled"`
		Reason    string `json:"reason"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		response.BadRequest(w, r, "invalid request body")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if !req.AIEnabled && reason == "" {
		reason = fmt.Sprintf("Human takeover by %s", email)
	}
	if req.AIEnabled {
		reason = ""
	}
	query := `
		UPDATE leads SET ai_enabled = $1, ai_handoff_reason = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING ` + leadSelectCols
	row := db.QueryRowContext(r.Context(), query, req.AIEnabled, reason, id)
	updated, err := scanLead(row)
	if errors.Is(err, sql.ErrNoRows) {
		response.NotFound(w, r, "lead not found")
		return
	}
	if err != nil {
		response.WriteInternalError(w, r, "failed to toggle AI mode")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

// MarkRead serves POST /leads/{id}/read.
func (h *Handler) MarkRead(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	_, _ = db.ExecContext(r.Context(), "UPDATE leads SET unread_count = 0, updated_at = NOW() WHERE id = $1", id)
	_, _ = db.ExecContext(r.Context(), "UPDATE lead_messages SET is_read = TRUE WHERE lead_id = $1 AND is_read = FALSE", id)
	response.JSON(w, http.StatusOK, map[string]interface{}{"ok": true})
}

// ImportCSV serves POST /leads/import-csv (multipart file or raw CSV text in JSON).
func (h *Handler) ImportCSV(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	var reader *csv.Reader
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		var req struct {
			CSV string `json:"csv"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 5<<20)).Decode(&req); err != nil {
			response.BadRequest(w, r, "invalid JSON body")
			return
		}
		reader = csv.NewReader(strings.NewReader(req.CSV))
	} else {
		if err := r.ParseMultipartForm(5 << 20); err != nil {
			response.BadRequest(w, r, "failed to parse upload")
			return
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			response.BadRequest(w, r, "file field is required")
			return
		}
		defer file.Close()
		reader = csv.NewReader(file)
	}

	records, err := reader.ReadAll()
	if err != nil || len(records) < 2 {
		response.BadRequest(w, r, "CSV must contain a header row and at least one data row")
		return
	}
	colIdx := make(map[string]int)
	for i, hName := range records[0] {
		colIdx[strings.ToLower(strings.TrimSpace(hName))] = i
	}
	get := func(row []string, key string) string {
		if i, ok := colIdx[key]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}

	imported, skipped := 0, 0
	for _, row := range records[1:] {
		contact := get(row, "contact_name")
		if contact == "" {
			contact = get(row, "name")
		}
		company := get(row, "company_name")
		if company == "" {
			company = get(row, "company")
		}
		phone := get(row, "phone")
		email := get(row, "email")
		if contact == "" && company == "" {
			skipped++
			continue
		}
		if contact == "" {
			contact = company
		}
		phoneNorm := NormalizeBDPhone(phone)
		dupes, _ := findDuplicates(r.Context(), db, phoneNorm, email, company, "")
		if len(dupes) > 0 {
			skipped++
			continue
		}
		_, insErr := db.ExecContext(r.Context(), `
			INSERT INTO leads (
				lead_code, company_name, contact_name, phone, phone_normalized,
				email, area, industry, service_needed, notes, source, status
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'CSV_IMPORT', 'NEW')
		`, GenerateLeadCode(), company, contact, phone, phoneNorm, email,
			get(row, "area"), get(row, "industry"), get(row, "service_needed"), get(row, "notes"))
		if insErr != nil {
			skipped++
			continue
		}
		imported++
	}
	response.JSON(w, http.StatusOK, map[string]int{"imported": imported, "skipped_duplicates": skipped})
}

// ExportCSV serves GET /leads/export-csv.
func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	rows, err := db.QueryContext(r.Context(), "SELECT "+leadSelectCols+" FROM leads ORDER BY created_at DESC LIMIT 5000")
	if err != nil {
		response.WriteInternalError(w, r, "failed to export leads")
		return
	}
	defer rows.Close()

	var buf bytes.Buffer
	cw := csv.NewWriter(&buf)
	_ = cw.Write([]string{"lead_code", "company_name", "contact_name", "phone", "email", "area", "industry", "service_needed", "source", "status", "assigned_to_email", "estimated_value", "notes", "created_at"})
	for rows.Next() {
		l, scanErr := scanLead(rows)
		if scanErr != nil {
			continue
		}
		_ = cw.Write([]string{
			l.LeadCode, l.CompanyName, l.ContactName, l.Phone, l.Email,
			l.Area, l.Industry, l.ServiceNeeded, l.Source, l.Status,
			l.AssignedToEmail, fmt.Sprintf("%.2f", l.EstimatedValue), l.Notes,
			l.CreatedAt.Format(time.RFC3339),
		})
	}
	cw.Flush()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="leads-export.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

// ListSavedReplies serves GET /leads/saved-replies.
func (h *Handler) ListSavedReplies(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	rows, err := db.QueryContext(r.Context(), `
		SELECT id, title, shortcut, body, language, category, is_active, created_at, updated_at
		FROM lead_saved_replies ORDER BY title ASC
	`)
	if err != nil {
		response.WriteInternalError(w, r, "failed to list saved replies")
		return
	}
	defer rows.Close()
	list := make([]SavedReply, 0)
	for rows.Next() {
		var sr SavedReply
		if err := rows.Scan(&sr.ID, &sr.Title, &sr.Shortcut, &sr.Body, &sr.Language, &sr.Category, &sr.IsActive, &sr.CreatedAt, &sr.UpdatedAt); err != nil {
			response.WriteInternalError(w, r, "failed to scan saved reply")
			return
		}
		list = append(list, sr)
	}
	response.JSON(w, http.StatusOK, list)
}

// CreateSavedReply serves POST /leads/saved-replies.
func (h *Handler) CreateSavedReply(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	var req struct {
		Title    string `json:"title"`
		Shortcut string `json:"shortcut"`
		Body     string `json:"body"`
		Language string `json:"language"`
		Category string `json:"category"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		response.BadRequest(w, r, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Body) == "" {
		response.BadRequest(w, r, "title and body are required")
		return
	}
	lang := strings.TrimSpace(req.Language)
	if lang == "" {
		lang = "BN_EN"
	}
	cat := strings.TrimSpace(req.Category)
	if cat == "" {
		cat = "GENERAL"
	}
	var sr SavedReply
	err = db.QueryRowContext(r.Context(), `
		INSERT INTO lead_saved_replies (title, shortcut, body, language, category)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, title, shortcut, body, language, category, is_active, created_at, updated_at
	`, strings.TrimSpace(req.Title), strings.TrimSpace(req.Shortcut), strings.TrimSpace(req.Body), lang, cat).Scan(
		&sr.ID, &sr.Title, &sr.Shortcut, &sr.Body, &sr.Language, &sr.Category, &sr.IsActive, &sr.CreatedAt, &sr.UpdatedAt,
	)
	if err != nil {
		response.WriteInternalError(w, r, "failed to create saved reply")
		return
	}
	response.JSON(w, http.StatusCreated, sr)
}

// DeleteSavedReply serves DELETE /leads/saved-replies/{id}.
func (h *Handler) DeleteSavedReply(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	res, err := db.ExecContext(r.Context(), "DELETE FROM lead_saved_replies WHERE id = $1", id)
	if err != nil {
		response.WriteInternalError(w, r, "failed to delete saved reply")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		response.NotFound(w, r, "saved reply not found")
		return
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{"deleted": true, "id": id})
}

// GetSettings serves GET /leads/settings.
func (h *Handler) GetSettings(w http.ResponseWriter, r *http.Request) {
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	s, err := loadSettings(r.Context(), db)
	if err != nil {
		response.WriteInternalError(w, r, "failed to load automation settings")
		return
	}
	response.JSON(w, http.StatusOK, s)
}

// UpdateSettings serves PUT /leads/settings (admin/owner only).
func (h *Handler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	_, _, role := getClaims(r)
	if !isAdminRole(role) {
		response.Forbidden(w, r, "only store owner or admin can update automation settings")
		return
	}
	db, err := storeCtx.GetTenantDB(r.Context())
	if err != nil || db == nil {
		response.WriteInternalError(w, r, "store database unavailable")
		return
	}
	var req AutomationSettings
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		response.BadRequest(w, r, "invalid request body")
		return
	}
	if !IsValidMode(req.StoreMode) {
		req.StoreMode = "B2B"
	}
	req.FollowupDays = CleanFollowupDays(req.FollowupDays)
	if req.DailyEmailLimit <= 0 {
		req.DailyEmailLimit = 50
	}
	kwJSON, _ := json.Marshal(req.AIHandoffKeywords)
	daysJSON, _ := json.Marshal(req.FollowupDays)

	_, err = db.ExecContext(r.Context(), `
		UPDATE lead_automation_settings SET
			store_mode = $1,
			ai_enabled = $2,
			ai_brand_voice = $3,
			ai_services_summary = $4,
			ai_handoff_keywords = $5,
			followup_days = $6,
			auto_assign_default_email = $7,
			daily_email_limit = $8,
			updated_at = NOW()
		WHERE id = 1
	`, req.StoreMode, req.AIEnabled, strings.TrimSpace(req.AIBrandVoice), strings.TrimSpace(req.AIServicesSummary),
		kwJSON, daysJSON, strings.TrimSpace(req.AutoAssignDefaultEmail), req.DailyEmailLimit)
	if err != nil {
		response.WriteInternalError(w, r, "failed to update automation settings")
		return
	}
	updated, err := loadSettings(r.Context(), db)
	if err != nil {
		response.WriteInternalError(w, r, "failed to reload automation settings")
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

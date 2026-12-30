package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var (
	ErrNotFound  = errors.New("record not found")
	ErrForbidden = errors.New("forbidden")
)

// Repository handles tenant-scoped SQL persistence for the Services module.
type Repository struct{}

// NewRepository constructs a services SQL repository.
func NewRepository() *Repository {
	return &Repository{}
}

// ListContracts returns AMC/SLA contracts optionally filtered by status.
func (r *Repository) ListContracts(ctx context.Context, db *sql.DB, status string) ([]AMCContract, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, contract_number, project_id, customer_id, company_name, site_address,
		       service_type, status, is_warranty_sla, billing_cycle, contract_value,
		       included_visits, response_sla_hours, start_date::TEXT, end_date::TEXT,
		       renewed_from_id, notes, created_by, created_at, updated_at
		FROM amc_contracts
		WHERE ($1 = '' OR status = $1)
		ORDER BY end_date ASC, created_at DESC;`, status)
	if err != nil {
		return nil, fmt.Errorf("services: list contracts failed: %w", err)
	}
	defer rows.Close()

	out := make([]AMCContract, 0)
	for rows.Next() {
		var c AMCContract
		if err := rows.Scan(
			&c.ID, &c.ContractNumber, &c.ProjectID, &c.CustomerID, &c.CompanyName, &c.SiteAddress,
			&c.ServiceType, &c.Status, &c.IsWarrantySLA, &c.BillingCycle, &c.ContractValue,
			&c.IncludedVisits, &c.ResponseSLAHours, &c.StartDate, &c.EndDate,
			&c.RenewedFromID, &c.Notes, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetContractByID loads one AMC/SLA contract.
func (r *Repository) GetContractByID(ctx context.Context, db *sql.DB, id string) (*AMCContract, error) {
	var c AMCContract
	err := db.QueryRowContext(ctx, `
		SELECT id, contract_number, project_id, customer_id, company_name, site_address,
		       service_type, status, is_warranty_sla, billing_cycle, contract_value,
		       included_visits, response_sla_hours, start_date::TEXT, end_date::TEXT,
		       renewed_from_id, notes, created_by, created_at, updated_at
		FROM amc_contracts
		WHERE id = $1;`, id).Scan(
		&c.ID, &c.ContractNumber, &c.ProjectID, &c.CustomerID, &c.CompanyName, &c.SiteAddress,
		&c.ServiceType, &c.Status, &c.IsWarrantySLA, &c.BillingCycle, &c.ContractValue,
		&c.IncludedVisits, &c.ResponseSLAHours, &c.StartDate, &c.EndDate,
		&c.RenewedFromID, &c.Notes, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &c, err
}

// CreateContractWithSlots inserts a contract and evenly spaced PM visit slots transactionally.
func (r *Repository) CreateContractWithSlots(ctx context.Context, db *sql.DB, c *AMCContract, slotDates []time.Time, markProjectHandover bool) ([]AMCVisitSlot, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if markProjectHandover && c.ProjectID != nil && *c.ProjectID != "" {
		if _, err := tx.ExecContext(ctx, `
			UPDATE projects
			SET status = 'SUPPORT', handover_date = $2::DATE, updated_at = NOW()
			WHERE id = $1;`, *c.ProjectID, c.StartDate); err != nil {
			return nil, fmt.Errorf("services: failed to update project handover: %w", err)
		}
	}

	if err := tx.QueryRowContext(ctx, `
		INSERT INTO amc_contracts (
			contract_number, project_id, customer_id, company_name, site_address,
			service_type, status, is_warranty_sla, billing_cycle, contract_value,
			included_visits, response_sla_hours, start_date, end_date,
			renewed_from_id, notes, created_by, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13::DATE, $14::DATE,
			$15, $16, $17, NOW(), NOW()
		)
		RETURNING id, start_date::TEXT, end_date::TEXT, created_at, updated_at;`,
		c.ContractNumber, c.ProjectID, c.CustomerID, c.CompanyName, c.SiteAddress,
		c.ServiceType, c.Status, c.IsWarrantySLA, c.BillingCycle, c.ContractValue,
		c.IncludedVisits, c.ResponseSLAHours, c.StartDate, c.EndDate,
		c.RenewedFromID, c.Notes, c.CreatedBy,
	).Scan(&c.ID, &c.StartDate, &c.EndDate, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}

	slots := make([]AMCVisitSlot, 0, len(slotDates))
	for i, dt := range slotDates {
		var s AMCVisitSlot
		s.AMCID = c.ID
		s.SlotSeq = i + 1
		s.ScheduledDate = dt.Format("2006-01-02")
		s.Status = "SCHEDULED"
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO amc_visit_slots (amc_id, slot_seq, scheduled_date, status, notes, created_at)
			VALUES ($1, $2, $3::DATE, 'SCHEDULED', '', NOW())
			RETURNING id, created_at;`, s.AMCID, s.SlotSeq, s.ScheduledDate).Scan(&s.ID, &s.CreatedAt); err != nil {
			return nil, err
		}
		slots = append(slots, s)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return slots, nil
}

// GetProjectSnapshot loads minimal fields from projects for the handover -> 6-month SLA bridge.
func (r *Repository) GetProjectSnapshot(ctx context.Context, db *sql.DB, projectID string) (companyName, siteAddress, projectType string, customerID *string, err error) {
	err = db.QueryRowContext(ctx, `
		SELECT company_name, site_address, project_type, customer_id
		FROM projects
		WHERE id = $1;`, projectID).Scan(&companyName, &siteAddress, &projectType, &customerID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", nil, ErrNotFound
	}
	return
}

// ListSlots returns PM visit slots for a contract.
func (r *Repository) ListSlots(ctx context.Context, db *sql.DB, amcID string) ([]AMCVisitSlot, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, amc_id, slot_seq, scheduled_date::TEXT, status, completed_at, notes, created_at
		FROM amc_visit_slots
		WHERE amc_id = $1
		ORDER BY slot_seq ASC;`, amcID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AMCVisitSlot, 0)
	for rows.Next() {
		var s AMCVisitSlot
		if err := rows.Scan(&s.ID, &s.AMCID, &s.SlotSeq, &s.ScheduledDate, &s.Status, &s.CompletedAt, &s.Notes, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// ListBills returns billing entries for a contract.
func (r *Repository) ListBills(ctx context.Context, db *sql.DB, amcID string) ([]AMCBill, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, amc_id, bill_number, period_start::TEXT, period_end::TEXT, due_date::TEXT,
		       amount, paid_amount, status, invoice_ref, notes, created_at, updated_at
		FROM amc_bills
		WHERE amc_id = $1
		ORDER BY due_date ASC;`, amcID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AMCBill, 0)
	for rows.Next() {
		var b AMCBill
		if err := rows.Scan(
			&b.ID, &b.AMCID, &b.BillNumber, &b.PeriodStart, &b.PeriodEnd, &b.DueDate,
			&b.Amount, &b.PaidAmount, &b.Status, &b.InvoiceRef, &b.Notes, &b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// ListVisits lists unified site visits optionally filtered by amcID or projectID or status.
func (r *Repository) ListVisits(ctx context.Context, db *sql.DB, amcID, projectID, status string) ([]SiteVisit, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, visit_number, visit_type, project_id, amc_id, amc_slot_id, ticket_id,
		       assigned_staff_id, assigned_staff_name, site_address, scheduled_date::TEXT,
		       status, check_in_at, check_out_at, findings, work_done, customer_signed_by,
		       photo_keys, created_by, created_at, updated_at
		FROM site_visits
		WHERE ($1 = '' OR amc_id::TEXT = $1)
		  AND ($2 = '' OR project_id::TEXT = $2)
		  AND ($3 = '' OR status = $3)
		ORDER BY scheduled_date DESC, created_at DESC;`, amcID, projectID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]SiteVisit, 0)
	for rows.Next() {
		v, err := scanVisit(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// GetVisitByID loads a single site visit.
func (r *Repository) GetVisitByID(ctx context.Context, db *sql.DB, id string) (*SiteVisit, error) {
	row := db.QueryRowContext(ctx, `
		SELECT id, visit_number, visit_type, project_id, amc_id, amc_slot_id, ticket_id,
		       assigned_staff_id, assigned_staff_name, site_address, scheduled_date::TEXT,
		       status, check_in_at, check_out_at, findings, work_done, customer_signed_by,
		       photo_keys, created_by, created_at, updated_at
		FROM site_visits
		WHERE id = $1;`, id)
	v, err := scanVisitRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &v, err
}

// CreateVisit inserts a unified site visit.
func (r *Repository) CreateVisit(ctx context.Context, db *sql.DB, v *SiteVisit) error {
	photos, _ := json.Marshal(v.PhotoKeys)
	return db.QueryRowContext(ctx, `
		INSERT INTO site_visits (
			visit_number, visit_type, project_id, amc_id, amc_slot_id, ticket_id,
			assigned_staff_id, assigned_staff_name, site_address, scheduled_date,
			status, photo_keys, created_by, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10::DATE,
			'SCHEDULED', $11::jsonb, $12, NOW(), NOW()
		)
		RETURNING id, scheduled_date::TEXT, status, created_at, updated_at;`,
		v.VisitNumber, v.VisitType, v.ProjectID, v.AMCID, v.AMCSlotID, v.TicketID,
		v.AssignedStaffID, v.AssignedStaffName, v.SiteAddress, v.ScheduledDate,
		string(photos), v.CreatedBy,
	).Scan(&v.ID, &v.ScheduledDate, &v.Status, &v.CreatedAt, &v.UpdatedAt)
}

// CompleteVisit marks a site visit COMPLETED and explicitly closes its linked amc_visit_slots row if set.
func (r *Repository) CompleteVisit(ctx context.Context, db *sql.DB, visitID string, req CompleteVisitRequest) (*SiteVisit, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	photos := req.PhotoKeys
	if photos == nil {
		photos = []string{}
	}
	photoBytes, _ := json.Marshal(photos)

	row := tx.QueryRowContext(ctx, `
		UPDATE site_visits
		SET status = 'COMPLETED',
		    check_out_at = NOW(),
		    findings = $2,
		    work_done = $3,
		    customer_signed_by = $4,
		    photo_keys = $5::jsonb,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id, visit_number, visit_type, project_id, amc_id, amc_slot_id, ticket_id,
		          assigned_staff_id, assigned_staff_name, site_address, scheduled_date::TEXT,
		          status, check_in_at, check_out_at, findings, work_done, customer_signed_by,
		          photo_keys, created_by, created_at, updated_at;`,
		visitID, req.Findings, req.WorkDone, req.CustomerSignedBy, string(photoBytes))
	v, err := scanVisitRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if v.AMCSlotID != nil && *v.AMCSlotID != "" {
		if _, err := tx.ExecContext(ctx, `
			UPDATE amc_visit_slots
			SET status = 'COMPLETED', completed_at = NOW()
			WHERE id = $1;`, *v.AMCSlotID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &v, nil
}

// ListVisitParts returns parts consumed on a site visit.
func (r *Repository) ListVisitParts(ctx context.Context, db *sql.DB, visitID string) ([]SiteVisitPart, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, visit_id, variant_id, description, serial_number, qty, unit_cost, unit_price, is_billable, created_at
		FROM site_visit_parts
		WHERE visit_id = $1
		ORDER BY created_at ASC;`, visitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]SiteVisitPart, 0)
	for rows.Next() {
		var p SiteVisitPart
		if err := rows.Scan(&p.ID, &p.VisitID, &p.VariantID, &p.Description, &p.SerialNumber, &p.Qty, &p.UnitCost, &p.UnitPrice, &p.IsBillable, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// AddVisitPart records a part consumed during a site visit.
func (r *Repository) AddVisitPart(ctx context.Context, db *sql.DB, p *SiteVisitPart) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO site_visit_parts (visit_id, variant_id, description, serial_number, qty, unit_cost, unit_price, is_billable, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		RETURNING id, created_at;`,
		p.VisitID, p.VariantID, p.Description, p.SerialNumber, p.Qty, p.UnitCost, p.UnitPrice, p.IsBillable,
	).Scan(&p.ID, &p.CreatedAt)
}

// ListVisitExpenses returns field expenses for a site visit (including REVERSED entries).
func (r *Repository) ListVisitExpenses(ctx context.Context, db *sql.DB, visitID string) ([]SiteVisitExpense, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, visit_id, category, amount, description, receipt_key, status,
		       submitted_by, approved_by, reversed_by_id, reversed_reason, reversed_at,
		       created_at, updated_at
		FROM site_visit_expenses
		WHERE visit_id = $1
		ORDER BY created_at DESC;`, visitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]SiteVisitExpense, 0)
	for rows.Next() {
		var e SiteVisitExpense
		if err := rows.Scan(
			&e.ID, &e.VisitID, &e.Category, &e.Amount, &e.Description, &e.ReceiptKey, &e.Status,
			&e.SubmittedBy, &e.ApprovedBy, &e.ReversedByID, &e.ReversedReason, &e.ReversedAt,
			&e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// AddVisitExpense records a field expense.
func (r *Repository) AddVisitExpense(ctx context.Context, db *sql.DB, e *SiteVisitExpense) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO site_visit_expenses (visit_id, category, amount, description, receipt_key, status, submitted_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'SUBMITTED', $6, NOW(), NOW())
		RETURNING id, status, created_at, updated_at;`,
		e.VisitID, e.Category, e.Amount, e.Description, e.ReceiptKey, e.SubmittedBy,
	).Scan(&e.ID, &e.Status, &e.CreatedAt, &e.UpdatedAt)
}

// ReverseVisitExpense marks a field expense REVERSED without deleting it.
func (r *Repository) ReverseVisitExpense(ctx context.Context, db *sql.DB, visitID, expenseID, actorID, reason string) (*SiteVisitExpense, error) {
	var e SiteVisitExpense
	err := db.QueryRowContext(ctx, `
		UPDATE site_visit_expenses
		SET status = 'REVERSED', reversed_by_id = $1, reversed_reason = $2, reversed_at = NOW(), updated_at = NOW()
		WHERE id = $3 AND visit_id = $4 AND status <> 'REVERSED'
		RETURNING id, visit_id, category, amount, description, receipt_key, status,
		          submitted_by, approved_by, reversed_by_id, reversed_reason, reversed_at,
		          created_at, updated_at;`,
		actorID, reason, expenseID, visitID,
	).Scan(
		&e.ID, &e.VisitID, &e.Category, &e.Amount, &e.Description, &e.ReceiptKey, &e.Status,
		&e.SubmittedBy, &e.ApprovedBy, &e.ReversedByID, &e.ReversedReason, &e.ReversedAt,
		&e.CreatedAt, &e.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &e, err
}

// ListTickets lists support tickets optionally filtered by amcID or status.
func (r *Repository) ListTickets(ctx context.Context, db *sql.DB, amcID, status string) ([]SupportTicket, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, ticket_number, project_id, amc_id, serial_number, subject, description,
		       priority, status, customer_name, customer_phone, assigned_staff_id,
		       assigned_staff_name, sla_due_at, resolved_at, resolution_note, created_at, updated_at
		FROM support_tickets
		WHERE ($1 = '' OR amc_id::TEXT = $1)
		  AND ($2 = '' OR status = $2)
		ORDER BY created_at DESC;`, amcID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]SupportTicket, 0)
	for rows.Next() {
		var t SupportTicket
		if err := rows.Scan(
			&t.ID, &t.TicketNumber, &t.ProjectID, &t.AMCID, &t.SerialNumber, &t.Subject, &t.Description,
			&t.Priority, &t.Status, &t.CustomerName, &t.CustomerPhone, &t.AssignedStaffID,
			&t.AssignedStaffName, &t.SLADueAt, &t.ResolvedAt, &t.ResolutionNote, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// FindRecentLinkBySerial attempts to auto-link a ticket to the latest site visit's project/AMC using serial_number.
func (r *Repository) FindRecentLinkBySerial(ctx context.Context, db *sql.DB, serial string) (projectID, amcID *string) {
	if serial == "" {
		return nil, nil
	}
	var pID, aID *string
	_ = db.QueryRowContext(ctx, `
		SELECT sv.project_id, sv.amc_id
		FROM site_visit_parts p
		JOIN site_visits sv ON sv.id = p.visit_id
		WHERE p.serial_number = $1
		ORDER BY p.created_at DESC
		LIMIT 1;`, serial).Scan(&pID, &aID)
	return pID, aID
}

// CreateTicket inserts a new support ticket.
func (r *Repository) CreateTicket(ctx context.Context, db *sql.DB, t *SupportTicket) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO support_tickets (
			ticket_number, project_id, amc_id, serial_number, subject, description,
			priority, status, customer_name, customer_phone, sla_due_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, 'OPEN', $8, $9, $10, NOW(), NOW()
		)
		RETURNING id, status, created_at, updated_at;`,
		t.TicketNumber, t.ProjectID, t.AMCID, t.SerialNumber, t.Subject, t.Description,
		t.Priority, t.CustomerName, t.CustomerPhone, t.SLADueAt,
	).Scan(&t.ID, &t.Status, &t.CreatedAt, &t.UpdatedAt)
}

// UpdateTicket edits ticket status, priority, assignee, or resolution note.
func (r *Repository) UpdateTicket(ctx context.Context, db *sql.DB, ticketID string, req UpdateTicketRequest) (*SupportTicket, error) {
	var t SupportTicket
	err := db.QueryRowContext(ctx, `
		UPDATE support_tickets
		SET status = COALESCE($2, status),
		    priority = COALESCE($3, priority),
		    assigned_staff_id = COALESCE($4, assigned_staff_id),
		    assigned_staff_name = COALESCE($5, assigned_staff_name),
		    resolution_note = COALESCE($6, resolution_note),
		    resolved_at = CASE WHEN COALESCE($2, status) IN ('RESOLVED', 'CLOSED') AND resolved_at IS NULL THEN NOW() ELSE resolved_at END,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id, ticket_number, project_id, amc_id, serial_number, subject, description,
		          priority, status, customer_name, customer_phone, assigned_staff_id,
		          assigned_staff_name, sla_due_at, resolved_at, resolution_note, created_at, updated_at;`,
		ticketID, req.Status, req.Priority, req.AssignedStaffID, req.AssignedStaffName, req.ResolutionNote,
	).Scan(
		&t.ID, &t.TicketNumber, &t.ProjectID, &t.AMCID, &t.SerialNumber, &t.Subject, &t.Description,
		&t.Priority, &t.Status, &t.CustomerName, &t.CustomerPhone, &t.AssignedStaffID,
		&t.AssignedStaffName, &t.SLADueAt, &t.ResolvedAt, &t.ResolutionNote, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &t, err
}

type scannable interface {
	Scan(dest ...interface{}) error
}

func scanVisit(rows *sql.Rows) (SiteVisit, error) {
	return scanVisitRow(rows)
}

func scanVisitRow(row scannable) (SiteVisit, error) {
	var v SiteVisit
	var rawPhotos []byte
	err := row.Scan(
		&v.ID, &v.VisitNumber, &v.VisitType, &v.ProjectID, &v.AMCID, &v.AMCSlotID, &v.TicketID,
		&v.AssignedStaffID, &v.AssignedStaffName, &v.SiteAddress, &v.ScheduledDate,
		&v.Status, &v.CheckInAt, &v.CheckOutAt, &v.Findings, &v.WorkDone, &v.CustomerSignedBy,
		&rawPhotos, &v.CreatedBy, &v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		return v, err
	}
	v.PhotoKeys = make([]string, 0)
	if len(rawPhotos) > 0 {
		_ = json.Unmarshal(rawPhotos, &v.PhotoKeys)
	}
	return v, nil
}

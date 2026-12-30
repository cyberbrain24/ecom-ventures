package projects

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

var (
	ErrPortalDisabled = errors.New("client portal is not enabled for this project")
	ErrPortalLocked   = errors.New("client portal is locked after too many failed PIN attempts")
	ErrInvalidPIN     = errors.New("invalid client portal PIN")
)

// ListPurchaseOrders returns all POs and their line items for a project.
func (r *Repository) ListPurchaseOrders(ctx context.Context, db *sql.DB, projectID string) ([]PurchaseOrder, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, project_id, po_number, supplier_name, supplier_id, status,
		       total_amount, paid_amount, expected_date::TEXT, notes, created_by,
		       created_at, updated_at
		FROM project_purchase_orders
		WHERE project_id = $1
		ORDER BY created_at DESC;`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pos := make([]PurchaseOrder, 0)
	byID := make(map[string]int)
	for rows.Next() {
		var po PurchaseOrder
		if err := rows.Scan(
			&po.ID, &po.ProjectID, &po.PONumber, &po.SupplierName, &po.SupplierID, &po.Status,
			&po.TotalAmount, &po.PaidAmount, &po.ExpectedDate, &po.Notes, &po.CreatedBy,
			&po.CreatedAt, &po.UpdatedAt,
		); err != nil {
			return nil, err
		}
		po.Items = make([]PurchaseOrderItem, 0)
		byID[po.ID] = len(pos)
		pos = append(pos, po)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(pos) == 0 {
		return pos, nil
	}

	itemRows, err := db.QueryContext(ctx, `
		SELECT poi.id, poi.po_id, poi.item_id, pi.description, poi.qty, poi.unit_cost, poi.line_total, poi.received_qty, poi.created_at
		FROM project_purchase_order_items poi
		JOIN project_purchase_orders po ON po.id = poi.po_id
		JOIN project_items pi ON pi.id = poi.item_id
		WHERE po.project_id = $1
		ORDER BY poi.created_at ASC;`, projectID)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var it PurchaseOrderItem
		if err := itemRows.Scan(&it.ID, &it.POID, &it.ItemID, &it.Description, &it.Qty, &it.UnitCost, &it.LineTotal, &it.ReceivedQty, &it.CreatedAt); err != nil {
			return nil, err
		}
		if idx, ok := byID[it.POID]; ok {
			pos[idx].Items = append(pos[idx].Items, it)
		}
	}
	return pos, itemRows.Err()
}

// CreatePurchaseOrder creates a partial or full PO inside a transaction with over-order checks.
func (r *Repository) CreatePurchaseOrder(ctx context.Context, db *sql.DB, po *PurchaseOrder, managerOverride bool) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var total float64
	for i := range po.Items {
		line := &po.Items[i]
		var itemQty, wastePct, alreadyOrdered float64
		err := tx.QueryRowContext(ctx, `
			SELECT qty, waste_pct,
			       COALESCE((
			           SELECT SUM(poi.qty)
			           FROM project_purchase_order_items poi
			           JOIN project_purchase_orders p2 ON p2.id = poi.po_id
			           WHERE poi.item_id = pi.id AND p2.status <> 'CANCELLED'
			       ), 0)
			FROM project_items pi
			WHERE pi.id = $1 AND pi.project_id = $2;`,
			line.ItemID, po.ProjectID,
		).Scan(&itemQty, &wastePct, &alreadyOrdered)
		if err != nil {
			return fmt.Errorf("projects: BOQ item not found for PO line: %w", err)
		}
		if err := ValidatePartialPOQty(itemQty, wastePct, alreadyOrdered, line.Qty, managerOverride); err != nil {
			return err
		}
		if line.UnitCost < 0 {
			return errors.New("unit_cost cannot be negative")
		}
		line.LineTotal = line.Qty * line.UnitCost
		total += line.LineTotal
	}

	po.TotalAmount = total
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO project_purchase_orders (
			project_id, po_number, supplier_name, supplier_id, status,
			total_amount, paid_amount, expected_date, notes, created_by, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, 0, NULLIF($7, '')::DATE, $8, $9, NOW(), NOW()
		)
		RETURNING id, created_at, updated_at;`,
		po.ProjectID, po.PONumber, po.SupplierName, po.SupplierID, po.Status,
		po.TotalAmount, derefStr(po.ExpectedDate), po.Notes, po.CreatedBy,
	).Scan(&po.ID, &po.CreatedAt, &po.UpdatedAt); err != nil {
		return err
	}

	for i := range po.Items {
		line := &po.Items[i]
		line.POID = po.ID
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO project_purchase_order_items (po_id, item_id, qty, unit_cost, line_total, received_qty, created_at)
			VALUES ($1, $2, $3, $4, $5, 0, NOW())
			RETURNING id, created_at;`,
			line.POID, line.ItemID, line.Qty, line.UnitCost, line.LineTotal,
		).Scan(&line.ID, &line.CreatedAt); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// ListChallans returns per-project delivery/return/wastage challans with line items.
func (r *Repository) ListChallans(ctx context.Context, db *sql.DB, projectID string) ([]Challan, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, project_id, challan_seq, challan_number, direction,
		       challan_date::TEXT, received_by, vehicle_info, signed_file_key,
		       notes, created_by, created_at
		FROM project_challans
		WHERE project_id = $1
		ORDER BY challan_seq DESC;`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Challan, 0)
	byID := make(map[string]int)
	for rows.Next() {
		var c Challan
		if err := rows.Scan(
			&c.ID, &c.ProjectID, &c.ChallanSeq, &c.ChallanNumber, &c.Direction,
			&c.ChallanDate, &c.ReceivedBy, &c.VehicleInfo, &c.SignedFileKey,
			&c.Notes, &c.CreatedBy, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		c.Items = make([]ChallanItem, 0)
		byID[c.ID] = len(out)
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return out, nil
	}

	itemRows, err := db.QueryContext(ctx, `
		SELECT ci.id, ci.challan_id, ci.item_id, pi.description, ci.qty, ci.note
		FROM project_challan_items ci
		JOIN project_challans ch ON ch.id = ci.challan_id
		JOIN project_items pi ON pi.id = ci.item_id
		WHERE ch.project_id = $1
		ORDER BY ci.id ASC;`, projectID)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var it ChallanItem
		if err := itemRows.Scan(&it.ID, &it.ChallanID, &it.ItemID, &it.Description, &it.Qty, &it.Note); err != nil {
			return nil, err
		}
		if idx, ok := byID[it.ChallanID]; ok {
			out[idx].Items = append(out[idx].Items, it)
		}
	}
	return out, itemRows.Err()
}

// CreateChallan atomically numbers a challan (DC-1, DC-2...), checks over-delivery,
// and updates project_items.delivered_qty.
func (r *Repository) CreateChallan(ctx context.Context, db *sql.DB, c *Challan, managerOverride bool) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var nextSeq int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(challan_seq), 0) + 1
		FROM project_challans
		WHERE project_id = $1;`, c.ProjectID).Scan(&nextSeq); err != nil {
		return err
	}
	c.ChallanSeq = nextSeq
	c.ChallanNumber = FormatChallanNumber(nextSeq)

	if err := tx.QueryRowContext(ctx, `
		INSERT INTO project_challans (
			project_id, challan_seq, challan_number, direction, challan_date,
			received_by, vehicle_info, signed_file_key, notes, created_by, created_at
		) VALUES (
			$1, $2, $3, $4, COALESCE(NULLIF($5, '')::DATE, CURRENT_DATE),
			$6, $7, $8, $9, $10, NOW()
		)
		RETURNING id, challan_date::TEXT, created_at;`,
		c.ProjectID, c.ChallanSeq, c.ChallanNumber, c.Direction, c.ChallanDate,
		c.ReceivedBy, c.VehicleInfo, c.SignedFileKey, c.Notes, c.CreatedBy,
	).Scan(&c.ID, &c.ChallanDate, &c.CreatedAt); err != nil {
		return err
	}

	for i := range c.Items {
		line := &c.Items[i]
		line.ChallanID = c.ID
		var itemQty, wastePct, deliveredQty float64
		if err := tx.QueryRowContext(ctx, `
			SELECT qty, waste_pct, delivered_qty
			FROM project_items
			WHERE id = $1 AND project_id = $2
			FOR UPDATE;`, line.ItemID, c.ProjectID).Scan(&itemQty, &wastePct, &deliveredQty); err != nil {
			return fmt.Errorf("projects: BOQ item not found for challan line: %w", err)
		}
		if err := ValidateChallanDeliveryQty(itemQty, wastePct, deliveredQty, line.Qty, c.Direction, managerOverride); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO project_challan_items (challan_id, item_id, qty, note)
			VALUES ($1, $2, $3, $4)
			RETURNING id;`, line.ChallanID, line.ItemID, line.Qty, line.Note).Scan(&line.ID); err != nil {
			return err
		}
		delta := line.Qty
		if c.Direction == ChallanReturn || c.Direction == ChallanWastage {
			delta = -line.Qty
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE project_items SET delivered_qty = GREATEST(0, delivered_qty + $1), updated_at = NOW()
			WHERE id = $2 AND project_id = $3;`, delta, line.ItemID, c.ProjectID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// ListMilestones returns payment milestones for a project.
func (r *Repository) ListMilestones(ctx context.Context, db *sql.DB, projectID string) ([]PaymentMilestone, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, project_id, stage, label, due_amount, paid_amount, due_date::TEXT,
		       invoice_ref, status, notes, sort_order, created_at, updated_at
		FROM project_payment_milestones
		WHERE project_id = $1
		ORDER BY sort_order ASC, created_at ASC;`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]PaymentMilestone, 0)
	for rows.Next() {
		var m PaymentMilestone
		if err := rows.Scan(
			&m.ID, &m.ProjectID, &m.Stage, &m.Label, &m.DueAmount, &m.PaidAmount, &m.DueDate,
			&m.InvoiceRef, &m.Status, &m.Notes, &m.SortOrder, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// CreateMilestone inserts a payment milestone.
func (r *Repository) CreateMilestone(ctx context.Context, db *sql.DB, m *PaymentMilestone) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO project_payment_milestones (
			project_id, stage, label, due_amount, paid_amount, due_date,
			invoice_ref, status, notes, sort_order, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, 0, NULLIF($5, '')::DATE,
			$6, 'PENDING', $7,
			(SELECT COALESCE(MAX(sort_order), -1) + 1 FROM project_payment_milestones WHERE project_id = $1),
			NOW(), NOW()
		)
		RETURNING id, sort_order, status, created_at, updated_at;`,
		m.ProjectID, m.Stage, m.Label, m.DueAmount, derefStr(m.DueDate),
		m.InvoiceRef, m.Notes,
	).Scan(&m.ID, &m.SortOrder, &m.Status, &m.CreatedAt, &m.UpdatedAt)
}

// RecordMilestonePayment records a payment against a milestone and updates status.
func (r *Repository) RecordMilestonePayment(ctx context.Context, db *sql.DB, projectID, milestoneID string, amount float64, invoiceRef, notes string) (*PaymentMilestone, error) {
	var m PaymentMilestone
	err := db.QueryRowContext(ctx, `
		UPDATE project_payment_milestones
		SET paid_amount = paid_amount + $1,
		    invoice_ref = CASE WHEN $2 <> '' THEN $2 ELSE invoice_ref END,
		    notes = CASE WHEN $3 <> '' THEN $3 ELSE notes END,
		    status = CASE
		        WHEN paid_amount + $1 >= due_amount THEN 'PAID'
		        WHEN paid_amount + $1 > 0 THEN 'PARTIAL'
		        ELSE 'PENDING'
		    END,
		    updated_at = NOW()
		WHERE id = $4 AND project_id = $5
		RETURNING id, project_id, stage, label, due_amount, paid_amount, due_date::TEXT,
		          invoice_ref, status, notes, sort_order, created_at, updated_at;`,
		amount, invoiceRef, notes, milestoneID, projectID,
	).Scan(
		&m.ID, &m.ProjectID, &m.Stage, &m.Label, &m.DueAmount, &m.PaidAmount, &m.DueDate,
		&m.InvoiceRef, &m.Status, &m.Notes, &m.SortOrder, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ListInstallLogs returns daily installation logs ordered newest first.
func (r *Repository) ListInstallLogs(ctx context.Context, db *sql.DB, projectID string) ([]InstallLog, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, project_id, log_date::TEXT, headcount, progress_pct, work_done, blocker_note,
		       photo_keys, created_by, created_at, updated_at
		FROM project_install_logs
		WHERE project_id = $1
		ORDER BY log_date DESC;`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]InstallLog, 0)
	for rows.Next() {
		var l InstallLog
		var rawPhotos []byte
		if err := rows.Scan(
			&l.ID, &l.ProjectID, &l.LogDate, &l.Headcount, &l.ProgressPct, &l.WorkDone, &l.BlockerNote,
			&rawPhotos, &l.CreatedBy, &l.CreatedAt, &l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		l.PhotoKeys = make([]string, 0)
		if len(rawPhotos) > 0 {
			_ = json.Unmarshal(rawPhotos, &l.PhotoKeys)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// GetMaxInstallProgress returns the highest recorded progress_pct excluding a specific date.
func (r *Repository) GetMaxInstallProgress(ctx context.Context, db *sql.DB, projectID, excludeDate string) (float64, error) {
	var maxPct float64
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(progress_pct), 0)
		FROM project_install_logs
		WHERE project_id = $1 AND log_date::TEXT <> $2;`, projectID, excludeDate).Scan(&maxPct)
	return maxPct, err
}

// UpsertInstallLog creates or updates the daily installation log for (project_id, log_date).
func (r *Repository) UpsertInstallLog(ctx context.Context, db *sql.DB, l *InstallLog) error {
	photoBytes, err := json.Marshal(l.PhotoKeys)
	if err != nil {
		photoBytes = []byte("[]")
	}
	return db.QueryRowContext(ctx, `
		INSERT INTO project_install_logs (
			project_id, log_date, headcount, progress_pct, work_done, blocker_note, photo_keys, created_by, created_at, updated_at
		) VALUES (
			$1, $2::DATE, $3, $4, $5, $6, $7::jsonb, $8, NOW(), NOW()
		)
		ON CONFLICT (project_id, log_date) DO UPDATE SET
			headcount = EXCLUDED.headcount,
			progress_pct = EXCLUDED.progress_pct,
			work_done = EXCLUDED.work_done,
			blocker_note = EXCLUDED.blocker_note,
			photo_keys = EXCLUDED.photo_keys,
			updated_at = NOW()
		RETURNING id, log_date::TEXT, created_at, updated_at;`,
		l.ProjectID, l.LogDate, l.Headcount, l.ProgressPct, l.WorkDone, l.BlockerNote, string(photoBytes), l.CreatedBy,
	).Scan(&l.ID, &l.LogDate, &l.CreatedAt, &l.UpdatedAt)
}

// ListExpenses returns all expenses including REVERSED entries for full audit visibility.
func (r *Repository) ListExpenses(ctx context.Context, db *sql.DB, projectID string) ([]ProjectExpense, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, project_id, category, amount, expense_date::TEXT, description, receipt_key,
		       status, submitted_by, approved_by, reversed_by_id, reversed_reason, reversed_at,
		       created_at, updated_at
		FROM project_expenses
		WHERE project_id = $1
		ORDER BY expense_date DESC, created_at DESC;`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ProjectExpense, 0)
	for rows.Next() {
		var e ProjectExpense
		if err := rows.Scan(
			&e.ID, &e.ProjectID, &e.Category, &e.Amount, &e.ExpenseDate, &e.Description, &e.ReceiptKey,
			&e.Status, &e.SubmittedBy, &e.ApprovedBy, &e.ReversedByID, &e.ReversedReason, &e.ReversedAt,
			&e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// CreateExpense inserts a new field/site expense.
func (r *Repository) CreateExpense(ctx context.Context, db *sql.DB, e *ProjectExpense) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO project_expenses (
			project_id, category, amount, expense_date, description, receipt_key,
			status, submitted_by, created_at, updated_at
		) VALUES (
			$1, $2, $3, COALESCE(NULLIF($4, '')::DATE, CURRENT_DATE), $5, $6,
			'SUBMITTED', $7, NOW(), NOW()
		)
		RETURNING id, expense_date::TEXT, status, created_at, updated_at;`,
		e.ProjectID, e.Category, e.Amount, e.ExpenseDate, e.Description, e.ReceiptKey, e.SubmittedBy,
	).Scan(&e.ID, &e.ExpenseDate, &e.Status, &e.CreatedAt, &e.UpdatedAt)
}

// ApproveExpense marks a submitted/verified expense as APPROVED.
func (r *Repository) ApproveExpense(ctx context.Context, db *sql.DB, projectID, expenseID, actorID string) (*ProjectExpense, error) {
	var e ProjectExpense
	err := db.QueryRowContext(ctx, `
		UPDATE project_expenses
		SET status = 'APPROVED', approved_by = $1, updated_at = NOW()
		WHERE id = $2 AND project_id = $3 AND status <> 'REVERSED'
		RETURNING id, project_id, category, amount, expense_date::TEXT, description, receipt_key,
		          status, submitted_by, approved_by, reversed_by_id, reversed_reason, reversed_at,
		          created_at, updated_at;`,
		actorID, expenseID, projectID,
	).Scan(
		&e.ID, &e.ProjectID, &e.Category, &e.Amount, &e.ExpenseDate, &e.Description, &e.ReceiptKey,
		&e.Status, &e.SubmittedBy, &e.ApprovedBy, &e.ReversedByID, &e.ReversedReason, &e.ReversedAt,
		&e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// ReverseExpense marks an expense REVERSED with reason (never deletes financial records).
func (r *Repository) ReverseExpense(ctx context.Context, db *sql.DB, projectID, expenseID, actorID, reason string) (*ProjectExpense, error) {
	var e ProjectExpense
	err := db.QueryRowContext(ctx, `
		UPDATE project_expenses
		SET status = 'REVERSED', reversed_by_id = $1, reversed_reason = $2, reversed_at = NOW(), updated_at = NOW()
		WHERE id = $3 AND project_id = $4 AND status <> 'REVERSED'
		RETURNING id, project_id, category, amount, expense_date::TEXT, description, receipt_key,
		          status, submitted_by, approved_by, reversed_by_id, reversed_reason, reversed_at,
		          created_at, updated_at;`,
		actorID, reason, expenseID, projectID,
	).Scan(
		&e.ID, &e.ProjectID, &e.Category, &e.Amount, &e.ExpenseDate, &e.Description, &e.ReceiptKey,
		&e.Status, &e.SubmittedBy, &e.ApprovedBy, &e.ReversedByID, &e.ReversedReason, &e.ReversedAt,
		&e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// ListFiles returns R2 file metadata attached to a project.
func (r *Repository) ListFiles(ctx context.Context, db *sql.DB, projectID string, clientOnly bool) ([]ProjectFile, error) {
	query := `
		SELECT id, project_id, category, title, file_key, mime_type, size_bytes, is_client_visible, uploaded_by, created_at
		FROM project_files
		WHERE project_id = $1 AND ($2 = FALSE OR is_client_visible = TRUE)
		ORDER BY created_at DESC;`
	rows, err := db.QueryContext(ctx, query, projectID, clientOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ProjectFile, 0)
	for rows.Next() {
		var f ProjectFile
		if err := rows.Scan(&f.ID, &f.ProjectID, &f.Category, &f.Title, &f.FileKey, &f.MimeType, &f.SizeBytes, &f.IsClientVisible, &f.UploadedBy, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// AddFile attaches an R2 file metadata record.
func (r *Repository) AddFile(ctx context.Context, db *sql.DB, f *ProjectFile) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO project_files (project_id, category, title, file_key, mime_type, size_bytes, is_client_visible, uploaded_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		RETURNING id, created_at;`,
		f.ProjectID, f.Category, f.Title, f.FileKey, f.MimeType, f.SizeBytes, f.IsClientVisible, f.UploadedBy,
	).Scan(&f.ID, &f.CreatedAt)
}

// DeleteFile removes a file metadata row.
func (r *Repository) DeleteFile(ctx context.Context, db *sql.DB, projectID, fileID string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM project_files WHERE id = $1 AND project_id = $2;`, fileID, projectID)
	return err
}

// ListPortalMessages returns time-ordered messages on the client portal.
func (r *Repository) ListPortalMessages(ctx context.Context, db *sql.DB, projectID string) ([]PortalMessage, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, project_id, sender_type, sender_name, message_type, body, created_at
		FROM project_portal_messages
		WHERE project_id = $1
		ORDER BY created_at ASC;`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]PortalMessage, 0)
	for rows.Next() {
		var m PortalMessage
		if err := rows.Scan(&m.ID, &m.ProjectID, &m.SenderType, &m.SenderName, &m.MessageType, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// AddPortalMessage appends a message to the portal thread.
func (r *Repository) AddPortalMessage(ctx context.Context, db *sql.DB, m *PortalMessage) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO project_portal_messages (project_id, sender_type, sender_name, message_type, body, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, created_at;`,
		m.ProjectID, m.SenderType, m.SenderName, m.MessageType, m.Body,
	).Scan(&m.ID, &m.CreatedAt)
}

// UpdatePortalConfig sets portal enabled flag and optionally replaces the PIN hash (resetting lockouts).
func (r *Repository) UpdatePortalConfig(ctx context.Context, db *sql.DB, projectID string, enabled bool, pinHash string) error {
	if pinHash != "" {
		_, err := db.ExecContext(ctx, `
			UPDATE projects
			SET portal_enabled = $1, portal_pin_hash = $2, portal_failed_attempts = 0, portal_locked_at = NULL, updated_at = NOW()
			WHERE id = $3;`, enabled, pinHash, projectID)
		return err
	}
	_, err := db.ExecContext(ctx, `
		UPDATE projects
		SET portal_enabled = $1, portal_failed_attempts = 0, portal_locked_at = NULL, updated_at = NOW()
		WHERE id = $2;`, enabled, projectID)
	return err
}

// GetPortalAuthByNumber returns a project and its PIN hash for public portal verification.
func (r *Repository) GetPortalAuthByNumber(ctx context.Context, db *sql.DB, projectNumber string) (*Project, string, error) {
	var p Project
	var pinHash string
	err := db.QueryRowContext(ctx, `
		SELECT id, project_number, name, project_type, status, company_name, site_address,
		       start_date::TEXT, deadline::TEXT, handover_date::TEXT,
		       portal_enabled, portal_pin_hash, portal_failed_attempts, portal_locked_at
		FROM projects
		WHERE project_number = $1;`, projectNumber).Scan(
		&p.ID, &p.ProjectNumber, &p.Name, &p.ProjectType, &p.Status, &p.CompanyName, &p.SiteAddress,
		&p.StartDate, &p.Deadline, &p.HandoverDate,
		&p.PortalEnabled, &pinHash, &p.PortalFailedAttempts, &p.PortalLockedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrProjectNotFound
	}
	return &p, pinHash, err
}

// RecordPortalAuthAttempt increments failed attempts (locking at 5) or resets on success.
func (r *Repository) RecordPortalAuthAttempt(ctx context.Context, db *sql.DB, projectID string, success bool) {
	if success {
		_, _ = db.ExecContext(ctx, `
			UPDATE projects SET portal_failed_attempts = 0, portal_locked_at = NULL WHERE id = $1;`, projectID)
		return
	}
	_, _ = db.ExecContext(ctx, `
		UPDATE projects
		SET portal_failed_attempts = portal_failed_attempts + 1,
		    portal_locked_at = CASE WHEN portal_failed_attempts + 1 >= $2 THEN NOW() ELSE portal_locked_at END
		WHERE id = $1;`, projectID, MaxPortalPinAttempts)
}

package projects

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrProjectNotFound  = errors.New("project not found")
	ErrDuplicateQuote   = errors.New("a project already exists for this quotation family")
	ErrProjectForbidden = errors.New("forbidden")
)

// Repository handles tenant-scoped SQL persistence for the projects module.
type Repository struct{}

// NewRepository constructs a projects SQL repository.
func NewRepository() *Repository {
	return &Repository{}
}

// ListProjects returns projects ordered by most recent update.
func (r *Repository) ListProjects(ctx context.Context, db *sql.DB, status string) ([]Project, error) {
	query := `
		SELECT id, project_number, quote_family_id, name, project_type, status,
		       customer_id, manager_id, company_name, company_address, site_address,
		       site_same_as_company, terms, contract_value, retention_pct,
		       start_date::TEXT, deadline::TEXT, handover_date::TEXT,
		       internal_notes, portal_enabled, portal_failed_attempts, portal_locked_at,
		       created_at, updated_at
		FROM projects
		WHERE ($1 = '' OR status = $1)
		ORDER BY updated_at DESC;`
	rows, err := db.QueryContext(ctx, query, status)
	if err != nil {
		return nil, fmt.Errorf("projects: list failed: %w", err)
	}
	defer rows.Close()

	out := make([]Project, 0)
	for rows.Next() {
		var p Project
		if err := rows.Scan(
			&p.ID, &p.ProjectNumber, &p.QuoteFamilyID, &p.Name, &p.ProjectType, &p.Status,
			&p.CustomerID, &p.ManagerID, &p.CompanyName, &p.CompanyAddress, &p.SiteAddress,
			&p.SiteSameAsCompany, &p.Terms, &p.ContractValue, &p.RetentionPct,
			&p.StartDate, &p.Deadline, &p.HandoverDate,
			&p.InternalNotes, &p.PortalEnabled, &p.PortalFailedAttempts, &p.PortalLockedAt,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("projects: scan failed: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetProjectByID loads a single project by ID.
func (r *Repository) GetProjectByID(ctx context.Context, db *sql.DB, id string) (*Project, error) {
	var p Project
	err := db.QueryRowContext(ctx, `
		SELECT id, project_number, quote_family_id, name, project_type, status,
		       customer_id, manager_id, company_name, company_address, site_address,
		       site_same_as_company, terms, contract_value, retention_pct,
		       start_date::TEXT, deadline::TEXT, handover_date::TEXT,
		       internal_notes, portal_enabled, portal_failed_attempts, portal_locked_at,
		       created_at, updated_at
		FROM projects
		WHERE id = $1;`, id).Scan(
		&p.ID, &p.ProjectNumber, &p.QuoteFamilyID, &p.Name, &p.ProjectType, &p.Status,
		&p.CustomerID, &p.ManagerID, &p.CompanyName, &p.CompanyAddress, &p.SiteAddress,
		&p.SiteSameAsCompany, &p.Terms, &p.ContractValue, &p.RetentionPct,
		&p.StartDate, &p.Deadline, &p.HandoverDate,
		&p.InternalNotes, &p.PortalEnabled, &p.PortalFailedAttempts, &p.PortalLockedAt,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("projects: get failed: %w", err)
	}
	return &p, nil
}

// FindByQuoteFamilyID returns an existing project ID for a quotation family if one exists.
func (r *Repository) FindByQuoteFamilyID(ctx context.Context, db *sql.DB, quoteFamilyID string) (string, error) {
	var id string
	err := db.QueryRowContext(ctx,
		`SELECT id FROM projects WHERE quote_family_id = $1 LIMIT 1;`,
		quoteFamilyID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// CreateProject inserts a new project row.
func (r *Repository) CreateProject(ctx context.Context, db *sql.DB, p *Project) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO projects (
			project_number, quote_family_id, name, project_type, status,
			customer_id, manager_id, company_name, company_address, site_address,
			site_same_as_company, terms, contract_value, retention_pct,
			start_date, deadline, internal_notes, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13, $14,
			NULLIF($15, '')::DATE, NULLIF($16, '')::DATE, $17, NOW(), NOW()
		)
		RETURNING id, created_at, updated_at;`,
		p.ProjectNumber, p.QuoteFamilyID, p.Name, p.ProjectType, p.Status,
		p.CustomerID, p.ManagerID, p.CompanyName, p.CompanyAddress, p.SiteAddress,
		p.SiteSameAsCompany, p.Terms, p.ContractValue, p.RetentionPct,
		derefStr(p.StartDate), derefStr(p.Deadline), p.InternalNotes,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

// UpdateProject persists project edits.
func (r *Repository) UpdateProject(ctx context.Context, db *sql.DB, p *Project) error {
	_, err := db.ExecContext(ctx, `
		UPDATE projects SET
			name = $2, project_type = $3, status = $4,
			company_name = $5, company_address = $6, site_address = $7,
			site_same_as_company = $8, terms = $9, contract_value = $10,
			retention_pct = $11, start_date = NULLIF($12, '')::DATE,
			deadline = NULLIF($13, '')::DATE, internal_notes = $14,
			updated_at = NOW()
		WHERE id = $1;`,
		p.ID, p.Name, p.ProjectType, p.Status,
		p.CompanyName, p.CompanyAddress, p.SiteAddress,
		p.SiteSameAsCompany, p.Terms, p.ContractValue,
		p.RetentionPct, derefStr(p.StartDate),
		derefStr(p.Deadline), p.InternalNotes,
	)
	return err
}

// GetTeamIDs returns assigned staff IDs for a project.
func (r *Repository) GetTeamIDs(ctx context.Context, db *sql.DB, projectID string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT staff_id::TEXT FROM project_team WHERE project_id = $1;`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ListContacts returns contacts ordered with main contact first.
func (r *Repository) ListContacts(ctx context.Context, db *sql.DB, projectID string) ([]ProjectContact, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, project_id, name, designation, phone, email, note, sort_order, created_at
		FROM project_contacts
		WHERE project_id = $1
		ORDER BY sort_order ASC, created_at ASC;`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ProjectContact, 0)
	for rows.Next() {
		var c ProjectContact
		if err := rows.Scan(&c.ID, &c.ProjectID, &c.Name, &c.Designation, &c.Phone, &c.Email, &c.Note, &c.SortOrder, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// AddContact appends a contact person to a project.
func (r *Repository) AddContact(ctx context.Context, db *sql.DB, c *ProjectContact) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO project_contacts (project_id, name, designation, phone, email, note, sort_order, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, (SELECT COALESCE(MAX(sort_order), -1) + 1 FROM project_contacts WHERE project_id = $1), NOW())
		RETURNING id, sort_order, created_at;`,
		c.ProjectID, c.Name, c.Designation, c.Phone, c.Email, c.Note,
	).Scan(&c.ID, &c.SortOrder, &c.CreatedAt)
}

// ListItems returns BOQ items for a project.
func (r *Repository) ListItems(ctx context.Context, db *sql.DB, projectID string) ([]ProjectItem, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, project_id, line_type, source, variant_id, description, brand, model,
		       unit, qty, waste_pct, quoted_unit_price, cost_unit_price, chosen_supplier_id,
		       delivered_qty, billed_qty, is_variation, variation_status, sort_order,
		       created_at, updated_at
		FROM project_items
		WHERE project_id = $1
		ORDER BY sort_order ASC, created_at ASC;`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ProjectItem, 0)
	for rows.Next() {
		var it ProjectItem
		if err := rows.Scan(
			&it.ID, &it.ProjectID, &it.LineType, &it.Source, &it.VariantID, &it.Description, &it.Brand, &it.Model,
			&it.Unit, &it.Qty, &it.WastePct, &it.QuotedUnitPrice, &it.CostUnitPrice, &it.ChosenSupplierID,
			&it.DeliveredQty, &it.BilledQty, &it.IsVariation, &it.VariationStatus, &it.SortOrder,
			&it.CreatedAt, &it.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// AddItem inserts a BOQ item line.
func (r *Repository) AddItem(ctx context.Context, db *sql.DB, it *ProjectItem) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO project_items (
			project_id, line_type, source, variant_id, description, brand, model,
			unit, qty, waste_pct, quoted_unit_price, cost_unit_price,
			is_variation, variation_status, sort_order, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12,
			$13, $14, (SELECT COALESCE(MAX(sort_order), -1) + 1 FROM project_items WHERE project_id = $1),
			NOW(), NOW()
		)
		RETURNING id, sort_order, created_at, updated_at;`,
		it.ProjectID, it.LineType, it.Source, it.VariantID, it.Description, it.Brand, it.Model,
		it.Unit, it.Qty, it.WastePct, it.QuotedUnitPrice, it.CostUnitPrice,
		it.IsVariation, it.VariationStatus,
	).Scan(&it.ID, &it.SortOrder, &it.CreatedAt, &it.UpdatedAt)
}

// ListSupplierQuotes returns all recorded supplier quotes for a project.
func (r *Repository) ListSupplierQuotes(ctx context.Context, db *sql.DB, projectID string) ([]SupplierQuote, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, project_id, item_id, supplier_name, supplier_id, unit_price, lead_time_days, is_chosen, note, created_at
		FROM project_supplier_quotes
		WHERE project_id = $1
		ORDER BY created_at DESC;`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]SupplierQuote, 0)
	for rows.Next() {
		var q SupplierQuote
		if err := rows.Scan(
			&q.ID, &q.ProjectID, &q.ItemID, &q.SupplierName, &q.SupplierID,
			&q.UnitPrice, &q.LeadTimeDays, &q.IsChosen, &q.Note, &q.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

// AddSupplierQuote appends a supplier quote to the price comparison matrix.
func (r *Repository) AddSupplierQuote(ctx context.Context, db *sql.DB, q *SupplierQuote) error {
	return db.QueryRowContext(ctx, `
		INSERT INTO project_supplier_quotes (project_id, item_id, supplier_name, supplier_id, unit_price, lead_time_days, note, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		RETURNING id, is_chosen, created_at;`,
		q.ProjectID, q.ItemID, q.SupplierName, q.SupplierID, q.UnitPrice, q.LeadTimeDays, q.Note,
	).Scan(&q.ID, &q.IsChosen, &q.CreatedAt)
}

// ChooseSupplierQuote marks one quote chosen for an item and copies its unit price onto project_items.
func (r *Repository) ChooseSupplierQuote(ctx context.Context, db *sql.DB, projectID, itemID, quoteID string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `UPDATE project_supplier_quotes SET is_chosen = FALSE WHERE project_id = $1 AND item_id = $2;`, projectID, itemID); err != nil {
		return err
	}
	var unitPrice float64
	var supplierID *string
	if err := tx.QueryRowContext(ctx, `
		UPDATE project_supplier_quotes SET is_chosen = TRUE
		WHERE id = $1 AND project_id = $2 AND item_id = $3
		RETURNING unit_price, supplier_id;`, quoteID, projectID, itemID).Scan(&unitPrice, &supplierID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE project_items SET cost_unit_price = $1, chosen_supplier_id = $2, updated_at = NOW()
		WHERE id = $3 AND project_id = $4;`, unitPrice, supplierID, itemID, projectID); err != nil {
		return err
	}
	return tx.Commit()
}

// LogActivity records an immutable audit event.
func (r *Repository) LogActivity(ctx context.Context, db *sql.DB, projectID, actorID, actorName, action, detail string) {
	_, _ = db.ExecContext(ctx, `
		INSERT INTO project_activity_log (project_id, actor_id, actor_name, action, detail, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW());`,
		projectID, actorID, actorName, action, detail,
	)
}

// ListActivity returns recent project activity entries.
func (r *Repository) ListActivity(ctx context.Context, db *sql.DB, projectID string) ([]ActivityEntry, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, project_id, actor_id, actor_name, action, detail, created_at
		FROM project_activity_log
		WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT 100;`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ActivityEntry, 0)
	for rows.Next() {
		var a ActivityEntry
		if err := rows.Scan(&a.ID, &a.ProjectID, &a.ActorID, &a.ActorName, &a.Action, &a.Detail, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

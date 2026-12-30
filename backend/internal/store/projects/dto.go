package projects

// CreateProjectRequest creates a new project (optionally converted from a quotation family).
type CreateProjectRequest struct {
	QuoteFamilyID     *string     `json:"quote_family_id,omitempty"`
	Name              string      `json:"name"`
	ProjectType       ProjectType `json:"project_type"`
	CustomerID        *string     `json:"customer_id,omitempty"`
	ManagerID         *string     `json:"manager_id,omitempty"`
	CompanyName       string      `json:"company_name"`
	CompanyAddress    string      `json:"company_address"`
	SiteAddress       string      `json:"site_address"`
	SiteSameAsCompany *bool       `json:"site_same_as_company,omitempty"`
	Terms             string      `json:"terms"`
	ContractValue     float64     `json:"contract_value"`
	RetentionPct      *float64    `json:"retention_pct,omitempty"`
	StartDate         *string     `json:"start_date,omitempty"`
	Deadline          *string     `json:"deadline,omitempty"`
	InternalNotes     string      `json:"internal_notes"`
}

// UpdateProjectRequest updates project plan, status, or addresses.
type UpdateProjectRequest struct {
	Name              *string        `json:"name,omitempty"`
	ProjectType       *ProjectType   `json:"project_type,omitempty"`
	Status            *ProjectStatus `json:"status,omitempty"`
	CompanyName       *string        `json:"company_name,omitempty"`
	CompanyAddress    *string        `json:"company_address,omitempty"`
	SiteAddress       *string        `json:"site_address,omitempty"`
	SiteSameAsCompany *bool          `json:"site_same_as_company,omitempty"`
	Terms             *string        `json:"terms,omitempty"`
	ContractValue     *float64       `json:"contract_value,omitempty"`
	RetentionPct      *float64       `json:"retention_pct,omitempty"`
	StartDate         *string        `json:"start_date,omitempty"`
	Deadline          *string        `json:"deadline,omitempty"`
	InternalNotes     *string        `json:"internal_notes,omitempty"`
}

// AddContactRequest adds a contact person to a project.
type AddContactRequest struct {
	Name        string `json:"name"`
	Designation string `json:"designation"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Note        string `json:"note"`
}

// AddItemRequest adds a BOQ / client requirement item to a project.
type AddItemRequest struct {
	LineType        ItemLineType `json:"line_type"`
	Source          ItemSource   `json:"source"`
	VariantID       *string      `json:"variant_id,omitempty"`
	Description     string       `json:"description"`
	Brand           string       `json:"brand"`
	Model           string       `json:"model"`
	Unit            string       `json:"unit"`
	Qty             float64      `json:"qty"`
	WastePct        float64      `json:"waste_pct"`
	QuotedUnitPrice float64      `json:"quoted_unit_price"`
	CostUnitPrice   float64      `json:"cost_unit_price"`
	IsVariation     bool         `json:"is_variation"`
}

// AddSupplierQuoteRequest records one supplier price offer for a BOQ item.
type AddSupplierQuoteRequest struct {
	ItemID       string  `json:"item_id"`
	SupplierName string  `json:"supplier_name"`
	SupplierID   *string `json:"supplier_id,omitempty"`
	UnitPrice    float64 `json:"unit_price"`
	LeadTimeDays int     `json:"lead_time_days"`
	Note         string  `json:"note"`
}

// CreatePOItemInput specifies one line inside a partial or full purchase order.
type CreatePOItemInput struct {
	ItemID   string  `json:"item_id"`
	Qty      float64 `json:"qty"`
	UnitCost float64 `json:"unit_cost"`
}

// CreatePORequest creates a partial or full supplier purchase order.
type CreatePORequest struct {
	SupplierName    string              `json:"supplier_name"`
	SupplierID      *string             `json:"supplier_id,omitempty"`
	ExpectedDate    *string             `json:"expected_date,omitempty"`
	Notes           string              `json:"notes"`
	ManagerOverride bool                `json:"manager_override"`
	Items           []CreatePOItemInput `json:"items"`
}

// CreateChallanItemInput specifies one BOQ line moved by a challan.
type CreateChallanItemInput struct {
	ItemID string  `json:"item_id"`
	Qty    float64 `json:"qty"`
	Note   string  `json:"note"`
}

// CreateChallanRequest records a per-project delivery, return, or wastage challan.
type CreateChallanRequest struct {
	Direction       ChallanDirection         `json:"direction"`
	ChallanDate     string                   `json:"challan_date"`
	ReceivedBy      string                   `json:"received_by"`
	VehicleInfo     string                   `json:"vehicle_info"`
	SignedFileKey   string                   `json:"signed_file_key"`
	Notes           string                   `json:"notes"`
	ManagerOverride bool                     `json:"manager_override"`
	Items           []CreateChallanItemInput `json:"items"`
}

// CreateMilestoneRequest adds a payment milestone to a project.
type CreateMilestoneRequest struct {
	Stage      MilestoneStage `json:"stage"`
	Label      string         `json:"label"`
	DueAmount  float64        `json:"due_amount"`
	DueDate    *string        `json:"due_date,omitempty"`
	InvoiceRef string         `json:"invoice_ref"`
	Notes      string         `json:"notes"`
}

// RecordMilestonePaymentRequest records a payment against a milestone.
type RecordMilestonePaymentRequest struct {
	Amount     float64 `json:"amount"`
	InvoiceRef string  `json:"invoice_ref"`
	Notes      string  `json:"notes"`
}

// UpsertInstallLogRequest creates or updates the daily installation log for a date.
type UpsertInstallLogRequest struct {
	LogDate         string   `json:"log_date"`
	Headcount       int      `json:"headcount"`
	ProgressPct     float64  `json:"progress_pct"`
	WorkDone        string   `json:"work_done"`
	BlockerNote     string   `json:"blocker_note"`
	PhotoKeys       []string `json:"photo_keys"`
	ManagerOverride bool     `json:"manager_override"`
}

// CreateExpenseRequest records a field/site expense.
type CreateExpenseRequest struct {
	Category    ExpenseCategory `json:"category"`
	Amount      float64         `json:"amount"`
	ExpenseDate string          `json:"expense_date"`
	Description string          `json:"description"`
	ReceiptKey  string          `json:"receipt_key"`
}

// ReverseExpenseRequest marks an expense as REVERSED without deleting it.
type ReverseExpenseRequest struct {
	Reason string `json:"reason"`
}

// AddProjectFileRequest attaches R2 file metadata to a project.
type AddProjectFileRequest struct {
	Category        string `json:"category"`
	Title           string `json:"title"`
	FileKey         string `json:"file_key"`
	MimeType        string `json:"mime_type"`
	SizeBytes       int64  `json:"size_bytes"`
	IsClientVisible bool   `json:"is_client_visible"`
}

// ConfigurePortalRequest enables/disables the client portal and optionally sets a 6-digit PIN.
type ConfigurePortalRequest struct {
	Enabled bool   `json:"enabled"`
	PIN     string `json:"pin"`
}

// PortalAccessRequest authenticates a client onto the no-login project portal.
type PortalAccessRequest struct {
	PIN string `json:"pin"`
}

// PostPortalMessageRequest adds a message to the project portal thread.
type PostPortalMessageRequest struct {
	PIN         string `json:"pin,omitempty"`
	SenderName  string `json:"sender_name"`
	MessageType string `json:"message_type"`
	Body        string `json:"body"`
}

package projects

import "time"

// ProjectType classifies the service/engineering vertical of a project.
type ProjectType string

const (
	ProjectTypeITSolutions ProjectType = "IT_SOLUTIONS"
	ProjectTypeCCTV        ProjectType = "CCTV"
	ProjectTypeNetwork     ProjectType = "NETWORK"
	ProjectTypeInterior    ProjectType = "INTERIOR"
	ProjectTypeElectrical  ProjectType = "ELECTRICAL"
	ProjectTypeSoftware    ProjectType = "SOFTWARE"
	ProjectTypeWebsite     ProjectType = "WEBSITE"
	ProjectTypeMixed       ProjectType = "MIXED"
)

// ProjectStatus represents the lifecycle state of a project.
type ProjectStatus string

const (
	StatusSurvey    ProjectStatus = "SURVEY"
	StatusPlanning  ProjectStatus = "PLANNING"
	StatusWorking   ProjectStatus = "WORKING"
	StatusTesting   ProjectStatus = "TESTING"
	StatusHandover  ProjectStatus = "HANDOVER"
	StatusSupport   ProjectStatus = "SUPPORT"
	StatusOnHold    ProjectStatus = "ON_HOLD"
	StatusCancelled ProjectStatus = "CANCELLED"
)

// ItemLineType distinguishes BOQ cost categories.
type ItemLineType string

const (
	LineMaterial    ItemLineType = "MATERIAL"
	LineLabor       ItemLineType = "LABOR"
	LineSubcontract ItemLineType = "SUBCONTRACT"
	LineLogistics   ItemLineType = "LOGISTICS"
	LineOther       ItemLineType = "OTHER"
)

// ItemSource identifies how a material item is procured.
type ItemSource string

const (
	SourceSupplier ItemSource = "SUPPLIER"
	SourceStock    ItemSource = "STOCK"
	SourceSiteBuy  ItemSource = "SITE_BUY"
)

// Project holds the master record for a client engineering/service project.
type Project struct {
	ID                   string        `json:"id"`
	ProjectNumber        string        `json:"project_number"`
	QuoteFamilyID        *string       `json:"quote_family_id,omitempty"`
	Name                 string        `json:"name"`
	ProjectType          ProjectType   `json:"project_type"`
	Status               ProjectStatus `json:"status"`
	CustomerID           *string       `json:"customer_id,omitempty"`
	ManagerID            *string       `json:"manager_id,omitempty"`
	CompanyName          string        `json:"company_name"`
	CompanyAddress       string        `json:"company_address"`
	SiteAddress          string        `json:"site_address"`
	SiteSameAsCompany    bool          `json:"site_same_as_company"`
	Terms                string        `json:"terms"`
	ContractValue        float64       `json:"contract_value"`
	RetentionPct         float64       `json:"retention_pct"`
	StartDate            *string       `json:"start_date,omitempty"`
	Deadline             *string       `json:"deadline,omitempty"`
	HandoverDate         *string       `json:"handover_date,omitempty"`
	InternalNotes        string        `json:"internal_notes,omitempty"`
	PortalEnabled        bool          `json:"portal_enabled"`
	PortalFailedAttempts int           `json:"portal_failed_attempts"`
	PortalLockedAt       *time.Time    `json:"portal_locked_at,omitempty"`
	CreatedAt            time.Time     `json:"created_at"`
	UpdatedAt            time.Time     `json:"updated_at"`
}

// ProjectContact stores a client-side contact person for a project.
type ProjectContact struct {
	ID          string    `json:"id"`
	ProjectID   string    `json:"project_id"`
	Name        string    `json:"name"`
	Designation string    `json:"designation"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email"`
	Note        string    `json:"note"`
	SortOrder   int       `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
}

// ProjectItem is one BOQ / client requirement line.
type ProjectItem struct {
	ID               string       `json:"id"`
	ProjectID        string       `json:"project_id"`
	LineType         ItemLineType `json:"line_type"`
	Source           ItemSource   `json:"source"`
	VariantID        *string      `json:"variant_id,omitempty"`
	Description      string       `json:"description"`
	Brand            string       `json:"brand"`
	Model            string       `json:"model"`
	Unit             string       `json:"unit"`
	Qty              float64      `json:"qty"`
	WastePct         float64      `json:"waste_pct"`
	QuotedUnitPrice  float64      `json:"quoted_unit_price"`
	CostUnitPrice    float64      `json:"cost_unit_price,omitempty"`
	ChosenSupplierID *string      `json:"chosen_supplier_id,omitempty"`
	DeliveredQty     float64      `json:"delivered_qty"`
	BilledQty        float64      `json:"billed_qty"`
	IsVariation      bool         `json:"is_variation"`
	VariationStatus  string       `json:"variation_status"`
	SortOrder        int          `json:"sort_order"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`
}

// SupplierQuote is one supplier price offer for a BOQ item.
type SupplierQuote struct {
	ID           string    `json:"id"`
	ProjectID    string    `json:"project_id"`
	ItemID       string    `json:"item_id"`
	SupplierName string    `json:"supplier_name"`
	SupplierID   *string   `json:"supplier_id,omitempty"`
	UnitPrice    float64   `json:"unit_price"`
	LeadTimeDays int       `json:"lead_time_days"`
	IsChosen     bool      `json:"is_chosen"`
	Note         string    `json:"note"`
	CreatedAt    time.Time `json:"created_at"`
}

// ActivityEntry records an immutable audit event on a project.
type ActivityEntry struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	ActorID   string    `json:"actor_id"`
	ActorName string    `json:"actor_name"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

// WorkflowStep represents one step of the 8-step guided project workflow.
type WorkflowStep struct {
	Number int    `json:"number"`
	Key    string `json:"key"`
	Label  string `json:"label"`
	Done   bool   `json:"done"`
	IsNext bool   `json:"is_next"`
}

// MoneyBar provides 3 unambiguous financial views for every project.
type MoneyBar struct {
	Quoted          float64 `json:"quoted"`
	EstimatedCost   float64 `json:"estimated_cost"`
	ProjectedProfit float64 `json:"projected_profit"`
	ProjectedMargin float64 `json:"projected_margin_pct"`
	DeliveredPct    float64 `json:"delivered_pct"`
	Invoiced        float64 `json:"invoiced"`
	RealizedProfit  float64 `json:"realized_profit"`
	Collected       float64 `json:"collected"`
	PaidOut         float64 `json:"paid_out"`
	CashPosition    float64 `json:"cash_position"`
}

// ChallanDirection identifies the movement type on a project challan.
type ChallanDirection string

const (
	ChallanDelivery ChallanDirection = "DELIVERY"
	ChallanReturn   ChallanDirection = "RETURN"
	ChallanWastage  ChallanDirection = "WASTAGE"
)

// MilestoneStage defines the standard payment schedule stages.
type MilestoneStage string

const (
	StageAdvance   MilestoneStage = "ADVANCE"
	StageProgress  MilestoneStage = "PROGRESS"
	StageHandover  MilestoneStage = "HANDOVER"
	StageRetention MilestoneStage = "RETENTION"
)

// ExpenseCategory classifies site/field expenses.
type ExpenseCategory string

const (
	ExpenseConveyance    ExpenseCategory = "CONVEYANCE"
	ExpenseFood          ExpenseCategory = "FOOD"
	ExpenseAccommodation ExpenseCategory = "ACCOMMODATION"
	ExpenseWages         ExpenseCategory = "WAGES"
	ExpenseTools         ExpenseCategory = "TOOLS"
	ExpenseLocalBuy      ExpenseCategory = "LOCAL_BUY"
	ExpenseOther         ExpenseCategory = "OTHER"
)

// PurchaseOrderItem represents one BOQ item line inside a partial or full supplier PO.
type PurchaseOrderItem struct {
	ID          string    `json:"id"`
	POID        string    `json:"po_id"`
	ItemID      string    `json:"item_id"`
	Description string    `json:"description,omitempty"`
	Qty         float64   `json:"qty"`
	UnitCost    float64   `json:"unit_cost"`
	LineTotal   float64   `json:"line_total"`
	ReceivedQty float64   `json:"received_qty"`
	CreatedAt   time.Time `json:"created_at"`
}

// PurchaseOrder represents a partial or multi-supplier PO tied to a project.
type PurchaseOrder struct {
	ID           string              `json:"id"`
	ProjectID    string              `json:"project_id"`
	PONumber     string              `json:"po_number"`
	SupplierName string              `json:"supplier_name"`
	SupplierID   *string             `json:"supplier_id,omitempty"`
	Status       string              `json:"status"`
	TotalAmount  float64             `json:"total_amount"`
	PaidAmount   float64             `json:"paid_amount"`
	ExpectedDate *string             `json:"expected_date,omitempty"`
	Notes        string              `json:"notes"`
	CreatedBy    string              `json:"created_by"`
	Items        []PurchaseOrderItem `json:"items"`
	CreatedAt    time.Time           `json:"created_at"`
	UpdatedAt    time.Time           `json:"updated_at"`
}

// ChallanItem represents one BOQ item moved on a delivery/return/wastage challan.
type ChallanItem struct {
	ID          string  `json:"id"`
	ChallanID   string  `json:"challan_id"`
	ItemID      string  `json:"item_id"`
	Description string  `json:"description,omitempty"`
	Qty         float64 `json:"qty"`
	Note        string  `json:"note"`
}

// Challan represents a per-project numbered delivery challan (DC-1, DC-2...).
type Challan struct {
	ID            string           `json:"id"`
	ProjectID     string           `json:"project_id"`
	ChallanSeq    int              `json:"challan_seq"`
	ChallanNumber string           `json:"challan_number"`
	Direction     ChallanDirection `json:"direction"`
	ChallanDate   string           `json:"challan_date"`
	ReceivedBy    string           `json:"received_by"`
	VehicleInfo   string           `json:"vehicle_info"`
	SignedFileKey string           `json:"signed_file_key"`
	Notes         string           `json:"notes"`
	CreatedBy     string           `json:"created_by"`
	Items         []ChallanItem    `json:"items"`
	CreatedAt     time.Time        `json:"created_at"`
}

// PaymentMilestone tracks one billing/collection milestone on a project.
type PaymentMilestone struct {
	ID         string         `json:"id"`
	ProjectID  string         `json:"project_id"`
	Stage      MilestoneStage `json:"stage"`
	Label      string         `json:"label"`
	DueAmount  float64        `json:"due_amount"`
	PaidAmount float64        `json:"paid_amount"`
	DueDate    *string        `json:"due_date,omitempty"`
	InvoiceRef string         `json:"invoice_ref"`
	Status     string         `json:"status"`
	Notes      string         `json:"notes"`
	SortOrder  int            `json:"sort_order"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

// InstallLog tracks one daily site installation report with monotonic progress.
type InstallLog struct {
	ID          string    `json:"id"`
	ProjectID   string    `json:"project_id"`
	LogDate     string    `json:"log_date"`
	Headcount   int       `json:"headcount"`
	ProgressPct float64   `json:"progress_pct"`
	WorkDone    string    `json:"work_done"`
	BlockerNote string    `json:"blocker_note"`
	PhotoKeys   []string  `json:"photo_keys"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ProjectExpense records a field/site expense using reversal-never-delete accounting.
type ProjectExpense struct {
	ID             string          `json:"id"`
	ProjectID      string          `json:"project_id"`
	Category       ExpenseCategory `json:"category"`
	Amount         float64         `json:"amount"`
	ExpenseDate    string          `json:"expense_date"`
	Description    string          `json:"description"`
	ReceiptKey     string          `json:"receipt_key"`
	Status         string          `json:"status"`
	SubmittedBy    string          `json:"submitted_by"`
	ApprovedBy     string          `json:"approved_by"`
	ReversedByID   string          `json:"reversed_by_id,omitempty"`
	ReversedReason string          `json:"reversed_reason,omitempty"`
	ReversedAt     *time.Time      `json:"reversed_at,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// ProjectFile stores R2 object metadata for project attachments.
type ProjectFile struct {
	ID              string    `json:"id"`
	ProjectID       string    `json:"project_id"`
	Category        string    `json:"category"`
	Title           string    `json:"title"`
	FileKey         string    `json:"file_key"`
	MimeType        string    `json:"mime_type"`
	SizeBytes       int64     `json:"size_bytes"`
	IsClientVisible bool      `json:"is_client_visible"`
	UploadedBy      string    `json:"uploaded_by"`
	CreatedAt       time.Time `json:"created_at"`
}

// PortalMessage stores time-ordered client/staff communication on the client portal.
type PortalMessage struct {
	ID          string    `json:"id"`
	ProjectID   string    `json:"project_id"`
	SenderType  string    `json:"sender_type"`
	SenderName  string    `json:"sender_name"`
	MessageType string    `json:"message_type"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"created_at"`
}

// PortalPublicItem is a sanitized BOQ line for the no-login client portal (no cost/margin).
type PortalPublicItem struct {
	Description  string  `json:"description"`
	Unit         string  `json:"unit"`
	Qty          float64 `json:"qty"`
	DeliveredQty float64 `json:"delivered_qty"`
}

// PortalView is the strictly sanitized public payload returned to a PIN-verified client.
// Never includes cost_unit_price, supplier quotes, internal notes, profit, or private files.
type PortalView struct {
	ProjectNumber string             `json:"project_number"`
	Name          string             `json:"name"`
	ProjectType   ProjectType        `json:"project_type"`
	Status        ProjectStatus      `json:"status"`
	CompanyName   string             `json:"company_name"`
	SiteAddress   string             `json:"site_address"`
	StartDate     *string            `json:"start_date,omitempty"`
	Deadline      *string            `json:"deadline,omitempty"`
	HandoverDate  *string            `json:"handover_date,omitempty"`
	ProgressPct   float64            `json:"progress_pct"`
	Workflow      []WorkflowStep     `json:"workflow"`
	Items         []PortalPublicItem `json:"items"`
	Challans      []Challan          `json:"challans"`
	InstallLogs   []InstallLog       `json:"install_logs"`
	Milestones    []PaymentMilestone `json:"milestones"`
	Files         []ProjectFile      `json:"files"`
	Messages      []PortalMessage    `json:"messages"`
}

// ProjectDetail aggregates a project with its workflow, money bar, contacts, items, quotes, M2 records, and activity log.
type ProjectDetail struct {
	Project        Project            `json:"project"`
	Workflow       []WorkflowStep     `json:"workflow"`
	MoneyBar       MoneyBar           `json:"money_bar"`
	Contacts       []ProjectContact   `json:"contacts"`
	Items          []ProjectItem      `json:"items"`
	Quotes         []SupplierQuote    `json:"quotes"`
	PurchaseOrders []PurchaseOrder    `json:"purchase_orders"`
	Challans       []Challan          `json:"challans"`
	Milestones     []PaymentMilestone `json:"milestones"`
	InstallLogs    []InstallLog       `json:"install_logs"`
	Expenses       []ProjectExpense   `json:"expenses"`
	Files          []ProjectFile      `json:"files"`
	PortalMessages []PortalMessage    `json:"portal_messages"`
	Activity       []ActivityEntry    `json:"activity"`
}

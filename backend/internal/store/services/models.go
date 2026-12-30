package services

import "time"

// ServiceType classifies the technical vertical of an AMC/SLA contract.
type ServiceType string

const (
	ServiceITSupport  ServiceType = "IT_SUPPORT"
	ServiceCCTV       ServiceType = "CCTV"
	ServiceNetwork    ServiceType = "NETWORK"
	ServiceElectrical ServiceType = "ELECTRICAL"
	ServiceInterior   ServiceType = "INTERIOR"
	ServiceSoftware   ServiceType = "SOFTWARE"
	ServiceMixed      ServiceType = "MIXED"
)

// AMCStatus represents the lifecycle state of an AMC or post-handover SLA contract.
type AMCStatus string

const (
	AMCStatusDraft        AMCStatus = "DRAFT"
	AMCStatusActive       AMCStatus = "ACTIVE"
	AMCStatusExpiringSoon AMCStatus = "EXPIRING_SOON"
	AMCStatusExpired      AMCStatus = "EXPIRED"
	AMCStatusRenewed      AMCStatus = "RENEWED"
	AMCStatusCancelled    AMCStatus = "CANCELLED"
)

// BillingCycle determines how an AMC contract generates recurring bills.
type BillingCycle string

const (
	BillingIncluded   BillingCycle = "INCLUDED"
	BillingMonthly    BillingCycle = "MONTHLY"
	BillingQuarterly  BillingCycle = "QUARTERLY"
	BillingSemiAnnual BillingCycle = "SEMI_ANNUAL"
	BillingAnnual     BillingCycle = "ANNUAL"
)

// VisitType distinguishes unified site visits across projects, AMCs, SLA calls, and repairs.
type VisitType string

const (
	VisitSurvey     VisitType = "SURVEY"
	VisitInstall    VisitType = "INSTALL"
	VisitPMAMC      VisitType = "PM_AMC"
	VisitSLACall    VisitType = "SLA_CALL"
	VisitRepair     VisitType = "REPAIR"
	VisitHandover   VisitType = "HANDOVER"
	VisitInspection VisitType = "INSPECTION"
)

// TicketPriority ranks urgency and drives SLA response deadline calculation.
type TicketPriority string

const (
	PriorityLow    TicketPriority = "LOW"
	PriorityMedium TicketPriority = "MEDIUM"
	PriorityHigh   TicketPriority = "HIGH"
	PriorityUrgent TicketPriority = "URGENT"
)

// AMCContract holds a paid AMC or post-handover 6-month SLA agreement.
type AMCContract struct {
	ID               string       `json:"id"`
	ContractNumber   string       `json:"contract_number"`
	ProjectID        *string      `json:"project_id,omitempty"`
	CustomerID       *string      `json:"customer_id,omitempty"`
	CompanyName      string       `json:"company_name"`
	SiteAddress      string       `json:"site_address"`
	ServiceType      ServiceType  `json:"service_type"`
	Status           AMCStatus    `json:"status"`
	IsWarrantySLA    bool         `json:"is_warranty_sla"`
	BillingCycle     BillingCycle `json:"billing_cycle"`
	ContractValue    float64      `json:"contract_value"`
	IncludedVisits   int          `json:"included_visits"`
	ResponseSLAHours int          `json:"response_sla_hours"`
	StartDate        string       `json:"start_date"`
	EndDate          string       `json:"end_date"`
	RenewedFromID    *string      `json:"renewed_from_id,omitempty"`
	Notes            string       `json:"notes"`
	CreatedBy        string       `json:"created_by"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`
}

// AMCVisitSlot represents one scheduled preventive maintenance visit slot inside a contract.
type AMCVisitSlot struct {
	ID            string     `json:"id"`
	AMCID         string     `json:"amc_id"`
	SlotSeq       int        `json:"slot_seq"`
	ScheduledDate string     `json:"scheduled_date"`
	Status        string     `json:"status"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	Notes         string     `json:"notes"`
	CreatedAt     time.Time  `json:"created_at"`
}

// AMCBill tracks one billing period for a paid AMC contract.
type AMCBill struct {
	ID          string    `json:"id"`
	AMCID       string    `json:"amc_id"`
	BillNumber  string    `json:"bill_number"`
	PeriodStart string    `json:"period_start"`
	PeriodEnd   string    `json:"period_end"`
	DueDate     string    `json:"due_date"`
	Amount      float64   `json:"amount"`
	PaidAmount  float64   `json:"paid_amount"`
	Status      string    `json:"status"`
	InvoiceRef  string    `json:"invoice_ref"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AMCContractDetail aggregates a contract with its PM slots, bills, visits, and tickets.
type AMCContractDetail struct {
	Contract AMCContract     `json:"contract"`
	Slots    []AMCVisitSlot  `json:"slots"`
	Bills    []AMCBill       `json:"bills"`
	Visits   []SiteVisit     `json:"visits"`
	Tickets  []SupportTicket `json:"tickets"`
}

// SiteVisit represents a unified field visit across Projects, AMCs, SLA calls, and repairs.
type SiteVisit struct {
	ID                string     `json:"id"`
	VisitNumber       string     `json:"visit_number"`
	VisitType         VisitType  `json:"visit_type"`
	ProjectID         *string    `json:"project_id,omitempty"`
	AMCID             *string    `json:"amc_id,omitempty"`
	AMCSlotID         *string    `json:"amc_slot_id,omitempty"`
	TicketID          *string    `json:"ticket_id,omitempty"`
	AssignedStaffID   *string    `json:"assigned_staff_id,omitempty"`
	AssignedStaffName string     `json:"assigned_staff_name"`
	SiteAddress       string     `json:"site_address"`
	ScheduledDate     string     `json:"scheduled_date"`
	Status            string     `json:"status"`
	CheckInAt         *time.Time `json:"check_in_at,omitempty"`
	CheckOutAt        *time.Time `json:"check_out_at,omitempty"`
	Findings          string     `json:"findings"`
	WorkDone          string     `json:"work_done"`
	CustomerSignedBy  string     `json:"customer_signed_by"`
	PhotoKeys         []string   `json:"photo_keys"`
	CreatedBy         string     `json:"created_by"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// SiteVisitPart records a part or serialized component used during a site visit.
type SiteVisitPart struct {
	ID           string    `json:"id"`
	VisitID      string    `json:"visit_id"`
	VariantID    *string   `json:"variant_id,omitempty"`
	Description  string    `json:"description"`
	SerialNumber string    `json:"serial_number"`
	Qty          float64   `json:"qty"`
	UnitCost     float64   `json:"unit_cost"`
	UnitPrice    float64   `json:"unit_price"`
	IsBillable   bool      `json:"is_billable"`
	CreatedAt    time.Time `json:"created_at"`
}

// SiteVisitExpense records a field expense using reversal-never-delete accounting.
type SiteVisitExpense struct {
	ID             string     `json:"id"`
	VisitID        string     `json:"visit_id"`
	Category       string     `json:"category"`
	Amount         float64    `json:"amount"`
	Description    string     `json:"description"`
	ReceiptKey     string     `json:"receipt_key"`
	Status         string     `json:"status"`
	SubmittedBy    string     `json:"submitted_by"`
	ApprovedBy     string     `json:"approved_by"`
	ReversedByID   string     `json:"reversed_by_id,omitempty"`
	ReversedReason string     `json:"reversed_reason,omitempty"`
	ReversedAt     *time.Time `json:"reversed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// SiteVisitDetail aggregates a site visit with its parts and field expenses.
type SiteVisitDetail struct {
	Visit          SiteVisit          `json:"visit"`
	Parts          []SiteVisitPart    `json:"parts"`
	Expenses       []SiteVisitExpense `json:"expenses"`
	ActiveExpenses float64            `json:"active_expenses"`
}

// SupportTicket tracks a client incident, optionally linked by serial number to an AMC/project.
type SupportTicket struct {
	ID                string         `json:"id"`
	TicketNumber      string         `json:"ticket_number"`
	ProjectID         *string        `json:"project_id,omitempty"`
	AMCID             *string        `json:"amc_id,omitempty"`
	SerialNumber      string         `json:"serial_number"`
	Subject           string         `json:"subject"`
	Description       string         `json:"description"`
	Priority          TicketPriority `json:"priority"`
	Status            string         `json:"status"`
	CustomerName      string         `json:"customer_name"`
	CustomerPhone     string         `json:"customer_phone"`
	AssignedStaffID   *string        `json:"assigned_staff_id,omitempty"`
	AssignedStaffName string         `json:"assigned_staff_name"`
	SLADueAt          *time.Time     `json:"sla_due_at,omitempty"`
	ResolvedAt        *time.Time     `json:"resolved_at,omitempty"`
	ResolutionNote    string         `json:"resolution_note"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

package services

// CreateAMCRequest creates a new AMC or SLA contract and auto-generates PM visit slots.
type CreateAMCRequest struct {
	ProjectID        *string      `json:"project_id,omitempty"`
	CustomerID       *string      `json:"customer_id,omitempty"`
	CompanyName      string       `json:"company_name"`
	SiteAddress      string       `json:"site_address"`
	ServiceType      ServiceType  `json:"service_type"`
	IsWarrantySLA    bool         `json:"is_warranty_sla"`
	BillingCycle     BillingCycle `json:"billing_cycle"`
	ContractValue    float64      `json:"contract_value"`
	IncludedVisits   int          `json:"included_visits"`
	ResponseSLAHours int          `json:"response_sla_hours"`
	StartDate        string       `json:"start_date"`
	EndDate          string       `json:"end_date"`
	Notes            string       `json:"notes"`
}

// HandoverSLARequest bridges a completed Project into a 6-month post-handover SLA contract.
type HandoverSLARequest struct {
	HandoverDate     string `json:"handover_date"`
	IncludedVisits   int    `json:"included_visits"`
	ResponseSLAHours int    `json:"response_sla_hours"`
	Notes            string `json:"notes"`
}

// CreateVisitRequest schedules a unified site visit.
type CreateVisitRequest struct {
	VisitType         VisitType `json:"visit_type"`
	ProjectID         *string   `json:"project_id,omitempty"`
	AMCID             *string   `json:"amc_id,omitempty"`
	AMCSlotID         *string   `json:"amc_slot_id,omitempty"`
	TicketID          *string   `json:"ticket_id,omitempty"`
	AssignedStaffID   *string   `json:"assigned_staff_id,omitempty"`
	AssignedStaffName string    `json:"assigned_staff_name"`
	SiteAddress       string    `json:"site_address"`
	ScheduledDate     string    `json:"scheduled_date"`
}

// CompleteVisitRequest completes a site visit and marks any linked AMC slot COMPLETED.
type CompleteVisitRequest struct {
	Findings         string   `json:"findings"`
	WorkDone         string   `json:"work_done"`
	CustomerSignedBy string   `json:"customer_signed_by"`
	PhotoKeys        []string `json:"photo_keys"`
}

// AddVisitPartRequest logs a spare part consumed during a site visit.
type AddVisitPartRequest struct {
	VariantID    *string `json:"variant_id,omitempty"`
	Description  string  `json:"description"`
	SerialNumber string  `json:"serial_number"`
	Qty          float64 `json:"qty"`
	UnitCost     float64 `json:"unit_cost"`
	UnitPrice    float64 `json:"unit_price"`
	IsBillable   *bool   `json:"is_billable,omitempty"`
}

// AddVisitExpenseRequest records a field expense for a site visit.
type AddVisitExpenseRequest struct {
	Category    string  `json:"category"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
	ReceiptKey  string  `json:"receipt_key"`
}

// ReverseVisitExpenseRequest marks a site visit expense REVERSED with reason.
type ReverseVisitExpenseRequest struct {
	Reason string `json:"reason"`
}

// CreateTicketRequest opens a support ticket (auto-linking project/AMC when serial_number matches).
type CreateTicketRequest struct {
	ProjectID     *string        `json:"project_id,omitempty"`
	AMCID         *string        `json:"amc_id,omitempty"`
	SerialNumber  string         `json:"serial_number"`
	Subject       string         `json:"subject"`
	Description   string         `json:"description"`
	Priority      TicketPriority `json:"priority"`
	CustomerName  string         `json:"customer_name"`
	CustomerPhone string         `json:"customer_phone"`
}

// UpdateTicketRequest updates ticket status, assignment, or resolution note.
type UpdateTicketRequest struct {
	Status            *string         `json:"status,omitempty"`
	Priority          *TicketPriority `json:"priority,omitempty"`
	AssignedStaffID   *string         `json:"assigned_staff_id,omitempty"`
	AssignedStaffName *string         `json:"assigned_staff_name,omitempty"`
	ResolutionNote    *string         `json:"resolution_note,omitempty"`
}

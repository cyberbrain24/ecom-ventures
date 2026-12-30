package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	storeCtx "ecom-ventures/backend/internal/store/context"
)

// Service enforces business rules for AMCs, 6-month handover SLAs, site visits, and tickets.
type Service struct {
	repo *Repository
}

// NewService constructs a services domain service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func generateCode(prefix string) string {
	b := make([]byte, 2)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s-%s-%s", prefix, time.Now().Format("0601"), strings.ToUpper(hex.EncodeToString(b)))
}

// ListContracts returns all AMC/SLA contracts in the tenant store.
func (s *Service) ListContracts(ctx context.Context, status string) ([]AMCContract, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.ListContracts(ctx, sc.TenantDB, strings.ToUpper(strings.TrimSpace(status)))
}

// GetContractDetail loads a contract with its PM slots, bills, site visits, and tickets.
func (s *Service) GetContractDetail(ctx context.Context, contractID string) (*AMCContractDetail, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	c, err := s.repo.GetContractByID(ctx, sc.TenantDB, contractID)
	if err != nil {
		return nil, err
	}
	slots, _ := s.repo.ListSlots(ctx, sc.TenantDB, contractID)
	bills, _ := s.repo.ListBills(ctx, sc.TenantDB, contractID)
	visits, _ := s.repo.ListVisits(ctx, sc.TenantDB, contractID, "", "")
	tickets, _ := s.repo.ListTickets(ctx, sc.TenantDB, contractID, "")
	return &AMCContractDetail{
		Contract: *c,
		Slots:    slots,
		Bills:    bills,
		Visits:   visits,
		Tickets:  tickets,
	}, nil
}

// CreateContract creates a new AMC/SLA contract and auto-generates evenly spaced PM slots.
func (s *Service) CreateContract(ctx context.Context, actorName string, req CreateAMCRequest) (*AMCContractDetail, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	start, err := time.Parse("2006-01-02", strings.TrimSpace(req.StartDate))
	if err != nil {
		return nil, errors.New("valid start_date (YYYY-MM-DD) is required")
	}
	end, err := time.Parse("2006-01-02", strings.TrimSpace(req.EndDate))
	if err != nil || end.Before(start) {
		return nil, errors.New("valid end_date (YYYY-MM-DD) on or after start_date is required")
	}
	svcType := req.ServiceType
	if svcType == "" {
		svcType = ServiceITSupport
	}
	cycle := req.BillingCycle
	if cycle == "" {
		cycle = BillingIncluded
	}
	slaHours := req.ResponseSLAHours
	if slaHours <= 0 {
		slaHours = 24
	}

	c := &AMCContract{
		ContractNumber:   generateCode("AMC"),
		ProjectID:        req.ProjectID,
		CustomerID:       req.CustomerID,
		CompanyName:      strings.TrimSpace(req.CompanyName),
		SiteAddress:      strings.TrimSpace(req.SiteAddress),
		ServiceType:      svcType,
		Status:           AMCStatusActive,
		IsWarrantySLA:    req.IsWarrantySLA,
		BillingCycle:     cycle,
		ContractValue:    req.ContractValue,
		IncludedVisits:   req.IncludedVisits,
		ResponseSLAHours: slaHours,
		StartDate:        start.Format("2006-01-02"),
		EndDate:          end.Format("2006-01-02"),
		Notes:            strings.TrimSpace(req.Notes),
		CreatedBy:        actorName,
	}
	slotDates := GeneratePMSlotDates(start, end, req.IncludedVisits)
	slots, err := s.repo.CreateContractWithSlots(ctx, sc.TenantDB, c, slotDates, false)
	if err != nil {
		return nil, err
	}
	return &AMCContractDetail{
		Contract: *c,
		Slots:    slots,
		Bills:    []AMCBill{},
		Visits:   []SiteVisit{},
		Tickets:  []SupportTicket{},
	}, nil
}

// CreateHandoverSLA bridges a completed Project into a 6-month post-handover SLA contract.
func (s *Service) CreateHandoverSLA(ctx context.Context, projectID, actorName string, req HandoverSLARequest) (*AMCContractDetail, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	company, siteAddr, projType, customerID, err := s.repo.GetProjectSnapshot(ctx, sc.TenantDB, projectID)
	if err != nil {
		return nil, err
	}
	start := time.Now().UTC()
	if strings.TrimSpace(req.HandoverDate) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(req.HandoverDate))
		if err != nil {
			return nil, errors.New("handover_date must be YYYY-MM-DD")
		}
		start = parsed
	}
	end := DefaultHandoverSLAEnd(start)
	includedVisits := req.IncludedVisits
	if includedVisits <= 0 {
		includedVisits = 2
	}
	slaHours := req.ResponseSLAHours
	if slaHours <= 0 {
		slaHours = 24
	}
	svcType := ServiceITSupport
	switch projType {
	case "CCTV", "NETWORK", "ELECTRICAL", "INTERIOR", "SOFTWARE", "MIXED":
		svcType = ServiceType(projType)
	}

	c := &AMCContract{
		ContractNumber:   generateCode("SLA"),
		ProjectID:        &projectID,
		CustomerID:       customerID,
		CompanyName:      company,
		SiteAddress:      siteAddr,
		ServiceType:      svcType,
		Status:           AMCStatusActive,
		IsWarrantySLA:    true,
		BillingCycle:     BillingIncluded,
		ContractValue:    0,
		IncludedVisits:   includedVisits,
		ResponseSLAHours: slaHours,
		StartDate:        start.Format("2006-01-02"),
		EndDate:          end.Format("2006-01-02"),
		Notes:            strings.TrimSpace(req.Notes),
		CreatedBy:        actorName,
	}
	slotDates := GeneratePMSlotDates(start, end, includedVisits)
	slots, err := s.repo.CreateContractWithSlots(ctx, sc.TenantDB, c, slotDates, true)
	if err != nil {
		return nil, err
	}
	return &AMCContractDetail{
		Contract: *c,
		Slots:    slots,
		Bills:    []AMCBill{},
		Visits:   []SiteVisit{},
		Tickets:  []SupportTicket{},
	}, nil
}

// ListVisits lists unified site visits.
func (s *Service) ListVisits(ctx context.Context, amcID, projectID, status string) ([]SiteVisit, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.ListVisits(ctx, sc.TenantDB, strings.TrimSpace(amcID), strings.TrimSpace(projectID), strings.ToUpper(strings.TrimSpace(status)))
}

// GetVisitDetail returns a site visit with its parts and field expenses.
func (s *Service) GetVisitDetail(ctx context.Context, visitID string) (*SiteVisitDetail, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.repo.GetVisitByID(ctx, sc.TenantDB, visitID)
	if err != nil {
		return nil, err
	}
	parts, _ := s.repo.ListVisitParts(ctx, sc.TenantDB, visitID)
	expenses, _ := s.repo.ListVisitExpenses(ctx, sc.TenantDB, visitID)
	return &SiteVisitDetail{
		Visit:          *v,
		Parts:          parts,
		Expenses:       expenses,
		ActiveExpenses: ComputeActiveVisitExpenses(expenses),
	}, nil
}

// CreateVisit schedules a unified site visit.
func (s *Service) CreateVisit(ctx context.Context, actorName string, req CreateVisitRequest) (*SiteVisit, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.ScheduledDate) == "" {
		return nil, errors.New("scheduled_date (YYYY-MM-DD) is required")
	}
	vt := req.VisitType
	if vt == "" {
		vt = VisitPMAMC
	}
	v := &SiteVisit{
		VisitNumber:       generateCode("VST"),
		VisitType:         vt,
		ProjectID:         req.ProjectID,
		AMCID:             req.AMCID,
		AMCSlotID:         req.AMCSlotID,
		TicketID:          req.TicketID,
		AssignedStaffID:   req.AssignedStaffID,
		AssignedStaffName: strings.TrimSpace(req.AssignedStaffName),
		SiteAddress:       strings.TrimSpace(req.SiteAddress),
		ScheduledDate:     strings.TrimSpace(req.ScheduledDate),
		PhotoKeys:         []string{},
		CreatedBy:         actorName,
	}
	if err := s.repo.CreateVisit(ctx, sc.TenantDB, v); err != nil {
		return nil, err
	}
	return v, nil
}

// CompleteVisit completes a visit and closes its linked AMC visit slot if present.
func (s *Service) CompleteVisit(ctx context.Context, visitID string, req CompleteVisitRequest) (*SiteVisit, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.CompleteVisit(ctx, sc.TenantDB, visitID, req)
}

// AddVisitPart records a spare part consumed during a visit.
func (s *Service) AddVisitPart(ctx context.Context, visitID string, req AddVisitPartRequest) (*SiteVisitPart, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Description) == "" || req.Qty <= 0 {
		return nil, errors.New("description and positive qty are required")
	}
	billable := true
	if req.IsBillable != nil {
		billable = *req.IsBillable
	}
	p := &SiteVisitPart{
		VisitID:      visitID,
		VariantID:    req.VariantID,
		Description:  strings.TrimSpace(req.Description),
		SerialNumber: strings.TrimSpace(req.SerialNumber),
		Qty:          req.Qty,
		UnitCost:     req.UnitCost,
		UnitPrice:    req.UnitPrice,
		IsBillable:   billable,
	}
	if err := s.repo.AddVisitPart(ctx, sc.TenantDB, p); err != nil {
		return nil, err
	}
	return p, nil
}

// AddVisitExpense logs a site visit field expense.
func (s *Service) AddVisitExpense(ctx context.Context, visitID, actorName string, req AddVisitExpenseRequest) (*SiteVisitExpense, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if req.Amount <= 0 {
		return nil, errors.New("expense amount must be positive")
	}
	cat := strings.ToUpper(strings.TrimSpace(req.Category))
	if cat == "" {
		cat = "CONVEYANCE"
	}
	e := &SiteVisitExpense{
		VisitID:     visitID,
		Category:    cat,
		Amount:      req.Amount,
		Description: strings.TrimSpace(req.Description),
		ReceiptKey:  strings.TrimSpace(req.ReceiptKey),
		SubmittedBy: actorName,
	}
	if err := s.repo.AddVisitExpense(ctx, sc.TenantDB, e); err != nil {
		return nil, err
	}
	return e, nil
}

// ReverseVisitExpense reverses a field expense with a mandatory reason (never deletes).
func (s *Service) ReverseVisitExpense(ctx context.Context, visitID, expenseID, actorID, role, reason string) (*SiteVisitExpense, error) {
	if !HasAllServicesAccess(role) {
		return nil, ErrForbidden
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, errors.New("reversal reason is required")
	}
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.ReverseVisitExpense(ctx, sc.TenantDB, visitID, expenseID, actorID, reason)
}

// ListTickets lists support tickets.
func (s *Service) ListTickets(ctx context.Context, amcID, status string) ([]SupportTicket, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.ListTickets(ctx, sc.TenantDB, strings.TrimSpace(amcID), strings.ToUpper(strings.TrimSpace(status)))
}

// CreateTicket opens a ticket, auto-links by serial number if matched, and sets SLA due time.
func (s *Service) CreateTicket(ctx context.Context, req CreateTicketRequest) (*SupportTicket, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Subject) == "" {
		return nil, errors.New("ticket subject is required")
	}
	priority := req.Priority
	if priority == "" {
		priority = PriorityMedium
	}
	projectID := req.ProjectID
	amcID := req.AMCID
	serial := strings.TrimSpace(req.SerialNumber)
	if serial != "" && (projectID == nil || amcID == nil) {
		foundProj, foundAMC := s.repo.FindRecentLinkBySerial(ctx, sc.TenantDB, serial)
		if projectID == nil {
			projectID = foundProj
		}
		if amcID == nil {
			amcID = foundAMC
		}
	}

	slaHours := 24
	if amcID != nil && *amcID != "" {
		if c, err := s.repo.GetContractByID(ctx, sc.TenantDB, *amcID); err == nil && c.ResponseSLAHours > 0 {
			slaHours = c.ResponseSLAHours
		}
	}
	slaDue := ComputeSLADueAt(time.Now().UTC(), priority, slaHours)

	t := &SupportTicket{
		TicketNumber:  generateCode("TKT"),
		ProjectID:     projectID,
		AMCID:         amcID,
		SerialNumber:  serial,
		Subject:       strings.TrimSpace(req.Subject),
		Description:   strings.TrimSpace(req.Description),
		Priority:      priority,
		CustomerName:  strings.TrimSpace(req.CustomerName),
		CustomerPhone: strings.TrimSpace(req.CustomerPhone),
		SLADueAt:      &slaDue,
	}
	if err := s.repo.CreateTicket(ctx, sc.TenantDB, t); err != nil {
		return nil, err
	}
	return t, nil
}

// UpdateTicket updates a support ticket's status, priority, assignee, or resolution note.
func (s *Service) UpdateTicket(ctx context.Context, ticketID string, req UpdateTicketRequest) (*SupportTicket, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdateTicket(ctx, sc.TenantDB, ticketID, req)
}

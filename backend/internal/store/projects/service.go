package projects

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

// Service enforces business rules, RBAC, duplicate checks, and activity logging for projects.
type Service struct {
	repo *Repository
}

// NewService constructs a projects service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func generateProjectNumber() string {
	b := make([]byte, 2)
	_, _ = rand.Read(b)
	return fmt.Sprintf("PRJ-%s-%s", time.Now().Format("0601"), strings.ToUpper(hex.EncodeToString(b)))
}

// ListProjects returns only projects visible to the signed-in staff member.
func (s *Service) ListProjects(ctx context.Context, userID, role, status string) ([]Project, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	all, err := s.repo.ListProjects(ctx, sc.TenantDB, strings.ToUpper(strings.TrimSpace(status)))
	if err != nil {
		return nil, err
	}
	if HasAllProjectsAccess(role) {
		return all, nil
	}
	visible := make([]Project, 0, len(all))
	for _, p := range all {
		teamIDs, _ := s.repo.GetTeamIDs(ctx, sc.TenantDB, p.ID)
		if CanAccessProject(role, userID, p.ManagerID, teamIDs) {
			p.InternalNotes = ""
			visible = append(visible, p)
		}
	}
	return visible, nil
}

// CreateProject validates input, checks quotation-family uniqueness, and logs creation.
func (s *Service) CreateProject(ctx context.Context, actorID, actorName string, req CreateProjectRequest) (*Project, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("project name is required")
	}
	if req.QuoteFamilyID != nil && *req.QuoteFamilyID != "" {
		existingID, err := s.repo.FindByQuoteFamilyID(ctx, sc.TenantDB, *req.QuoteFamilyID)
		if err != nil {
			return nil, err
		}
		if existingID != "" {
			return nil, fmt.Errorf("%w: existing project %s", ErrDuplicateQuote, existingID)
		}
	}

	pType := req.ProjectType
	if pType == "" {
		pType = ProjectTypeITSolutions
	}
	sameAddr := true
	if req.SiteSameAsCompany != nil {
		sameAddr = *req.SiteSameAsCompany
	}
	siteAddr := strings.TrimSpace(req.SiteAddress)
	if sameAddr && siteAddr == "" {
		siteAddr = strings.TrimSpace(req.CompanyAddress)
	}
	retention := 5.0
	if req.RetentionPct != nil && *req.RetentionPct >= 0 && *req.RetentionPct <= 100 {
		retention = *req.RetentionPct
	}
	managerID := req.ManagerID
	if managerID == nil && actorID != "" {
		managerID = &actorID
	}

	p := &Project{
		ProjectNumber:     generateProjectNumber(),
		QuoteFamilyID:     req.QuoteFamilyID,
		Name:              name,
		ProjectType:       pType,
		Status:            StatusSurvey,
		CustomerID:        req.CustomerID,
		ManagerID:         managerID,
		CompanyName:       strings.TrimSpace(req.CompanyName),
		CompanyAddress:    strings.TrimSpace(req.CompanyAddress),
		SiteAddress:       siteAddr,
		SiteSameAsCompany: sameAddr,
		Terms:             req.Terms,
		ContractValue:     req.ContractValue,
		RetentionPct:      retention,
		StartDate:         req.StartDate,
		Deadline:          req.Deadline,
		InternalNotes:     req.InternalNotes,
	}
	if err := s.repo.CreateProject(ctx, sc.TenantDB, p); err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, p.ID, actorID, actorName, "PROJECT_CREATED", "Created project "+p.ProjectNumber)
	return p, nil
}

// GetProjectDetail loads a project with its workflow steps, money bar, contacts, items, quotes, and activity log.
func (s *Service) GetProjectDetail(ctx context.Context, projectID, userID, role string) (*ProjectDetail, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	p, err := s.repo.GetProjectByID(ctx, sc.TenantDB, projectID)
	if err != nil {
		return nil, err
	}
	teamIDs, _ := s.repo.GetTeamIDs(ctx, sc.TenantDB, projectID)
	if !CanAccessProject(role, userID, p.ManagerID, teamIDs) {
		return nil, ErrProjectNotFound
	}

	contacts, err := s.repo.ListContacts(ctx, sc.TenantDB, projectID)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.ListItems(ctx, sc.TenantDB, projectID)
	if err != nil {
		return nil, err
	}
	quotes, err := s.repo.ListSupplierQuotes(ctx, sc.TenantDB, projectID)
	if err != nil {
		return nil, err
	}
	activity, err := s.repo.ListActivity(ctx, sc.TenantDB, projectID)
	if err != nil {
		return nil, err
	}
	pos, _ := s.repo.ListPurchaseOrders(ctx, sc.TenantDB, projectID)
	challans, _ := s.repo.ListChallans(ctx, sc.TenantDB, projectID)
	milestones, _ := s.repo.ListMilestones(ctx, sc.TenantDB, projectID)
	installLogs, _ := s.repo.ListInstallLogs(ctx, sc.TenantDB, projectID)
	expenses, _ := s.repo.ListExpenses(ctx, sc.TenantDB, projectID)
	files, _ := s.repo.ListFiles(ctx, sc.TenantDB, projectID, false)
	portalMessages, _ := s.repo.ListPortalMessages(ctx, sc.TenantDB, projectID)

	hasAddr := strings.TrimSpace(p.SiteAddress) != "" || strings.TrimSpace(p.CompanyAddress) != ""
	hasDelivered := len(challans) > 0
	for _, it := range items {
		if it.DeliveredQty > 0 {
			hasDelivered = true
			break
		}
	}
	var invoiced, collected, paidOut float64
	for _, m := range milestones {
		if m.InvoiceRef != "" || m.PaidAmount > 0 {
			invoiced += m.DueAmount
		}
		collected += m.PaidAmount
	}
	for _, po := range pos {
		paidOut += po.PaidAmount
	}
	activeExpenses := ComputeActiveExpenses(expenses)
	paidOut += activeExpenses
	approved := p.Status != StatusSurvey && p.Status != StatusPlanning && p.Status != StatusCancelled

	workflow := ComputeWorkflowSteps(WorkflowInput{
		HasAddressAndContact: hasAddr && len(contacts) > 0,
		HasVisitOrFile:       len(files) > 0 || len(installLogs) > 0,
		HasItems:             len(items) > 0,
		AllItemsPriced:       AreAllItemsPriced(items),
		ApprovedByClient:     approved,
		HasSupplierOrder:     len(pos) > 0,
		HasDeliveries:        hasDelivered,
		HasInvoiceAndPayment: invoiced > 0 && collected > 0,
	})
	moneyBar := ComputeMoneyBar(items, activeExpenses, invoiced, collected, paidOut)

	// Hide cost/margin fields for staff without all-projects/owner/admin access.
	if !HasAllProjectsAccess(role) {
		for i := range items {
			items[i].CostUnitPrice = 0
		}
		quotes = nil
		moneyBar.EstimatedCost = 0
		moneyBar.ProjectedProfit = 0
		moneyBar.ProjectedMargin = 0
		moneyBar.RealizedProfit = 0
	}

	return &ProjectDetail{
		Project:        *p,
		Workflow:       workflow,
		MoneyBar:       moneyBar,
		Contacts:       contacts,
		Items:          items,
		Quotes:         quotes,
		PurchaseOrders: pos,
		Challans:       challans,
		Milestones:     milestones,
		InstallLogs:    installLogs,
		Expenses:       expenses,
		Files:          files,
		PortalMessages: portalMessages,
		Activity:       activity,
	}, nil
}

// UpdateProject edits plan/status/addresses (manager or all-projects role required).
func (s *Service) UpdateProject(ctx context.Context, projectID, actorID, actorName, role string, req UpdateProjectRequest) (*Project, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	p, err := s.repo.GetProjectByID(ctx, sc.TenantDB, projectID)
	if err != nil {
		return nil, err
	}
	if !CanManageProjectPlan(role, actorID, p.ManagerID) {
		return nil, ErrProjectForbidden
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		p.Name = strings.TrimSpace(*req.Name)
	}
	if req.ProjectType != nil {
		p.ProjectType = *req.ProjectType
	}
	if req.Status != nil {
		p.Status = *req.Status
	}
	if req.CompanyName != nil {
		p.CompanyName = strings.TrimSpace(*req.CompanyName)
	}
	if req.CompanyAddress != nil {
		p.CompanyAddress = strings.TrimSpace(*req.CompanyAddress)
	}
	if req.SiteSameAsCompany != nil {
		p.SiteSameAsCompany = *req.SiteSameAsCompany
	}
	if req.SiteAddress != nil {
		p.SiteAddress = strings.TrimSpace(*req.SiteAddress)
	}
	if p.SiteSameAsCompany {
		p.SiteAddress = p.CompanyAddress
	}
	if req.Terms != nil {
		p.Terms = *req.Terms
	}
	if req.ContractValue != nil && *req.ContractValue >= 0 {
		p.ContractValue = *req.ContractValue
	}
	if req.RetentionPct != nil && *req.RetentionPct >= 0 && *req.RetentionPct <= 100 {
		p.RetentionPct = *req.RetentionPct
	}
	if req.StartDate != nil {
		p.StartDate = req.StartDate
	}
	if req.Deadline != nil {
		p.Deadline = req.Deadline
	}
	if req.InternalNotes != nil {
		p.InternalNotes = *req.InternalNotes
	}
	if err := s.repo.UpdateProject(ctx, sc.TenantDB, p); err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, p.ID, actorID, actorName, "PROJECT_UPDATED", "Updated project details")
	return p, nil
}

// AddContact appends a client contact to the project.
func (s *Service) AddContact(ctx context.Context, projectID, actorID, actorName string, req AddContactRequest) (*ProjectContact, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("contact name is required")
	}
	c := &ProjectContact{
		ProjectID:   projectID,
		Name:        strings.TrimSpace(req.Name),
		Designation: strings.TrimSpace(req.Designation),
		Phone:       strings.TrimSpace(req.Phone),
		Email:       strings.TrimSpace(req.Email),
		Note:        strings.TrimSpace(req.Note),
	}
	if err := s.repo.AddContact(ctx, sc.TenantDB, c); err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "CONTACT_ADDED", c.Name)
	return c, nil
}

// AddItem adds a BOQ requirement line to a project.
func (s *Service) AddItem(ctx context.Context, projectID, actorID, actorName string, req AddItemRequest) (*ProjectItem, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Description) == "" || req.Qty <= 0 {
		return nil, errors.New("description and positive qty are required")
	}
	lt := req.LineType
	if lt == "" {
		lt = LineMaterial
	}
	src := req.Source
	if src == "" {
		src = SourceSupplier
	}
	unit := strings.TrimSpace(req.Unit)
	if unit == "" {
		unit = "pcs"
	}
	varStatus := "NONE"
	if req.IsVariation {
		varStatus = "PENDING"
	}
	it := &ProjectItem{
		ProjectID:       projectID,
		LineType:        lt,
		Source:          src,
		VariantID:       req.VariantID,
		Description:     strings.TrimSpace(req.Description),
		Brand:           strings.TrimSpace(req.Brand),
		Model:           strings.TrimSpace(req.Model),
		Unit:            unit,
		Qty:             req.Qty,
		WastePct:        req.WastePct,
		QuotedUnitPrice: req.QuotedUnitPrice,
		CostUnitPrice:   req.CostUnitPrice,
		IsVariation:     req.IsVariation,
		VariationStatus: varStatus,
	}
	if err := s.repo.AddItem(ctx, sc.TenantDB, it); err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "ITEM_ADDED", it.Description)
	return it, nil
}

// AddSupplierQuote records one supplier price offer for an item.
func (s *Service) AddSupplierQuote(ctx context.Context, projectID, actorID, actorName string, req AddSupplierQuoteRequest) (*SupplierQuote, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if req.ItemID == "" || strings.TrimSpace(req.SupplierName) == "" || req.UnitPrice <= 0 {
		return nil, errors.New("item_id, supplier_name, and positive unit_price are required")
	}
	q := &SupplierQuote{
		ProjectID:    projectID,
		ItemID:       req.ItemID,
		SupplierName: strings.TrimSpace(req.SupplierName),
		SupplierID:   req.SupplierID,
		UnitPrice:    req.UnitPrice,
		LeadTimeDays: req.LeadTimeDays,
		Note:         strings.TrimSpace(req.Note),
	}
	if err := s.repo.AddSupplierQuote(ctx, sc.TenantDB, q); err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "QUOTE_ADDED", fmt.Sprintf("%s: %.2f", q.SupplierName, q.UnitPrice))
	return q, nil
}

// ChooseLowestAll automatically selects the lowest supplier quote per item (ties break by shortest lead time).
func (s *Service) ChooseLowestAll(ctx context.Context, projectID, actorID, actorName string) (int, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return 0, err
	}
	quotes, err := s.repo.ListSupplierQuotes(ctx, sc.TenantDB, projectID)
	if err != nil {
		return 0, err
	}
	best := PickBestSupplierQuotes(quotes)
	applied := 0
	for itemID, q := range best {
		if err := s.repo.ChooseSupplierQuote(ctx, sc.TenantDB, projectID, itemID, q.ID); err != nil {
			return applied, err
		}
		applied++
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "LOWEST_QUOTES_CHOSEN", fmt.Sprintf("Selected %d lowest supplier quotes", applied))
	return applied, nil
}

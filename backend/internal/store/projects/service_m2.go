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
	"ecom-ventures/backend/pkg/hasher"
)

func generatePONumber() string {
	b := make([]byte, 2)
	_, _ = rand.Read(b)
	return fmt.Sprintf("PO-%s-%s", time.Now().Format("0601"), strings.ToUpper(hex.EncodeToString(b)))
}

// CreatePurchaseOrder creates a partial or full supplier PO with over-order guard.
func (s *Service) CreatePurchaseOrder(ctx context.Context, projectID, actorID, actorName, role string, req CreatePORequest) (*PurchaseOrder, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.SupplierName) == "" || len(req.Items) == 0 {
		return nil, errors.New("supplier_name and at least one item are required")
	}
	override := req.ManagerOverride && HasAllProjectsAccess(role)
	poItems := make([]PurchaseOrderItem, 0, len(req.Items))
	for _, in := range req.Items {
		poItems = append(poItems, PurchaseOrderItem{
			ItemID:   in.ItemID,
			Qty:      in.Qty,
			UnitCost: in.UnitCost,
		})
	}
	po := &PurchaseOrder{
		ProjectID:    projectID,
		PONumber:     generatePONumber(),
		SupplierName: strings.TrimSpace(req.SupplierName),
		SupplierID:   req.SupplierID,
		Status:       "SENT",
		ExpectedDate: req.ExpectedDate,
		Notes:        strings.TrimSpace(req.Notes),
		CreatedBy:    actorName,
		Items:        poItems,
	}
	if err := s.repo.CreatePurchaseOrder(ctx, sc.TenantDB, po, override); err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "PO_CREATED", fmt.Sprintf("%s (%s): %.2f", po.PONumber, po.SupplierName, po.TotalAmount))
	return po, nil
}

// CreateChallan issues a per-project numbered challan (DC-1, DC-2...) and updates delivered_qty.
func (s *Service) CreateChallan(ctx context.Context, projectID, actorID, actorName, role string, req CreateChallanRequest) (*Challan, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if len(req.Items) == 0 {
		return nil, errors.New("at least one challan item is required")
	}
	dir := req.Direction
	if dir == "" {
		dir = ChallanDelivery
	}
	override := req.ManagerOverride && HasAllProjectsAccess(role)
	items := make([]ChallanItem, 0, len(req.Items))
	for _, in := range req.Items {
		items = append(items, ChallanItem{
			ItemID: in.ItemID,
			Qty:    in.Qty,
			Note:   strings.TrimSpace(in.Note),
		})
	}
	c := &Challan{
		ProjectID:     projectID,
		Direction:     dir,
		ChallanDate:   strings.TrimSpace(req.ChallanDate),
		ReceivedBy:    strings.TrimSpace(req.ReceivedBy),
		VehicleInfo:   strings.TrimSpace(req.VehicleInfo),
		SignedFileKey: strings.TrimSpace(req.SignedFileKey),
		Notes:         strings.TrimSpace(req.Notes),
		CreatedBy:     actorName,
		Items:         items,
	}
	if err := s.repo.CreateChallan(ctx, sc.TenantDB, c, override); err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "CHALLAN_CREATED", fmt.Sprintf("%s (%s)", c.ChallanNumber, c.Direction))
	return c, nil
}

// CreateMilestone adds a payment schedule milestone.
func (s *Service) CreateMilestone(ctx context.Context, projectID, actorID, actorName, role string, req CreateMilestoneRequest) (*PaymentMilestone, error) {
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
	if strings.TrimSpace(req.Label) == "" || req.DueAmount < 0 {
		return nil, errors.New("label and non-negative due_amount are required")
	}
	stage := req.Stage
	if stage == "" {
		stage = StageProgress
	}
	m := &PaymentMilestone{
		ProjectID:  projectID,
		Stage:      stage,
		Label:      strings.TrimSpace(req.Label),
		DueAmount:  req.DueAmount,
		DueDate:    req.DueDate,
		InvoiceRef: strings.TrimSpace(req.InvoiceRef),
		Notes:      strings.TrimSpace(req.Notes),
	}
	if err := s.repo.CreateMilestone(ctx, sc.TenantDB, m); err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "MILESTONE_ADDED", fmt.Sprintf("%s: %.2f", m.Label, m.DueAmount))
	return m, nil
}

// RecordMilestonePayment records a collection against a payment milestone.
func (s *Service) RecordMilestonePayment(ctx context.Context, projectID, milestoneID, actorID, actorName, role string, req RecordMilestonePaymentRequest) (*PaymentMilestone, error) {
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
	if req.Amount <= 0 {
		return nil, errors.New("payment amount must be positive")
	}
	m, err := s.repo.RecordMilestonePayment(ctx, sc.TenantDB, projectID, milestoneID, req.Amount, strings.TrimSpace(req.InvoiceRef), strings.TrimSpace(req.Notes))
	if err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "PAYMENT_RECORDED", fmt.Sprintf("%s: +%.2f", m.Label, req.Amount))
	return m, nil
}

// UpsertInstallLog creates or updates a daily installation log enforcing monotonic progress.
func (s *Service) UpsertInstallLog(ctx context.Context, projectID, actorID, actorName, role string, req UpsertInstallLogRequest) (*InstallLog, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	logDate := strings.TrimSpace(req.LogDate)
	if logDate == "" {
		logDate = time.Now().Format("2006-01-02")
	}
	prevMax, err := s.repo.GetMaxInstallProgress(ctx, sc.TenantDB, projectID, logDate)
	if err != nil {
		return nil, err
	}
	override := req.ManagerOverride && HasAllProjectsAccess(role)
	if err := ValidateInstallProgress(prevMax, req.ProgressPct, override); err != nil {
		return nil, err
	}
	photos := req.PhotoKeys
	if photos == nil {
		photos = []string{}
	}
	l := &InstallLog{
		ProjectID:   projectID,
		LogDate:     logDate,
		Headcount:   req.Headcount,
		ProgressPct: req.ProgressPct,
		WorkDone:    strings.TrimSpace(req.WorkDone),
		BlockerNote: strings.TrimSpace(req.BlockerNote),
		PhotoKeys:   photos,
		CreatedBy:   actorName,
	}
	if err := s.repo.UpsertInstallLog(ctx, sc.TenantDB, l); err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "INSTALL_LOGGED", fmt.Sprintf("%s: %.0f%% (%d staff)", l.LogDate, l.ProgressPct, l.Headcount))
	return l, nil
}

// CreateExpense logs a field/site expense.
func (s *Service) CreateExpense(ctx context.Context, projectID, actorID, actorName string, req CreateExpenseRequest) (*ProjectExpense, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if req.Amount <= 0 {
		return nil, errors.New("expense amount must be positive")
	}
	cat := req.Category
	if cat == "" {
		cat = ExpenseConveyance
	}
	e := &ProjectExpense{
		ProjectID:   projectID,
		Category:    cat,
		Amount:      req.Amount,
		ExpenseDate: strings.TrimSpace(req.ExpenseDate),
		Description: strings.TrimSpace(req.Description),
		ReceiptKey:  strings.TrimSpace(req.ReceiptKey),
		SubmittedBy: actorName,
	}
	if err := s.repo.CreateExpense(ctx, sc.TenantDB, e); err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "EXPENSE_ADDED", fmt.Sprintf("%s: %.2f", e.Category, e.Amount))
	return e, nil
}

// ApproveExpense approves a site expense (owner/admin only).
func (s *Service) ApproveExpense(ctx context.Context, projectID, expenseID, actorID, actorName, role string) (*ProjectExpense, error) {
	if !HasAllProjectsAccess(role) {
		return nil, ErrProjectForbidden
	}
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	e, err := s.repo.ApproveExpense(ctx, sc.TenantDB, projectID, expenseID, actorID)
	if err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "EXPENSE_APPROVED", fmt.Sprintf("%s: %.2f", e.Category, e.Amount))
	return e, nil
}

// ReverseExpense marks an expense REVERSED with a mandatory reason (never deletes).
func (s *Service) ReverseExpense(ctx context.Context, projectID, expenseID, actorID, actorName, role, reason string) (*ProjectExpense, error) {
	if !HasAllProjectsAccess(role) {
		return nil, ErrProjectForbidden
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, errors.New("reversal reason is required")
	}
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	e, err := s.repo.ReverseExpense(ctx, sc.TenantDB, projectID, expenseID, actorID, reason)
	if err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "EXPENSE_REVERSED", fmt.Sprintf("%s %.2f reversed: %s", e.Category, e.Amount, reason))
	return e, nil
}

// AddFile attaches R2 object metadata to a project.
func (s *Service) AddFile(ctx context.Context, projectID, actorID, actorName string, req AddProjectFileRequest) (*ProjectFile, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.FileKey) == "" {
		return nil, errors.New("title and file_key are required")
	}
	cat := strings.ToUpper(strings.TrimSpace(req.Category))
	if cat == "" {
		cat = "OTHER"
	}
	f := &ProjectFile{
		ProjectID:       projectID,
		Category:        cat,
		Title:           strings.TrimSpace(req.Title),
		FileKey:         strings.TrimSpace(req.FileKey),
		MimeType:        strings.TrimSpace(req.MimeType),
		SizeBytes:       req.SizeBytes,
		IsClientVisible: req.IsClientVisible,
		UploadedBy:      actorName,
	}
	if err := s.repo.AddFile(ctx, sc.TenantDB, f); err != nil {
		return nil, err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "FILE_ADDED", f.Title)
	return f, nil
}

// DeleteFile removes an attachment metadata entry.
func (s *Service) DeleteFile(ctx context.Context, projectID, fileID, actorID, actorName string) error {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteFile(ctx, sc.TenantDB, projectID, fileID); err != nil {
		return err
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, "FILE_DELETED", fileID)
	return nil
}

// ConfigurePortal enables/disables the client portal and hashes a 6-digit PIN via Argon2id.
func (s *Service) ConfigurePortal(ctx context.Context, projectID, actorID, actorName, role string, req ConfigurePortalRequest) error {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return err
	}
	p, err := s.repo.GetProjectByID(ctx, sc.TenantDB, projectID)
	if err != nil {
		return err
	}
	if !CanManageProjectPlan(role, actorID, p.ManagerID) {
		return ErrProjectForbidden
	}
	pinHash := ""
	if strings.TrimSpace(req.PIN) != "" {
		pin := strings.TrimSpace(req.PIN)
		if err := ValidatePIN(pin); err != nil {
			return err
		}
		pinHash, err = hasher.HashPassword(pin)
		if err != nil {
			return err
		}
	}
	if err := s.repo.UpdatePortalConfig(ctx, sc.TenantDB, projectID, req.Enabled, pinHash); err != nil {
		return err
	}
	action := "PORTAL_DISABLED"
	if req.Enabled {
		action = "PORTAL_ENABLED"
	}
	s.repo.LogActivity(ctx, sc.TenantDB, projectID, actorID, actorName, action, "Client portal updated")
	return nil
}

// PostStaffPortalMessage appends a staff reply to the project portal thread.
func (s *Service) PostStaffPortalMessage(ctx context.Context, projectID, actorID, actorName string, req PostPortalMessageRequest) (*PortalMessage, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		return nil, errors.New("message body is required")
	}
	m := &PortalMessage{
		ProjectID:   projectID,
		SenderType:  "STAFF",
		SenderName:  actorName,
		MessageType: "COMMENT",
		Body:        body,
	}
	if err := s.repo.AddPortalMessage(ctx, sc.TenantDB, m); err != nil {
		return nil, err
	}
	return m, nil
}

// VerifyPortalAccess checks portal enabled status, 5-strike lockout, and Argon2id PIN hash.
func (s *Service) VerifyPortalAccess(ctx context.Context, projectNumber, pin string) (*Project, error) {
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	p, pinHash, err := s.repo.GetPortalAuthByNumber(ctx, sc.TenantDB, strings.TrimSpace(projectNumber))
	if err != nil {
		return nil, err
	}
	if !p.PortalEnabled || pinHash == "" {
		return nil, ErrPortalDisabled
	}
	if IsPortalLocked(p.PortalFailedAttempts) {
		return nil, ErrPortalLocked
	}
	ok, err := hasher.ComparePassword(strings.TrimSpace(pin), pinHash)
	if err != nil || !ok {
		s.repo.RecordPortalAuthAttempt(ctx, sc.TenantDB, p.ID, false)
		return nil, ErrInvalidPIN
	}
	s.repo.RecordPortalAuthAttempt(ctx, sc.TenantDB, p.ID, true)
	return p, nil
}

// GetPortalView returns strictly sanitized public project data (no cost, quotes, margin, or internal notes).
func (s *Service) GetPortalView(ctx context.Context, projectNumber, pin string) (*PortalView, error) {
	p, err := s.VerifyPortalAccess(ctx, projectNumber, pin)
	if err != nil {
		return nil, err
	}
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	items, _ := s.repo.ListItems(ctx, sc.TenantDB, p.ID)
	challans, _ := s.repo.ListChallans(ctx, sc.TenantDB, p.ID)
	logs, _ := s.repo.ListInstallLogs(ctx, sc.TenantDB, p.ID)
	milestones, _ := s.repo.ListMilestones(ctx, sc.TenantDB, p.ID)
	files, _ := s.repo.ListFiles(ctx, sc.TenantDB, p.ID, true)
	messages, _ := s.repo.ListPortalMessages(ctx, sc.TenantDB, p.ID)
	pos, _ := s.repo.ListPurchaseOrders(ctx, sc.TenantDB, p.ID)

	pubItems := make([]PortalPublicItem, 0, len(items))
	hasDelivered := false
	for _, it := range items {
		if it.IsVariation && it.VariationStatus == "REJECTED" {
			continue
		}
		if it.DeliveredQty > 0 {
			hasDelivered = true
		}
		pubItems = append(pubItems, PortalPublicItem{
			Description:  it.Description,
			Unit:         it.Unit,
			Qty:          it.Qty,
			DeliveredQty: it.DeliveredQty,
		})
	}
	var maxProgress float64
	for _, l := range logs {
		if l.ProgressPct > maxProgress {
			maxProgress = l.ProgressPct
		}
	}
	hasPaid := false
	for _, m := range milestones {
		if m.PaidAmount > 0 {
			hasPaid = true
			break
		}
	}
	approved := p.Status != StatusSurvey && p.Status != StatusPlanning && p.Status != StatusCancelled
	workflow := ComputeWorkflowSteps(WorkflowInput{
		HasAddressAndContact: strings.TrimSpace(p.SiteAddress) != "",
		HasVisitOrFile:       len(files) > 0 || len(logs) > 0,
		HasItems:             len(pubItems) > 0,
		AllItemsPriced:       len(pubItems) > 0,
		ApprovedByClient:     approved,
		HasSupplierOrder:     len(pos) > 0,
		HasDeliveries:        hasDelivered || len(challans) > 0,
		HasInvoiceAndPayment: hasPaid,
	})

	return &PortalView{
		ProjectNumber: p.ProjectNumber,
		Name:          p.Name,
		ProjectType:   p.ProjectType,
		Status:        p.Status,
		CompanyName:   p.CompanyName,
		SiteAddress:   p.SiteAddress,
		StartDate:     p.StartDate,
		Deadline:      p.Deadline,
		HandoverDate:  p.HandoverDate,
		ProgressPct:   maxProgress,
		Workflow:      workflow,
		Items:         pubItems,
		Challans:      challans,
		InstallLogs:   logs,
		Milestones:    milestones,
		Files:         files,
		Messages:      messages,
	}, nil
}

// PostClientPortalMessage appends a PIN-authenticated client message to the project thread.
func (s *Service) PostClientPortalMessage(ctx context.Context, projectNumber string, req PostPortalMessageRequest) (*PortalMessage, error) {
	p, err := s.VerifyPortalAccess(ctx, projectNumber, req.PIN)
	if err != nil {
		return nil, err
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		return nil, errors.New("message body is required")
	}
	msgType := strings.ToUpper(strings.TrimSpace(req.MessageType))
	switch msgType {
	case "COMMENT", "CHANGE_REQUEST", "PROBLEM", "EXTRA_WORK_APPROVAL":
	default:
		msgType = "COMMENT"
	}
	sender := strings.TrimSpace(req.SenderName)
	if sender == "" {
		sender = p.CompanyName
	}
	sc, err := storeCtx.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	m := &PortalMessage{
		ProjectID:   p.ID,
		SenderType:  "CLIENT",
		SenderName:  sender,
		MessageType: msgType,
		Body:        body,
	}
	if err := s.repo.AddPortalMessage(ctx, sc.TenantDB, m); err != nil {
		return nil, err
	}
	return m, nil
}

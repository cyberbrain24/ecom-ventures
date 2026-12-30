package projects

import (
	"errors"
	"fmt"
	"strings"
)

const (
	// MaxPortalPinAttempts locks the client portal after 5 consecutive wrong codes.
	MaxPortalPinAttempts = 5
)

// HasAllProjectsAccess reports whether a role can see every project in the store.
func HasAllProjectsAccess(role string) bool {
	switch strings.ToUpper(strings.TrimSpace(role)) {
	case "SUPER_ADMIN", "STORE_OWNER", "STORE_ADMIN":
		return true
	default:
		return false
	}
}

// CanAccessProject enforces manager/team/all-projects visibility.
func CanAccessProject(role, userID string, managerID *string, teamIDs []string) bool {
	if HasAllProjectsAccess(role) {
		return true
	}
	if managerID != nil && *managerID == userID {
		return true
	}
	for _, id := range teamIDs {
		if id == userID {
			return true
		}
	}
	return false
}

// CanManageProjectPlan restricts plan, contract money, and customer edits to manager or all-projects roles.
func CanManageProjectPlan(role, userID string, managerID *string) bool {
	if HasAllProjectsAccess(role) {
		return true
	}
	return managerID != nil && *managerID == userID
}

// IsPortalLocked returns true when failed PIN attempts have reached the lockout threshold.
func IsPortalLocked(failedAttempts int) bool {
	return failedAttempts >= MaxPortalPinAttempts
}

// ComputeMoneyBar calculates Projected Profit, Realized Profit, and Cash Position cleanly.
// Reversed expenses must already be excluded by the caller before passing activeExpenses.
func ComputeMoneyBar(items []ProjectItem, activeExpenses, invoiced, collected, paidOut float64) MoneyBar {
	var quoted, itemCost, totalQty, deliveredQty float64
	for _, it := range items {
		if it.IsVariation && it.VariationStatus == "REJECTED" {
			continue
		}
		quoted += it.Qty * it.QuotedUnitPrice
		itemCost += it.Qty * it.CostUnitPrice
		totalQty += it.Qty
		deliveredQty += it.DeliveredQty
	}

	estCost := itemCost + activeExpenses
	projected := quoted - estCost
	margin := 0.0
	if quoted > 0 {
		margin = (projected / quoted) * 100
	}
	deliveredPct := 0.0
	if totalQty > 0 {
		deliveredPct = (deliveredQty / totalQty) * 100
		if deliveredPct > 100 {
			deliveredPct = 100
		}
	}

	return MoneyBar{
		Quoted:          quoted,
		EstimatedCost:   estCost,
		ProjectedProfit: projected,
		ProjectedMargin: margin,
		DeliveredPct:    deliveredPct,
		Invoiced:        invoiced,
		RealizedProfit:  invoiced - estCost,
		Collected:       collected,
		PaidOut:         paidOut,
		CashPosition:    collected - paidOut,
	}
}

// PickBestSupplierQuotes returns the lowest-priced quote per item.
// Ties break in favor of shorter lead_time_days.
func PickBestSupplierQuotes(quotes []SupplierQuote) map[string]SupplierQuote {
	best := make(map[string]SupplierQuote)
	for _, q := range quotes {
		if q.UnitPrice <= 0 {
			continue
		}
		cur, exists := best[q.ItemID]
		if !exists || q.UnitPrice < cur.UnitPrice || (q.UnitPrice == cur.UnitPrice && q.LeadTimeDays < cur.LeadTimeDays) {
			best[q.ItemID] = q
		}
	}
	return best
}

// WorkflowInput captures completion booleans for the 8-step guided project workflow.
type WorkflowInput struct {
	HasAddressAndContact bool
	HasVisitOrFile       bool
	HasItems             bool
	AllItemsPriced       bool
	ApprovedByClient     bool
	HasSupplierOrder     bool
	HasDeliveries        bool
	HasInvoiceAndPayment bool
}

// ComputeWorkflowSteps returns all 8 steps with Step 7 (Site Deliveries) explicitly
// ordered BEFORE Step 8 (Billing & Payments) and flags the first incomplete step as IsNext.
func ComputeWorkflowSteps(in WorkflowInput) []WorkflowStep {
	steps := []WorkflowStep{
		{Number: 1, Key: "client_site", Label: "Client & Site", Done: in.HasAddressAndContact},
		{Number: 2, Key: "visits_files", Label: "Visits & Files", Done: in.HasVisitOrFile},
		{Number: 3, Key: "requirements", Label: "Client Requirements", Done: in.HasItems},
		{Number: 4, Key: "supplier_prices", Label: "Supplier Prices", Done: in.AllItemsPriced},
		{Number: 5, Key: "approval", Label: "Quote & Approval", Done: in.ApprovedByClient},
		{Number: 6, Key: "supplier_orders", Label: "Supplier Orders", Done: in.HasSupplierOrder},
		{Number: 7, Key: "deliveries", Label: "Site Deliveries (DC)", Done: in.HasDeliveries},
		{Number: 8, Key: "billing", Label: "Billing & Payments", Done: in.HasInvoiceAndPayment},
	}
	for i := range steps {
		if !steps[i].Done {
			steps[i].IsNext = true
			break
		}
	}
	return steps
}

// AreAllItemsPriced returns true when there is at least one active item and every item has cost > 0.
func AreAllItemsPriced(items []ProjectItem) bool {
	active := 0
	for _, it := range items {
		if it.IsVariation && it.VariationStatus == "REJECTED" {
			continue
		}
		active++
		if it.CostUnitPrice <= 0 {
			return false
		}
	}
	return active > 0
}

// ValidatePartialPOQty guards against ordering more than BOQ qty * (1 + waste_pct/100)
// across all non-cancelled POs unless a manager explicitly overrides.
func ValidatePartialPOQty(itemQty, wastePct, alreadyOrdered, newQty float64, managerOverride bool) error {
	if newQty <= 0 {
		return errors.New("purchase order qty must be greater than zero")
	}
	if managerOverride {
		return nil
	}
	maxAllowed := itemQty * (1 + wastePct/100.0)
	if alreadyOrdered+newQty > maxAllowed+0.0001 {
		return fmt.Errorf("over-order blocked: max allowed %.3f (already ordered %.3f, requested %.3f)", maxAllowed, alreadyOrdered, newQty)
	}
	return nil
}

// ValidateChallanDeliveryQty guards against over-delivery (or returning more than delivered).
func ValidateChallanDeliveryQty(itemQty, wastePct, alreadyDelivered, newQty float64, direction ChallanDirection, managerOverride bool) error {
	if newQty <= 0 {
		return errors.New("challan qty must be greater than zero")
	}
	if direction == ChallanReturn || direction == ChallanWastage {
		if newQty > alreadyDelivered+0.0001 {
			return fmt.Errorf("cannot %s %.3f when only %.3f has been delivered", strings.ToLower(string(direction)), newQty, alreadyDelivered)
		}
		return nil
	}
	if managerOverride {
		return nil
	}
	maxAllowed := itemQty * (1 + wastePct/100.0)
	if alreadyDelivered+newQty > maxAllowed+0.0001 {
		return fmt.Errorf("over-delivery blocked: max allowed %.3f (delivered %.3f, requested %.3f)", maxAllowed, alreadyDelivered, newQty)
	}
	return nil
}

// ValidateBillableQty caps item billing at delivered_qty - billed_qty.
func ValidateBillableQty(deliveredQty, alreadyBilled, newBillQty float64) error {
	if newBillQty <= 0 {
		return errors.New("billed qty must be greater than zero")
	}
	if alreadyBilled+newBillQty > deliveredQty+0.0001 {
		return fmt.Errorf("cannot bill %.3f: only %.3f delivered and not yet billed", newBillQty, deliveredQty-alreadyBilled)
	}
	return nil
}

// ValidateInstallProgress enforces monotonic daily installation progress unless a manager overrides.
func ValidateInstallProgress(previousMax, newProgress float64, managerOverride bool) error {
	if newProgress < 0 || newProgress > 100 {
		return errors.New("progress_pct must be between 0 and 100")
	}
	if !managerOverride && newProgress < previousMax {
		return fmt.Errorf("progress cannot decrease from %.1f%% to %.1f%% without manager override", previousMax, newProgress)
	}
	return nil
}

// ComputeActiveExpenses sums all expenses excluding REVERSED entries.
func ComputeActiveExpenses(expenses []ProjectExpense) float64 {
	var total float64
	for _, e := range expenses {
		if e.Status == "REVERSED" {
			continue
		}
		total += e.Amount
	}
	return total
}

// FormatChallanNumber produces a per-project sequential challan label (e.g. DC-1, DC-2).
func FormatChallanNumber(seq int) string {
	return fmt.Sprintf("DC-%d", seq)
}

// ValidatePIN checks that a client portal PIN is exactly 6 ASCII digits.
func ValidatePIN(pin string) error {
	if len(pin) != 6 {
		return errors.New("portal PIN must be exactly 6 digits")
	}
	for i := 0; i < len(pin); i++ {
		if pin[i] < '0' || pin[i] > '9' {
			return errors.New("portal PIN must contain digits only")
		}
	}
	return nil
}

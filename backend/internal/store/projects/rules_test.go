package projects

import "testing"

func TestAccessAndPortalLockout(t *testing.T) {
	mgr := "user-mgr"
	if !CanAccessProject("STORE_OWNER", "owner", &mgr, nil) {
		t.Fatal("owner should access every project")
	}
	if !CanAccessProject("STORE_STAFF", "user-mgr", &mgr, nil) {
		t.Fatal("manager should access own project")
	}
	if !CanAccessProject("STORE_STAFF", "user-team", &mgr, []string{"user-team"}) {
		t.Fatal("team member should access assigned project")
	}
	if CanAccessProject("STORE_STAFF", "stranger", &mgr, []string{"user-team"}) {
		t.Fatal("unrelated staff should not access project")
	}
	if !IsPortalLocked(5) || IsPortalLocked(4) {
		t.Fatal("portal should lock at 5 failed attempts")
	}
}

func TestComputeMoneyBar(t *testing.T) {
	items := []ProjectItem{
		{Qty: 10, QuotedUnitPrice: 1000, CostUnitPrice: 700, DeliveredQty: 5},
		{Qty: 2, QuotedUnitPrice: 500, CostUnitPrice: 300, DeliveredQty: 2, IsVariation: true, VariationStatus: "REJECTED"},
	}
	bar := ComputeMoneyBar(items, 500, 6000, 4000, 3500)
	if bar.Quoted != 10000 {
		t.Fatalf("expected quoted 10000, got %.2f", bar.Quoted)
	}
	if bar.EstimatedCost != 7500 {
		t.Fatalf("expected est cost 7500, got %.2f", bar.EstimatedCost)
	}
	if bar.ProjectedProfit != 2500 {
		t.Fatalf("expected projected profit 2500, got %.2f", bar.ProjectedProfit)
	}
	if bar.RealizedProfit != -1500 {
		t.Fatalf("expected realized profit -1500, got %.2f", bar.RealizedProfit)
	}
	if bar.CashPosition != 500 {
		t.Fatalf("expected cash position 500, got %.2f", bar.CashPosition)
	}
	if bar.DeliveredPct != 50 {
		t.Fatalf("expected delivered pct 50, got %.2f", bar.DeliveredPct)
	}
}

func TestPickBestSupplierQuotesTieBreaker(t *testing.T) {
	quotes := []SupplierQuote{
		{ItemID: "item-1", SupplierName: "Slow Co", UnitPrice: 500, LeadTimeDays: 7},
		{ItemID: "item-1", SupplierName: "Fast Co", UnitPrice: 500, LeadTimeDays: 2},
		{ItemID: "item-1", SupplierName: "Pricey Co", UnitPrice: 650, LeadTimeDays: 1},
	}
	best := PickBestSupplierQuotes(quotes)
	if best["item-1"].SupplierName != "Fast Co" {
		t.Fatalf("expected Fast Co to win tie, got %s", best["item-1"].SupplierName)
	}
}

func TestWorkflowHighlightsDeliveriesBeforeBilling(t *testing.T) {
	steps := ComputeWorkflowSteps(WorkflowInput{
		HasAddressAndContact: true,
		HasVisitOrFile:       true,
		HasItems:             true,
		AllItemsPriced:       true,
		ApprovedByClient:     true,
		HasSupplierOrder:     true,
		HasDeliveries:        false,
		HasInvoiceAndPayment: false,
	})
	if !steps[6].IsNext || steps[6].Key != "deliveries" {
		t.Fatalf("expected step 7 (deliveries) to be next, got %+v", steps)
	}
}

func TestPartialPOAndChallanGuards(t *testing.T) {
	// Item qty 10 + 10% waste = 11.0 max allowed.
	if err := ValidatePartialPOQty(10, 10, 6, 5, false); err != nil {
		t.Fatalf("expected 6+5=11 to be allowed with 10%% waste, got %v", err)
	}
	if err := ValidatePartialPOQty(10, 10, 6, 6, false); err == nil {
		t.Fatal("expected over-ordering without override to fail")
	}
	if err := ValidatePartialPOQty(10, 10, 6, 6, true); err != nil {
		t.Fatalf("expected manager override to allow over-order, got %v", err)
	}
	if err := ValidateChallanDeliveryQty(10, 0, 8, 3, ChallanDelivery, false); err == nil {
		t.Fatal("expected over-delivery without override to fail")
	}
	if err := ValidateChallanDeliveryQty(10, 0, 8, 3, ChallanReturn, false); err != nil {
		t.Fatalf("expected return within delivered qty to succeed, got %v", err)
	}
	if err := ValidateChallanDeliveryQty(10, 0, 2, 3, ChallanReturn, false); err == nil {
		t.Fatal("expected returning more than delivered to fail")
	}
	if got := FormatChallanNumber(3); got != "DC-3" {
		t.Fatalf("expected DC-3, got %s", got)
	}
}

func TestBillingInstallProgressExpensesAndPIN(t *testing.T) {
	if err := ValidateBillableQty(5, 3, 2); err != nil {
		t.Fatalf("expected billing up to delivered qty to pass, got %v", err)
	}
	if err := ValidateBillableQty(5, 3, 3); err == nil {
		t.Fatal("expected over-billing past delivered qty to fail")
	}
	if err := ValidateInstallProgress(40, 35, false); err == nil {
		t.Fatal("expected progress regression without override to fail")
	}
	if err := ValidateInstallProgress(40, 35, true); err != nil {
		t.Fatalf("expected override to allow progress correction, got %v", err)
	}
	total := ComputeActiveExpenses([]ProjectExpense{
		{Amount: 500, Status: "SUBMITTED"},
		{Amount: 750, Status: "APPROVED"},
		{Amount: 1000, Status: "REVERSED"},
	})
	if total != 1250 {
		t.Fatalf("expected active expenses 1250 (excluding REVERSED), got %.2f", total)
	}
	if err := ValidatePIN("123456"); err != nil {
		t.Fatalf("expected valid 6-digit PIN, got %v", err)
	}
	if err := ValidatePIN("12ab"); err == nil {
		t.Fatal("expected invalid PIN to fail")
	}
}

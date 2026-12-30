package catalog

import (
	"testing"
	"time"

	storeModels "ecom-ventures/backend/internal/store/models"
)

func TestValidateBarcodeGS1(t *testing.T) {
	if err := ValidateBarcodeGS1(""); err != nil {
		t.Fatalf("empty barcode should be valid: %v", err)
	}
	if err := ValidateBarcodeGS1("4006381333931"); err != nil {
		t.Fatalf("valid EAN-13 rejected: %v", err)
	}
	if err := ValidateBarcodeGS1("4006381333932"); err == nil {
		t.Fatal("invalid EAN-13 check digit should fail")
	}
	if err := ValidateBarcodeGS1("SKU-ABC-123"); err != nil {
		t.Fatalf("alphanumeric barcode should be allowed: %v", err)
	}
}

func TestValidateTradeAndServiceRules(t *testing.T) {
	if err := ValidateHSCode("847130"); err != nil {
		t.Fatalf("valid HS code rejected: %v", err)
	}
	if err := ValidateHSCode("12"); err == nil {
		t.Fatal("too-short HS code should fail")
	}
	if err := ValidateCountryCode("BD"); err != nil {
		t.Fatalf("valid country code rejected: %v", err)
	}
	if err := ValidateCountryCode("BGD"); err == nil {
		t.Fatal("3-letter country code should fail")
	}
	if err := ValidateBillingUnit(storeModels.ProductTypeService, "PER_HOUR"); err != nil {
		t.Fatalf("valid service billing unit rejected: %v", err)
	}
	if err := ValidateBillingUnit(storeModels.ProductTypePhysical, "PER_HOUR"); err == nil {
		t.Fatal("billing unit on physical product should fail")
	}
	if err := ValidateCategoryDepth(10); err == nil {
		t.Fatal("depth 10 parent should block child creation")
	}
}

func TestEffectiveVariantPrice(t *testing.T) {
	now := time.Now().UTC()
	offer := 950.0
	past := now.Add(-1 * time.Hour)
	future := now.Add(1 * time.Hour)

	if got := EffectiveVariantPrice(1200, &offer, &past, &future, now); got != 950 {
		t.Fatalf("expected active offer 950, got %.2f", got)
	}
	if got := EffectiveVariantPrice(1200, &offer, &future, nil, now); got != 1200 {
		t.Fatalf("expected base price before offer starts, got %.2f", got)
	}
	if got := EffectiveVariantPrice(1200, &offer, nil, &past, now); got != 1200 {
		t.Fatalf("expected base price after offer ends, got %.2f", got)
	}
}

func TestValidateSpecsAgainstSchema(t *testing.T) {
	schema := []SpecFieldDef{
		{Key: "ram_gb", Label: "RAM", Type: "number", Required: true},
		{Key: "condition", Label: "Condition", Type: "select", Options: []string{"New", "Refurbished"}},
	}
	if err := ValidateSpecsAgainstSchema(map[string]interface{}{"ram_gb": float64(16), "condition": "New"}, schema); err != nil {
		t.Fatalf("valid specs rejected: %v", err)
	}
	if err := ValidateSpecsAgainstSchema(map[string]interface{}{"condition": "New"}, schema); err == nil {
		t.Fatal("missing required spec should fail")
	}
	if err := ValidateSpecsAgainstSchema(map[string]interface{}{"ram_gb": float64(16), "condition": "Used"}, schema); err == nil {
		t.Fatal("invalid select option should fail")
	}
}

func TestRequiresPriceApprovalAndCostVisibility(t *testing.T) {
	threshold := 10.0
	if RequiresPriceApproval(100, 108, &threshold, false) {
		t.Fatal("8% change should not require approval at 10% threshold")
	}
	if !RequiresPriceApproval(100, 120, &threshold, false) {
		t.Fatal("20% change should require approval at 10% threshold")
	}
	if RequiresPriceApproval(100, 500, &threshold, true) {
		t.Fatal("new product initial price should not require approval")
	}
	if !RequiresPriceApproval(0, 100, &threshold, false) {
		t.Fatal("change from zero price should require approval")
	}
	if RequiresPriceApproval(100, 500, nil, false) {
		t.Fatal("nil threshold should disable approval workflow")
	}
	if !CanViewCostAndProfit("STORE_OWNER") || CanViewCostAndProfit("STORE_STAFF") {
		t.Fatal("unexpected cost/profit RBAC result")
	}
}

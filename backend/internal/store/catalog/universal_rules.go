package catalog

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	storeModels "ecom-ventures/backend/internal/store/models"
)

const (
	// MaxCategoryDepth limits category tree nesting so recursive CTEs remain fast and acyclic.
	MaxCategoryDepth = 10
	// MaxKeyFeatures limits scannable bullet points per product.
	MaxKeyFeatures = 12
)

var (
	barcodeFormatRegex = regexp.MustCompile(`^[A-Za-z0-9-]{3,40}$`)
	digitsOnlyRegex    = regexp.MustCompile(`^[0-9]+$`)
	hsCodeRegex        = regexp.MustCompile(`^[0-9]{4,10}$`)
	countryCodeRegex   = regexp.MustCompile(`^[A-Z]{2}$`)
)

// SpecFieldDef defines one optional category-scoped specification attribute.
type SpecFieldDef struct {
	Key       string   `json:"key"`
	Label     string   `json:"label"`
	Type      string   `json:"type"` // text, number, boolean, select
	Unit      string   `json:"unit,omitempty"`
	Required  bool     `json:"required"`
	SortOrder int      `json:"sort_order"`
	Options   []string `json:"options,omitempty"`
}

// ValidateCategoryDepth ensures category nesting does not exceed MaxCategoryDepth.
func ValidateCategoryDepth(parentDepth int) error {
	if parentDepth >= MaxCategoryDepth {
		return fmt.Errorf("categories cannot nest deeper than %d levels", MaxCategoryDepth)
	}
	return nil
}

// ValidateBarcodeGS1 checks optional barcode syntax and verifies the GS1 check digit
// for numeric barcodes of length 8 (EAN-8), 12 (UPC-A), 13 (EAN-13), or 14 (GTIN-14).
func ValidateBarcodeGS1(raw string) error {
	code := strings.TrimSpace(raw)
	if code == "" {
		return nil
	}
	if !barcodeFormatRegex.MatchString(code) {
		return errors.New("barcode must be 3 to 40 letters, digits, or hyphens")
	}
	if digitsOnlyRegex.MatchString(code) {
		switch len(code) {
		case 8, 12, 13, 14:
			if !hasValidGS1CheckDigit(code) {
				return fmt.Errorf("barcode %q failed GS1 check-digit validation", code)
			}
		}
	}
	return nil
}

func hasValidGS1CheckDigit(digits string) bool {
	sum := 0
	n := len(digits)
	for i := 0; i < n-1; i++ {
		d := int(digits[n-2-i] - '0')
		if i%2 == 0 {
			sum += d * 3
		} else {
			sum += d
		}
	}
	expected := (10 - (sum % 10)) % 10
	actual := int(digits[n-1] - '0')
	return expected == actual
}

// ValidateHSCode validates optional customs HS codes (4 to 10 digits).
func ValidateHSCode(raw string) error {
	code := strings.TrimSpace(raw)
	if code == "" {
		return nil
	}
	if !hsCodeRegex.MatchString(code) {
		return errors.New("HS code must be 4 to 10 digits")
	}
	return nil
}

// ValidateCountryCode validates optional 2-letter ISO country codes.
func ValidateCountryCode(raw string) error {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if code == "" {
		return nil
	}
	if !countryCodeRegex.MatchString(code) {
		return errors.New("country of origin must be a 2-letter ISO code")
	}
	return nil
}

// ValidateBillingUnit ensures billing_unit is set only on SERVICE products and uses a known value.
func ValidateBillingUnit(pt storeModels.ProductType, raw string) error {
	unit := strings.ToUpper(strings.TrimSpace(raw))
	if unit == "" {
		return nil
	}
	if pt != storeModels.ProductTypeService {
		return errors.New("billing_unit is allowed only for SERVICE products")
	}
	switch unit {
	case "PER_JOB", "PER_HOUR", "PER_MONTH", "PER_YEAR":
		return nil
	default:
		return fmt.Errorf("invalid billing_unit %q", raw)
	}
}

// NormalizeKeyFeatures trims blanks and enforces MaxKeyFeatures.
func NormalizeKeyFeatures(raw []string) ([]string, error) {
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) > MaxKeyFeatures {
		return nil, fmt.Errorf("a product can have at most %d key features", MaxKeyFeatures)
	}
	return out, nil
}

// ValidateSpecsAgainstSchema checks product specs against optional category spec definitions.
// When schema is empty, any specs payload is accepted so non-IT stores remain unrestricted.
func ValidateSpecsAgainstSchema(specs map[string]interface{}, schema []SpecFieldDef) error {
	if len(schema) == 0 {
		return nil
	}
	for _, field := range schema {
		val, present := specs[field.Key]
		empty := !present || val == nil || strings.TrimSpace(fmt.Sprintf("%v", val)) == ""
		if field.Required && empty {
			return fmt.Errorf("required spec %q is missing", field.Label)
		}
		if empty {
			continue
		}
		switch strings.ToLower(field.Type) {
		case "number":
			switch val.(type) {
			case float64, float32, int, int64:
			default:
				return fmt.Errorf("spec %q must be a number", field.Label)
			}
		case "boolean":
			if _, ok := val.(bool); !ok {
				return fmt.Errorf("spec %q must be a boolean", field.Label)
			}
		case "select":
			if len(field.Options) > 0 {
				str := fmt.Sprintf("%v", val)
				found := false
				for _, opt := range field.Options {
					if opt == str {
						found = true
						break
					}
				}
				if !found {
					return fmt.Errorf("spec %q must be one of the allowed options", field.Label)
				}
			}
		}
	}
	return nil
}

// EffectiveVariantPrice is the single source of truth for retail price vs active dated offer price
// so storefront display and checkout always charge the exact same amount.
func EffectiveVariantPrice(basePrice float64, offerPrice *float64, startsAt, endsAt *time.Time, now time.Time) float64 {
	if offerPrice == nil || *offerPrice < 0 {
		return basePrice
	}
	if startsAt != nil && now.Before(*startsAt) {
		return basePrice
	}
	if endsAt != nil && now.After(*endsAt) {
		return basePrice
	}
	return *offerPrice
}

// CanViewCostAndProfit enforces role-based visibility for sensitive cost/margin fields.
func CanViewCostAndProfit(role string) bool {
	switch strings.ToUpper(strings.TrimSpace(role)) {
	case "SUPER_ADMIN", "STORE_OWNER", "STORE_ADMIN":
		return true
	default:
		return false
	}
}

// RequiresPriceApproval checks whether a price change must wait for manager approval
// based on an optional per-store threshold percentage (nil or <=0 disables approval).
func RequiresPriceApproval(oldPrice, newPrice float64, thresholdPct *float64, isNewProduct bool) bool {
	if isNewProduct || thresholdPct == nil || *thresholdPct <= 0 {
		return false
	}
	if oldPrice == newPrice {
		return false
	}
	if oldPrice <= 0 {
		return true
	}
	changePct := ((newPrice - oldPrice) / oldPrice) * 100
	if changePct < 0 {
		changePct = -changePct
	}
	return changePct > *thresholdPct
}

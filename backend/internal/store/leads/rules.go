package leads

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

var validStatuses = map[string]bool{
	"NEW":            true,
	"CONTACTED":      true,
	"INTERESTED":     true,
	"SITE_VISIT":     true,
	"QUOTATION_SENT": true,
	"NEGOTIATION":    true,
	"WON":            true,
	"LOST":           true,
}

var validSources = map[string]bool{
	"WEBSITE_FORM":       true,
	"MESSENGER":          true,
	"INSTAGRAM":          true,
	"WHATSAPP":           true,
	"EMAIL":              true,
	"LINKEDIN_MANUAL":    true,
	"META_LEAD_ADS":      true,
	"CSV_IMPORT":         true,
	"MANUAL":             true,
	"ABANDONED_CHECKOUT": true,
}

var validChannels = map[string]bool{
	"WEBSITE_FORM":    true,
	"EMAIL":           true,
	"MESSENGER":       true,
	"INSTAGRAM":       true,
	"WHATSAPP":        true,
	"LINKEDIN_MANUAL": true,
	"INTERNAL_NOTE":   true,
}

// NormalizeBDPhone strips non-digits and normalizes Bangladeshi numbers to 01XXXXXXXXX.
func NormalizeBDPhone(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digits := b.String()
	switch {
	case len(digits) == 15 && strings.HasPrefix(digits, "008801"):
		return digits[4:]
	case len(digits) == 13 && strings.HasPrefix(digits, "8801"):
		return digits[2:]
	case len(digits) == 10 && strings.HasPrefix(digits, "1"):
		return "0" + digits
	case len(digits) == 11 && strings.HasPrefix(digits, "01"):
		return digits
	default:
		return digits
	}
}

// IsValidStatus verifies a lead pipeline stage.
func IsValidStatus(status string) bool {
	return validStatuses[strings.ToUpper(strings.TrimSpace(status))]
}

// IsValidSource verifies a lead acquisition source.
func IsValidSource(source string) bool {
	return validSources[strings.ToUpper(strings.TrimSpace(source))]
}

// IsValidChannel verifies an inbox message channel.
func IsValidChannel(channel string) bool {
	return validChannels[strings.ToUpper(strings.TrimSpace(channel))]
}

// IsValidMode verifies RETAIL or B2B store mode.
func IsValidMode(mode string) bool {
	m := strings.ToUpper(strings.TrimSpace(mode))
	return m == "RETAIL" || m == "B2B"
}

// DetectAIHandoff checks whether an inbound message should trigger human takeover.
func DetectAIHandoff(message string, keywords []string) (bool, string) {
	lower := strings.ToLower(strings.TrimSpace(message))
	if lower == "" {
		return false, ""
	}
	for _, kw := range keywords {
		k := strings.ToLower(strings.TrimSpace(kw))
		if k != "" && strings.Contains(lower, k) {
			return true, fmt.Sprintf("Keyword match: %s", kw)
		}
	}
	return false, ""
}

// GenerateLeadCode returns a short human-readable code such as LD-482910.
func GenerateLeadCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "LD-100001"
	}
	return fmt.Sprintf("LD-%d", 100000+n.Int64())
}

// PreviewText trims and truncates message text for inbox list previews.
func PreviewText(text string, max int) string {
	clean := strings.Join(strings.Fields(strings.TrimSpace(text)), " ")
	runes := []rune(clean)
	if max <= 0 || len(runes) <= max {
		return clean
	}
	return string(runes[:max]) + "..."
}

// CleanFollowupDays sanitizes an editable list of follow-up day offsets.
func CleanFollowupDays(days []int) []int {
	seen := make(map[int]bool)
	out := make([]int, 0, len(days))
	for _, d := range days {
		if d > 0 && d <= 365 && !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	if len(out) == 0 {
		return []int{2, 5, 10}
	}
	return out
}

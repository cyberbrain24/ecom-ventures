package catalog

import "strings"

// NormalizeVideoURLs trims whitespace, discards blanks, deduplicates while preserving order,
// and mirrors the first URL into the legacy single video_url field (capped at 255 chars).
func NormalizeVideoURLs(videoURLs []string, legacySingle string) ([]string, string) {
	source := videoURLs
	if len(source) == 0 && strings.TrimSpace(legacySingle) != "" {
		source = []string{legacySingle}
	}

	seen := make(map[string]struct{}, len(source))
	cleaned := make([]string, 0, len(source))
	for _, raw := range source {
		u := strings.TrimSpace(raw)
		if u == "" {
			continue
		}
		if _, dup := seen[u]; dup {
			continue
		}
		seen[u] = struct{}{}
		cleaned = append(cleaned, u)
	}

	primary := ""
	if len(cleaned) > 0 {
		primary = cleaned[0]
		if len(primary) > 255 {
			primary = primary[:255]
		}
	}
	return cleaned, primary
}

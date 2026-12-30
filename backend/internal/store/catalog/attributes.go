package catalog

import (
	"fmt"
	"sort"
	"strings"
)

// AttributeDef describes one structured product attribute or filterable specification.
// Fashion stores use IsVariantAxis=true (Size, Color); IT/electronics stores (ryans.com style)
// use Filterable=true + Comparable=true + Group/Unit for rich sidebar filtering and comparison.
type AttributeDef struct {
	Key           string   `json:"key"`
	Label         string   `json:"label"`
	Group         string   `json:"group"`
	InputType     string   `json:"input_type"` // text | select | multi_select | number | boolean
	Unit          string   `json:"unit,omitempty"`
	Options       []string `json:"options,omitempty"`
	Filterable    bool     `json:"filterable"`
	Comparable    bool     `json:"comparable"`
	IsVariantAxis bool     `json:"is_variant_axis"`
	Required      bool     `json:"required"`
	SortOrder     int      `json:"sort_order"`
}

// AttributePreset bundles a reusable schema for one retail/service vertical.
type AttributePreset struct {
	Key         string         `json:"key"`
	Label       string         `json:"label"`
	Description string         `json:"description"`
	Attributes  []AttributeDef `json:"attributes"`
}

// FacetValueCount represents one selectable filter value and how many products match it.
type FacetValueCount struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// AttributeFacet represents one sidebar filter group computed from product specs.
type AttributeFacet struct {
	Key    string            `json:"key"`
	Label  string            `json:"label"`
	Group  string            `json:"group"`
	Unit   string            `json:"unit,omitempty"`
	Values []FacetValueCount `json:"values"`
}

// DefaultAttributePresets returns ready-to-use universal schemas covering Fashion,
// Ryans.com-style IT hardware/networking/CCTV/printers, and Services/Solutions.
func DefaultAttributePresets() []AttributePreset {
	return []AttributePreset{
		{
			Key:         "fashion",
			Label:       "Fashion & Apparel",
			Description: "SKU matrix variants (Size, Color) plus fabric, fit, and season filters.",
			Attributes: []AttributeDef{
				{Key: "size", Label: "Size", Group: "Variant", InputType: "select", Options: []string{"XS", "S", "M", "L", "XL", "XXL"}, Filterable: true, IsVariantAxis: true, SortOrder: 1},
				{Key: "color", Label: "Color", Group: "Variant", InputType: "select", Filterable: true, IsVariantAxis: true, SortOrder: 2},
				{Key: "fabric", Label: "Fabric / Material", Group: "General", InputType: "select", Options: []string{"Cotton", "Linen", "Silk", "Polyester", "Denim", "Wool", "Blend"}, Filterable: true, Comparable: true, SortOrder: 3},
				{Key: "fit", Label: "Fit", Group: "General", InputType: "select", Options: []string{"Regular", "Slim", "Oversized", "Relaxed"}, Filterable: true, SortOrder: 4},
				{Key: "pattern", Label: "Pattern", Group: "General", InputType: "select", Options: []string{"Solid", "Printed", "Embroidered", "Check", "Stripe"}, Filterable: true, SortOrder: 5},
				{Key: "season", Label: "Season", Group: "General", InputType: "select", Options: []string{"Summer", "Winter", "All Season", "Eid / Festive"}, Filterable: true, SortOrder: 6},
			},
		},
		{
			Key:         "laptop",
			Label:       "Laptop & Ultrabook (IT Retail)",
			Description: "Full ryans.com-style processor, RAM, storage, display, graphics, and OS filters.",
			Attributes: []AttributeDef{
				{Key: "processor_brand", Label: "Processor Brand", Group: "Performance", InputType: "select", Options: []string{"Intel", "AMD", "Apple", "Qualcomm"}, Filterable: true, Comparable: true, SortOrder: 1},
				{Key: "processor_model", Label: "Processor Series", Group: "Performance", InputType: "text", Filterable: true, Comparable: true, SortOrder: 2},
				{Key: "generation", Label: "Generation", Group: "Performance", InputType: "select", Options: []string{"11th Gen", "12th Gen", "13th Gen", "14th Gen", "Core Ultra", "Ryzen 5000", "Ryzen 7000", "Ryzen 8000", "M2", "M3", "M4"}, Filterable: true, Comparable: true, SortOrder: 3},
				{Key: "ram", Label: "RAM", Group: "Memory & Storage", InputType: "select", Unit: "GB", Options: []string{"4GB", "8GB", "16GB", "24GB", "32GB", "64GB"}, Filterable: true, Comparable: true, IsVariantAxis: true, SortOrder: 4},
				{Key: "storage", Label: "Storage", Group: "Memory & Storage", InputType: "select", Options: []string{"256GB SSD", "512GB SSD", "1TB SSD", "2TB SSD", "1TB HDD"}, Filterable: true, Comparable: true, IsVariantAxis: true, SortOrder: 5},
				{Key: "display_size", Label: "Display Size", Group: "Display", InputType: "select", Unit: "inch", Options: []string{"13.3", "14", "15.6", "16", "17.3"}, Filterable: true, Comparable: true, SortOrder: 6},
				{Key: "refresh_rate", Label: "Refresh Rate", Group: "Display", InputType: "select", Unit: "Hz", Options: []string{"60", "90", "120", "144", "165", "240"}, Filterable: true, Comparable: true, SortOrder: 7},
				{Key: "graphics", Label: "Graphics", Group: "Performance", InputType: "select", Options: []string{"Integrated", "RTX 2050", "RTX 3050", "RTX 4050", "RTX 4060", "RTX 4070", "Apple GPU"}, Filterable: true, Comparable: true, SortOrder: 8},
				{Key: "operating_system", Label: "Operating System", Group: "Software", InputType: "select", Options: []string{"Free DOS", "Windows 11 Home", "Windows 11 Pro", "macOS", "Ubuntu"}, Filterable: true, Comparable: true, SortOrder: 9},
				{Key: "color", Label: "Color", Group: "Design", InputType: "select", Filterable: true, IsVariantAxis: true, SortOrder: 10},
				{Key: "weight", Label: "Weight", Group: "Design", InputType: "number", Unit: "kg", Comparable: true, SortOrder: 11},
			},
		},
		{
			Key:         "desktop_component",
			Label:       "PC Components (CPU/MB/GPU/PSU)",
			Description: "Socket, chipset, DDR version, wattage, efficiency, and VRAM filters.",
			Attributes: []AttributeDef{
				{Key: "socket", Label: "CPU Socket", Group: "Compatibility", InputType: "select", Options: []string{"AM4", "AM5", "LGA1200", "LGA1700", "LGA1851"}, Filterable: true, Comparable: true, SortOrder: 1},
				{Key: "chipset", Label: "Chipset", Group: "Compatibility", InputType: "text", Filterable: true, Comparable: true, SortOrder: 2},
				{Key: "memory_type", Label: "Memory Type", Group: "Memory", InputType: "select", Options: []string{"DDR4", "DDR5"}, Filterable: true, Comparable: true, SortOrder: 3},
				{Key: "form_factor", Label: "Form Factor", Group: "Design", InputType: "select", Options: []string{"ATX", "Micro-ATX", "Mini-ITX", "E-ATX"}, Filterable: true, Comparable: true, SortOrder: 4},
				{Key: "wattage", Label: "Wattage", Group: "Power", InputType: "select", Unit: "W", Options: []string{"450", "550", "650", "750", "850", "1000", "1200"}, Filterable: true, Comparable: true, SortOrder: 5},
				{Key: "efficiency", Label: "Efficiency Rating", Group: "Power", InputType: "select", Options: []string{"80+ White", "80+ Bronze", "80+ Gold", "80+ Platinum"}, Filterable: true, Comparable: true, SortOrder: 6},
				{Key: "vram", Label: "VRAM", Group: "Graphics", InputType: "select", Unit: "GB", Options: []string{"4GB", "6GB", "8GB", "12GB", "16GB", "24GB"}, Filterable: true, Comparable: true, SortOrder: 7},
			},
		},
		{
			Key:         "monitor",
			Label:       "Monitor & Display",
			Description: "Screen size, panel type, resolution, refresh rate, and response time filters.",
			Attributes: []AttributeDef{
				{Key: "screen_size", Label: "Screen Size", Group: "Display", InputType: "select", Unit: "inch", Options: []string{"21.5", "22", "23.8", "24", "27", "32", "34"}, Filterable: true, Comparable: true, SortOrder: 1},
				{Key: "panel_type", Label: "Panel Type", Group: "Display", InputType: "select", Options: []string{"IPS", "VA", "TN", "OLED", "Mini-LED"}, Filterable: true, Comparable: true, SortOrder: 2},
				{Key: "resolution", Label: "Resolution", Group: "Display", InputType: "select", Options: []string{"FHD (1920x1080)", "2K QHD (2560x1440)", "4K UHD (3840x2160)", "Ultrawide"}, Filterable: true, Comparable: true, SortOrder: 3},
				{Key: "refresh_rate", Label: "Refresh Rate", Group: "Display", InputType: "select", Unit: "Hz", Options: []string{"60", "75", "100", "120", "144", "165", "180", "240"}, Filterable: true, Comparable: true, SortOrder: 4},
				{Key: "response_time", Label: "Response Time", Group: "Display", InputType: "select", Unit: "ms", Options: []string{"0.5", "1", "2", "4", "5"}, Filterable: true, Comparable: true, SortOrder: 5},
				{Key: "curved", Label: "Curved", Group: "Design", InputType: "boolean", Filterable: true, Comparable: true, SortOrder: 6},
			},
		},
		{
			Key:         "networking",
			Label:       "Networking (Router / Switch / AP)",
			Description: "WiFi standard, speed class, ports, PoE, and antenna filters.",
			Attributes: []AttributeDef{
				{Key: "wifi_standard", Label: "WiFi Standard", Group: "Wireless", InputType: "select", Options: []string{"WiFi 5 (AC)", "WiFi 6 (AX)", "WiFi 6E", "WiFi 7 (BE)"}, Filterable: true, Comparable: true, SortOrder: 1},
				{Key: "speed_class", Label: "Speed Class", Group: "Performance", InputType: "select", Options: []string{"N300", "AC1200", "AX1500", "AX1800", "AX3000", "AX5400"}, Filterable: true, Comparable: true, SortOrder: 2},
				{Key: "port_count", Label: "LAN Ports", Group: "Ports", InputType: "select", Options: []string{"4", "5", "8", "16", "24", "48"}, Filterable: true, Comparable: true, SortOrder: 3},
				{Key: "poe_support", Label: "PoE Support", Group: "Power", InputType: "boolean", Filterable: true, Comparable: true, SortOrder: 4},
			},
		},
		{
			Key:         "cctv_security",
			Label:       "CCTV & Access Control",
			Description: "Camera type, resolution (MP), lens, night vision, and weatherproof filters.",
			Attributes: []AttributeDef{
				{Key: "camera_type", Label: "Camera Type", Group: "General", InputType: "select", Options: []string{"Dome", "Bullet", "PTZ", "Turret", "WiFi Indoor", "Solar 4G"}, Filterable: true, Comparable: true, SortOrder: 1},
				{Key: "resolution_mp", Label: "Resolution", Group: "Imaging", InputType: "select", Unit: "MP", Options: []string{"2MP", "4MP", "5MP", "6MP", "8MP (4K)"}, Filterable: true, Comparable: true, SortOrder: 2},
				{Key: "night_vision", Label: "Night Vision", Group: "Imaging", InputType: "select", Options: []string{"IR 20m", "IR 30m", "ColorVu / Full Color", "Dual Light"}, Filterable: true, Comparable: true, SortOrder: 3},
				{Key: "weather_rating", Label: "Weather Rating", Group: "Build", InputType: "select", Options: []string{"Indoor Only", "IP65", "IP66", "IP67", "IK10 Vandal"}, Filterable: true, Comparable: true, SortOrder: 4},
				{Key: "audio_support", Label: "Built-in Audio", Group: "Features", InputType: "boolean", Filterable: true, Comparable: true, SortOrder: 5},
			},
		},
		{
			Key:         "printer_office",
			Label:       "Printer & Office Automation",
			Description: "Print tech, color/mono, duplex, PPM speed, and connectivity filters.",
			Attributes: []AttributeDef{
				{Key: "print_tech", Label: "Technology", Group: "General", InputType: "select", Options: []string{"Laser", "Ink Tank", "Inkjet", "Thermal POS", "Dot Matrix"}, Filterable: true, Comparable: true, SortOrder: 1},
				{Key: "color_output", Label: "Output", Group: "General", InputType: "select", Options: []string{"Mono (B&W)", "Color"}, Filterable: true, Comparable: true, SortOrder: 2},
				{Key: "duplex", Label: "Auto Duplex", Group: "Features", InputType: "boolean", Filterable: true, Comparable: true, SortOrder: 3},
				{Key: "connectivity", Label: "Connectivity", Group: "Ports", InputType: "multi_select", Options: []string{"USB", "LAN", "WiFi", "Bluetooth", "NFC"}, Filterable: true, Comparable: true, SortOrder: 4},
				{Key: "print_speed", Label: "Print Speed", Group: "Performance", InputType: "number", Unit: "ppm", Comparable: true, SortOrder: 5},
			},
		},
		{
			Key:         "service_solution",
			Label:       "IT Services & Solutions",
			Description: "SLA response time, support mode, delivery window, and billing model.",
			Attributes: []AttributeDef{
				{Key: "support_mode", Label: "Support Mode", Group: "Delivery", InputType: "select", Options: []string{"On-Site", "Remote", "Hybrid"}, Filterable: true, Comparable: true, SortOrder: 1},
				{Key: "sla_response", Label: "SLA Response", Group: "SLA", InputType: "select", Options: []string{"4 Hours", "8 Hours", "24 Hours", "Next Business Day"}, Filterable: true, Comparable: true, SortOrder: 2},
				{Key: "included_visits", Label: "Included Visits", Group: "SLA", InputType: "number", Comparable: true, SortOrder: 3},
				{Key: "delivery_window", Label: "Delivery Timeline", Group: "Delivery", InputType: "text", Comparable: true, SortOrder: 4},
			},
		},
	}
}

// ComputeSpecFacets builds Ryans.com-style filter facets with exact product counts
// for every filterable attribute in the schema.
func ComputeSpecFacets(productSpecs []map[string]interface{}, schema []AttributeDef) []AttributeFacet {
	facets := make([]AttributeFacet, 0)
	sorted := make([]AttributeDef, len(schema))
	copy(sorted, schema)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].SortOrder < sorted[j].SortOrder
	})

	for _, def := range sorted {
		if !def.Filterable {
			continue
		}
		counts := make(map[string]int)
		for _, spec := range productSpecs {
			raw, ok := spec[def.Key]
			if !ok || raw == nil {
				continue
			}
			switch val := raw.(type) {
			case []interface{}:
				for _, item := range val {
					s := strings.TrimSpace(fmt.Sprint(item))
					if s != "" {
						counts[s]++
					}
				}
			case []string:
				for _, s := range val {
					s = strings.TrimSpace(s)
					if s != "" {
						counts[s]++
					}
				}
			case bool:
				if val {
					counts["Yes"]++
				} else {
					counts["No"]++
				}
			default:
				s := strings.TrimSpace(fmt.Sprint(val))
				if s != "" {
					counts[s]++
				}
			}
		}
		if len(counts) == 0 {
			continue
		}
		vals := make([]FacetValueCount, 0, len(counts))
		for v, c := range counts {
			vals = append(vals, FacetValueCount{Value: v, Count: c})
		}
		sort.Slice(vals, func(i, j int) bool {
			if vals[i].Count != vals[j].Count {
				return vals[i].Count > vals[j].Count
			}
			return vals[i].Value < vals[j].Value
		})
		facets = append(facets, AttributeFacet{
			Key:    def.Key,
			Label:  def.Label,
			Group:  def.Group,
			Unit:   def.Unit,
			Values: vals,
		})
	}
	return facets
}

// ValidateProductSpecs returns missing required attribute labels (empty slice = valid).
func ValidateProductSpecs(specs map[string]interface{}, schema []AttributeDef) []string {
	missing := make([]string, 0)
	for _, def := range schema {
		if !def.Required {
			continue
		}
		raw, ok := specs[def.Key]
		if !ok || raw == nil || strings.TrimSpace(fmt.Sprint(raw)) == "" {
			missing = append(missing, def.Label)
		}
	}
	return missing
}

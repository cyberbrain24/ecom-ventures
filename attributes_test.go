package catalog

import "testing"

func TestPresetsCoverFashionAndITHardware(t *testing.T) {
	presets := DefaultAttributePresets()
	if len(presets) < 8 {
		t.Fatalf("expected at least 8 attribute presets, got %d", len(presets))
	}
	keys := make(map[string]bool)
	for _, p := range presets {
		keys[p.Key] = true
	}
	for _, needed := range []string{"fashion", "laptop", "desktop_component", "monitor", "networking", "cctv_security", "printer_office", "service_solution"} {
		if !keys[needed] {
			t.Fatalf("missing preset %s", needed)
		}
	}
}

func TestComputeSpecFacetsAndRequiredValidation(t *testing.T) {
	schema := []AttributeDef{
		{Key: "processor_brand", Label: "Processor", Group: "Performance", Filterable: true, Required: true, SortOrder: 1},
		{Key: "ram", Label: "RAM", Group: "Memory", Filterable: true, SortOrder: 2},
		{Key: "ports", Label: "Ports", Group: "IO", Filterable: true, SortOrder: 3},
	}
	products := []map[string]interface{}{
		{"processor_brand": "Intel", "ram": "16GB", "ports": []string{"USB-C", "HDMI"}},
		{"processor_brand": "Intel", "ram": "8GB", "ports": []string{"HDMI"}},
		{"processor_brand": "AMD", "ram": "16GB"},
	}
	facets := ComputeSpecFacets(products, schema)
	if len(facets) != 3 {
		t.Fatalf("expected 3 facets, got %d", len(facets))
	}
	if facets[0].Values[0].Value != "Intel" || facets[0].Values[0].Count != 2 {
		t.Fatalf("expected Intel=2 first, got %+v", facets[0].Values[0])
	}
	if missing := ValidateProductSpecs(map[string]interface{}{"ram": "16GB"}, schema); len(missing) != 1 || missing[0] != "Processor" {
		t.Fatalf("expected missing [Processor], got %+v", missing)
	}
}

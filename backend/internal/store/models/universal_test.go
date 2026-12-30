package models

import "testing"

func TestNormalizeProductCapabilities(t *testing.T) {
	// Default (empty) -> PHYSICAL / TRACK_QTY / shipping true
	pt, im, ship, err := NormalizeProductCapabilities("", "", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pt != ProductTypePhysical || im != InventoryModeTrackQty || !ship {
		t.Fatalf("unexpected defaults: %s / %s / %v", pt, im, ship)
	}

	// SERVICE defaults to UNLIMITED inventory and no shipping
	pt, im, ship, err = NormalizeProductCapabilities("service", "", nil)
	if err != nil {
		t.Fatalf("unexpected error for service: %v", err)
	}
	if pt != ProductTypeService || im != InventoryModeUnlimited || ship {
		t.Fatalf("unexpected service normalization: %s / %s / %v", pt, im, ship)
	}

	// DIGITAL defaults to UNLIMITED inventory and no shipping
	pt, im, ship, err = NormalizeProductCapabilities("DIGITAL", "", nil)
	if err != nil {
		t.Fatalf("unexpected error for digital: %v", err)
	}
	if pt != ProductTypeDigital || im != InventoryModeUnlimited || ship {
		t.Fatalf("unexpected digital normalization: %s / %s / %v", pt, im, ship)
	}

	// ELECTRONICS / IT hardware using SERIAL_TRACKED
	reqShip := true
	pt, im, ship, err = NormalizeProductCapabilities("PHYSICAL", "SERIAL_TRACKED", &reqShip)
	if err != nil {
		t.Fatalf("unexpected error for serial tracked: %v", err)
	}
	if pt != ProductTypePhysical || im != InventoryModeSerialTracked || !ship {
		t.Fatalf("unexpected serial tracked normalization: %s / %s / %v", pt, im, ship)
	}

	// Invalid values rejected
	if _, _, _, err := NormalizeProductCapabilities("UNKNOWN", "", nil); err == nil {
		t.Fatal("expected error for invalid product_type")
	}
	if _, _, _, err := NormalizeProductCapabilities("PHYSICAL", "INVALID_MODE", nil); err == nil {
		t.Fatal("expected error for invalid inventory_mode")
	}
}

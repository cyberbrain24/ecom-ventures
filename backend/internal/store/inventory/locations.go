package inventory

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"ecom-ventures/backend/internal/middleware"
	storeCtx "ecom-ventures/backend/internal/store/context"
	pkgAuth "ecom-ventures/backend/pkg/auth"
	"ecom-ventures/backend/pkg/response"
)

// InventoryLocation represents a warehouse, showroom, branch, site stock, vehicle, or RMA bin.
type InventoryLocation struct {
	ID           string    `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	LocationType string    `json:"location_type"`
	Address      string    `json:"address"`
	Phone        string    `json:"phone"`
	IsDefault    bool      `json:"is_default"`
	IsActive     bool      `json:"is_active"`
	SKUCount     int       `json:"sku_count"`
	TotalUnits   int       `json:"total_units"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// LocationStockItem holds one variant's stock balance at a specific inventory location.
type LocationStockItem struct {
	LocationID        string    `json:"location_id"`
	VariantID         string    `json:"variant_id"`
	SKU               string    `json:"sku"`
	ProductTitle      string    `json:"product_title"`
	VariantTitle      string    `json:"variant_title"`
	QuantityAvailable int       `json:"quantity_available"`
	QuantityReserved  int       `json:"quantity_reserved"`
	BinCode           string    `json:"bin_code"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// InventoryTransfer records an atomic stock move between two locations.
type InventoryTransfer struct {
	ID             string    `json:"id"`
	TransferNumber string    `json:"transfer_number"`
	FromLocationID string    `json:"from_location_id"`
	FromLocation   string    `json:"from_location_name"`
	ToLocationID   string    `json:"to_location_id"`
	ToLocation     string    `json:"to_location_name"`
	VariantID      string    `json:"variant_id"`
	SKU            string    `json:"sku"`
	ProductTitle   string    `json:"product_title"`
	Qty            int       `json:"qty"`
	Notes          string    `json:"notes"`
	PerformedBy    string    `json:"performed_by"`
	CreatedAt      time.Time `json:"created_at"`
}

// CreateLocationRequest defines payload for creating a new inventory location.
type CreateLocationRequest struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	LocationType string `json:"location_type"`
	Address      string `json:"address"`
	Phone        string `json:"phone"`
	IsDefault    bool   `json:"is_default"`
}

// UpdateLocationRequest defines payload for updating an inventory location.
type UpdateLocationRequest struct {
	Name         *string `json:"name,omitempty"`
	LocationType *string `json:"location_type,omitempty"`
	Address      *string `json:"address,omitempty"`
	Phone        *string `json:"phone,omitempty"`
	IsDefault    *bool   `json:"is_default,omitempty"`
	IsActive     *bool   `json:"is_active,omitempty"`
}

// LocationAdjustRequest adjusts stock at a specific location and syncs variant_inventory.
type LocationAdjustRequest struct {
	VariantID      string `json:"variant_id"`
	QuantityChange int    `json:"quantity_change"`
	BinCode        string `json:"bin_code"`
	Notes          string `json:"notes"`
}

// TransferStockRequest transfers stock atomically from one location to another.
type TransferStockRequest struct {
	FromLocationID string `json:"from_location_id"`
	ToLocationID   string `json:"to_location_id"`
	VariantID      string `json:"variant_id"`
	Qty            int    `json:"qty"`
	Notes          string `json:"notes"`
}

func generateTransferNumber() string {
	b := make([]byte, 2)
	_, _ = rand.Read(b)
	return fmt.Sprintf("TRF-%s-%s", time.Now().Format("0601"), strings.ToUpper(hex.EncodeToString(b)))
}

func actorEmail(r *http.Request) string {
	if claims, ok := r.Context().Value(middleware.AuthClaimsKey).(*pkgAuth.Claims); ok && claims != nil {
		return claims.Email
	}
	return ""
}

// syncVariantTotalTx updates variant_inventory.quantity_available to match the sum across all active locations.
func syncVariantTotalTx(ctx context.Context, tx *sql.Tx, variantID string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO variant_inventory (variant_id, quantity_available, quantity_reserved, low_stock_threshold, updated_at)
		VALUES (
			$1,
			COALESCE((
				SELECT SUM(vli.quantity_available)
				FROM variant_location_inventory vli
				JOIN inventory_locations l ON l.id = vli.location_id
				WHERE vli.variant_id = $1 AND l.is_active = TRUE
			), 0),
			0, 5, NOW()
		)
		ON CONFLICT (variant_id) DO UPDATE SET
			quantity_available = COALESCE((
				SELECT SUM(vli.quantity_available)
				FROM variant_location_inventory vli
				JOIN inventory_locations l ON l.id = vli.location_id
				WHERE vli.variant_id = $1 AND l.is_active = TRUE
			), 0),
			updated_at = NOW();`, variantID)
	return err
}

// ListLocations handles GET /api/v1/store/{store_slug}/inventory/locations.
func (h *Handler) ListLocations(w http.ResponseWriter, r *http.Request) {
	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	rows, err := sc.TenantDB.QueryContext(r.Context(), `
		SELECT l.id, l.code, l.name, l.location_type, l.address, l.phone, l.is_default, l.is_active,
		       COUNT(DISTINCT CASE WHEN vli.quantity_available > 0 THEN vli.variant_id END) AS sku_count,
		       COALESCE(SUM(vli.quantity_available), 0) AS total_units,
		       l.created_at, l.updated_at
		FROM inventory_locations l
		LEFT JOIN variant_location_inventory vli ON vli.location_id = l.id
		GROUP BY l.id
		ORDER BY l.is_default DESC, l.is_active DESC, l.name ASC;`)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to list locations: "+err.Error())
		return
	}
	defer rows.Close()

	out := make([]InventoryLocation, 0)
	for rows.Next() {
		var loc InventoryLocation
		if err := rows.Scan(
			&loc.ID, &loc.Code, &loc.Name, &loc.LocationType, &loc.Address, &loc.Phone,
			&loc.IsDefault, &loc.IsActive, &loc.SKUCount, &loc.TotalUnits,
			&loc.CreatedAt, &loc.UpdatedAt,
		); err != nil {
			response.WriteInternalError(w, r, "Failed to scan location: "+err.Error())
			return
		}
		out = append(out, loc)
	}
	response.WriteJSON(w, http.StatusOK, out)
}

// CreateLocation handles POST /api/v1/store/{store_slug}/inventory/locations.
func (h *Handler) CreateLocation(w http.ResponseWriter, r *http.Request) {
	var req CreateLocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteBadRequest(w, r, "Invalid request JSON")
		return
	}
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	name := strings.TrimSpace(req.Name)
	if code == "" || name == "" {
		response.WriteBadRequest(w, r, "Location code and name are required")
		return
	}
	locType := strings.ToUpper(strings.TrimSpace(req.LocationType))
	if locType == "" {
		locType = "WAREHOUSE"
	}

	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	tx, err := sc.TenantDB.BeginTx(r.Context(), nil)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to start transaction")
		return
	}
	defer tx.Rollback()

	if req.IsDefault {
		if _, err := tx.ExecContext(r.Context(), `UPDATE inventory_locations SET is_default = FALSE;`); err != nil {
			response.WriteInternalError(w, r, "Failed to reset default location")
			return
		}
	}

	var loc InventoryLocation
	if err := tx.QueryRowContext(r.Context(), `
		INSERT INTO inventory_locations (code, name, location_type, address, phone, is_default, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, TRUE, NOW(), NOW())
		RETURNING id, code, name, location_type, address, phone, is_default, is_active, created_at, updated_at;`,
		code, name, locType, strings.TrimSpace(req.Address), strings.TrimSpace(req.Phone), req.IsDefault,
	).Scan(
		&loc.ID, &loc.Code, &loc.Name, &loc.LocationType, &loc.Address, &loc.Phone,
		&loc.IsDefault, &loc.IsActive, &loc.CreatedAt, &loc.UpdatedAt,
	); err != nil {
		response.WriteBadRequest(w, r, "Could not create location: "+err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		response.WriteInternalError(w, r, "Failed to commit location")
		return
	}
	response.WriteJSON(w, http.StatusCreated, loc)
}

// UpdateLocation handles PATCH /api/v1/store/{store_slug}/inventory/locations/{locationId}.
func (h *Handler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
	locID := chi.URLParam(r, "locationId")
	var req UpdateLocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteBadRequest(w, r, "Invalid request JSON")
		return
	}
	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	tx, err := sc.TenantDB.BeginTx(r.Context(), nil)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to start transaction")
		return
	}
	defer tx.Rollback()

	if req.IsDefault != nil && *req.IsDefault {
		if _, err := tx.ExecContext(r.Context(), `UPDATE inventory_locations SET is_default = FALSE WHERE id <> $1;`, locID); err != nil {
			response.WriteInternalError(w, r, "Failed to reset default location")
			return
		}
	}

	var loc InventoryLocation
	err = tx.QueryRowContext(r.Context(), `
		UPDATE inventory_locations
		SET name = COALESCE($2, name),
		    location_type = COALESCE($3, location_type),
		    address = COALESCE($4, address),
		    phone = COALESCE($5, phone),
		    is_default = COALESCE($6, is_default),
		    is_active = COALESCE($7, is_active),
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id, code, name, location_type, address, phone, is_default, is_active, created_at, updated_at;`,
		locID, req.Name, req.LocationType, req.Address, req.Phone, req.IsDefault, req.IsActive,
	).Scan(
		&loc.ID, &loc.Code, &loc.Name, &loc.LocationType, &loc.Address, &loc.Phone,
		&loc.IsDefault, &loc.IsActive, &loc.CreatedAt, &loc.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		response.WriteNotFound(w, r, "Location not found")
		return
	}
	if err != nil {
		response.WriteBadRequest(w, r, "Failed to update location: "+err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		response.WriteInternalError(w, r, "Failed to commit location update")
		return
	}
	response.WriteJSON(w, http.StatusOK, loc)
}

// DeleteLocation handles DELETE /api/v1/store/{store_slug}/inventory/locations/{locationId}.
func (h *Handler) DeleteLocation(w http.ResponseWriter, r *http.Request) {
	locID := chi.URLParam(r, "locationId")
	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	var isDefault bool
	var totalUnits int
	if err := sc.TenantDB.QueryRowContext(r.Context(), `
		SELECT l.is_default, COALESCE(SUM(vli.quantity_available), 0)
		FROM inventory_locations l
		LEFT JOIN variant_location_inventory vli ON vli.location_id = l.id
		WHERE l.id = $1
		GROUP BY l.is_default;`, locID).Scan(&isDefault, &totalUnits); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.WriteNotFound(w, r, "Location not found")
			return
		}
		response.WriteInternalError(w, r, "Failed to check location")
		return
	}
	if isDefault {
		response.WriteBadRequest(w, r, "Cannot delete the default warehouse location")
		return
	}
	if totalUnits > 0 {
		response.WriteBadRequest(w, r, "Cannot delete a location that still holds stock; transfer units out first")
		return
	}
	if _, err := sc.TenantDB.ExecContext(r.Context(), `DELETE FROM inventory_locations WHERE id = $1;`, locID); err != nil {
		response.WriteInternalError(w, r, "Failed to delete location: "+err.Error())
		return
	}
	response.WriteJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

// ListLocationStock handles GET /api/v1/store/{store_slug}/inventory/locations/{locationId}/stock.
func (h *Handler) ListLocationStock(w http.ResponseWriter, r *http.Request) {
	locID := chi.URLParam(r, "locationId")
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	rows, err := sc.TenantDB.QueryContext(r.Context(), `
		SELECT vli.location_id, vli.variant_id, COALESCE(pv.sku, ''), p.title, COALESCE(pv.title, 'Default'),
		       vli.quantity_available, vli.quantity_reserved, vli.bin_code, vli.updated_at
		FROM variant_location_inventory vli
		JOIN product_variants pv ON pv.id = vli.variant_id
		JOIN products p ON p.id = pv.product_id
		WHERE vli.location_id = $1
		  AND ($2 = '' OR p.title ILIKE '%' || $2 || '%' OR pv.sku ILIKE '%' || $2 || '%')
		ORDER BY p.title ASC, pv.sku ASC;`, locID, search)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to fetch location stock: "+err.Error())
		return
	}
	defer rows.Close()

	out := make([]LocationStockItem, 0)
	for rows.Next() {
		var it LocationStockItem
		if err := rows.Scan(
			&it.LocationID, &it.VariantID, &it.SKU, &it.ProductTitle, &it.VariantTitle,
			&it.QuantityAvailable, &it.QuantityReserved, &it.BinCode, &it.UpdatedAt,
		); err != nil {
			response.WriteInternalError(w, r, "Failed to scan stock item: "+err.Error())
			return
		}
		out = append(out, it)
	}
	response.WriteJSON(w, http.StatusOK, out)
}

// AdjustLocationStock handles POST /api/v1/store/{store_slug}/inventory/locations/{locationId}/adjust.
func (h *Handler) AdjustLocationStock(w http.ResponseWriter, r *http.Request) {
	locID := chi.URLParam(r, "locationId")
	var req LocationAdjustRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteBadRequest(w, r, "Invalid request JSON")
		return
	}
	if req.VariantID == "" {
		response.WriteBadRequest(w, r, "variant_id is required")
		return
	}
	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	tx, err := sc.TenantDB.BeginTx(r.Context(), nil)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to start transaction")
		return
	}
	defer tx.Rollback()

	var currentQty int
	err = tx.QueryRowContext(r.Context(), `
		SELECT quantity_available FROM variant_location_inventory
		WHERE location_id = $1 AND variant_id = $2 FOR UPDATE;`, locID, req.VariantID).Scan(&currentQty)
	if errors.Is(err, sql.ErrNoRows) {
		currentQty = 0
	} else if err != nil {
		response.WriteInternalError(w, r, "Failed to read location balance")
		return
	}

	nextQty := currentQty + req.QuantityChange
	if nextQty < 0 {
		response.WriteBadRequest(w, r, fmt.Sprintf("Insufficient stock at location: have %d, change %d", currentQty, req.QuantityChange))
		return
	}

	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO variant_location_inventory (location_id, variant_id, quantity_available, quantity_reserved, bin_code, updated_at)
		VALUES ($1, $2, $3, 0, $4, NOW())
		ON CONFLICT (location_id, variant_id) DO UPDATE SET
			quantity_available = EXCLUDED.quantity_available,
			bin_code = CASE WHEN EXCLUDED.bin_code <> '' THEN EXCLUDED.bin_code ELSE variant_location_inventory.bin_code END,
			updated_at = NOW();`, locID, req.VariantID, nextQty, strings.TrimSpace(req.BinCode)); err != nil {
		response.WriteBadRequest(w, r, "Failed to update location stock: "+err.Error())
		return
	}

	if err := syncVariantTotalTx(r.Context(), tx, req.VariantID); err != nil {
		response.WriteInternalError(w, r, "Failed to sync total stock: "+err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		response.WriteInternalError(w, r, "Failed to commit stock adjustment")
		return
	}
	response.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"location_id":        locID,
		"variant_id":         req.VariantID,
		"quantity_available": nextQty,
	})
}

// ListTransfers handles GET /api/v1/store/{store_slug}/inventory/transfers.
func (h *Handler) ListTransfers(w http.ResponseWriter, r *http.Request) {
	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	rows, err := sc.TenantDB.QueryContext(r.Context(), `
		SELECT t.id, t.transfer_number, t.from_location_id, fl.name, t.to_location_id, tl.name,
		       t.variant_id, COALESCE(pv.sku, ''), p.title, t.qty, t.notes, t.performed_by, t.created_at
		FROM inventory_transfers t
		JOIN inventory_locations fl ON fl.id = t.from_location_id
		JOIN inventory_locations tl ON tl.id = t.to_location_id
		JOIN product_variants pv ON pv.id = t.variant_id
		JOIN products p ON p.id = pv.product_id
		ORDER BY t.created_at DESC
		LIMIT 100;`)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to list transfers: "+err.Error())
		return
	}
	defer rows.Close()

	out := make([]InventoryTransfer, 0)
	for rows.Next() {
		var tr InventoryTransfer
		if err := rows.Scan(
			&tr.ID, &tr.TransferNumber, &tr.FromLocationID, &tr.FromLocation, &tr.ToLocationID, &tr.ToLocation,
			&tr.VariantID, &tr.SKU, &tr.ProductTitle, &tr.Qty, &tr.Notes, &tr.PerformedBy, &tr.CreatedAt,
		); err != nil {
			response.WriteInternalError(w, r, "Failed to scan transfer: "+err.Error())
			return
		}
		out = append(out, tr)
	}
	response.WriteJSON(w, http.StatusOK, out)
}

// TransferStock handles POST /api/v1/store/{store_slug}/inventory/transfers.
func (h *Handler) TransferStock(w http.ResponseWriter, r *http.Request) {
	var req TransferStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteBadRequest(w, r, "Invalid request JSON")
		return
	}
	if req.FromLocationID == "" || req.ToLocationID == "" || req.VariantID == "" || req.Qty <= 0 {
		response.WriteBadRequest(w, r, "from_location_id, to_location_id, variant_id, and positive qty are required")
		return
	}
	if req.FromLocationID == req.ToLocationID {
		response.WriteBadRequest(w, r, "Source and destination locations must differ")
		return
	}

	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	tx, err := sc.TenantDB.BeginTx(r.Context(), nil)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to start transaction")
		return
	}
	defer tx.Rollback()

	var fromQty int
	err = tx.QueryRowContext(r.Context(), `
		SELECT quantity_available FROM variant_location_inventory
		WHERE location_id = $1 AND variant_id = $2 FOR UPDATE;`, req.FromLocationID, req.VariantID).Scan(&fromQty)
	if errors.Is(err, sql.ErrNoRows) || fromQty < req.Qty {
		response.WriteBadRequest(w, r, fmt.Sprintf("Insufficient stock at source location: have %d, requested %d", fromQty, req.Qty))
		return
	}
	if err != nil {
		response.WriteInternalError(w, r, "Failed to lock source balance")
		return
	}

	if _, err := tx.ExecContext(r.Context(), `
		UPDATE variant_location_inventory
		SET quantity_available = quantity_available - $1, updated_at = NOW()
		WHERE location_id = $2 AND variant_id = $3;`, req.Qty, req.FromLocationID, req.VariantID); err != nil {
		response.WriteInternalError(w, r, "Failed to decrement source location")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO variant_location_inventory (location_id, variant_id, quantity_available, quantity_reserved, updated_at)
		VALUES ($1, $2, $3, 0, NOW())
		ON CONFLICT (location_id, variant_id) DO UPDATE SET
			quantity_available = variant_location_inventory.quantity_available + EXCLUDED.quantity_available,
			updated_at = NOW();`, req.ToLocationID, req.VariantID, req.Qty); err != nil {
		response.WriteInternalError(w, r, "Failed to increment destination location")
		return
	}

	trNum := generateTransferNumber()
	actor := actorEmail(r)
	var trID string
	var createdAt time.Time
	if err := tx.QueryRowContext(r.Context(), `
		INSERT INTO inventory_transfers (transfer_number, from_location_id, to_location_id, variant_id, qty, notes, performed_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		RETURNING id, created_at;`,
		trNum, req.FromLocationID, req.ToLocationID, req.VariantID, req.Qty, strings.TrimSpace(req.Notes), actor,
	).Scan(&trID, &createdAt); err != nil {
		response.WriteInternalError(w, r, "Failed to record transfer")
		return
	}

	if err := syncVariantTotalTx(r.Context(), tx, req.VariantID); err != nil {
		response.WriteInternalError(w, r, "Failed to sync total stock")
		return
	}
	if err := tx.Commit(); err != nil {
		response.WriteInternalError(w, r, "Failed to commit transfer")
		return
	}

	response.WriteJSON(w, http.StatusCreated, map[string]interface{}{
		"id":              trID,
		"transfer_number": trNum,
		"qty":             req.Qty,
		"created_at":      createdAt,
	})
}

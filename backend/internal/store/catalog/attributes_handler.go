package catalog

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	storeCtx "ecom-ventures/backend/internal/store/context"
	"ecom-ventures/backend/pkg/response"
)

// ListAttributePresets handles GET /api/v1/store/{store_slug}/catalog/attribute-presets.
func (h *Handler) ListAttributePresets(w http.ResponseWriter, r *http.Request) {
	response.WriteJSON(w, http.StatusOK, DefaultAttributePresets())
}

// GetCategorySpecSchema handles GET /api/v1/store/{store_slug}/catalog/categories/{id}/spec-schema.
func (h *Handler) GetCategorySpecSchema(w http.ResponseWriter, r *http.Request) {
	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	var raw []byte
	if err := sc.TenantDB.QueryRowContext(r.Context(),
		`SELECT COALESCE(spec_schema, '[]'::jsonb) FROM categories WHERE id = $1;`,
		chi.URLParam(r, "id"),
	).Scan(&raw); err != nil {
		response.WriteNotFound(w, r, "Category not found")
		return
	}
	var schema []AttributeDef
	_ = json.Unmarshal(raw, &schema)
	if schema == nil {
		schema = []AttributeDef{}
	}
	response.WriteJSON(w, http.StatusOK, schema)
}

// UpdateCategorySpecSchema handles PUT /api/v1/store/{store_slug}/catalog/categories/{id}/spec-schema.
func (h *Handler) UpdateCategorySpecSchema(w http.ResponseWriter, r *http.Request) {
	var schema []AttributeDef
	if err := json.NewDecoder(r.Body).Decode(&schema); err != nil {
		response.WriteBadRequest(w, r, "Invalid spec schema JSON: "+err.Error())
		return
	}
	b, err := json.Marshal(schema)
	if err != nil {
		response.WriteBadRequest(w, r, "Failed to serialize spec schema")
		return
	}
	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}
	res, err := sc.TenantDB.ExecContext(r.Context(),
		`UPDATE categories SET spec_schema = $1::jsonb, updated_at = NOW() WHERE id = $2;`,
		string(b), chi.URLParam(r, "id"),
	)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to update spec schema: "+err.Error())
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		response.WriteNotFound(w, r, "Category not found")
		return
	}
	response.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"updated":    true,
		"attributes": len(schema),
	})
}

package orders

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	storeCtx "ecom-ventures/backend/internal/store/context"
	"ecom-ventures/backend/pkg/response"
)

// UpdateAbandonedDetailsRequest updates missing customer/shipping fields on an abandoned checkout.
type UpdateAbandonedDetailsRequest struct {
	CustomerName  string `json:"customer_name"`
	Phone         string `json:"phone"`
	CustomerEmail string `json:"customer_email"`
	District      string `json:"district"`
	Thana         string `json:"thana"`
	Address       string `json:"address"`
}

func normalizeBDPhone(raw string) string {
	var b strings.Builder
	for _, ch := range raw {
		if ch >= '0' && ch <= '9' {
			b.WriteRune(ch)
		}
	}
	digits := b.String()
	switch {
	case len(digits) == 15 && strings.HasPrefix(digits, "008801"):
		digits = digits[4:]
	case len(digits) == 13 && strings.HasPrefix(digits, "8801"):
		digits = digits[2:]
	case len(digits) == 10 && strings.HasPrefix(digits, "1"):
		digits = "0" + digits
	}
	if len(digits) != 11 || !strings.HasPrefix(digits, "01") {
		return ""
	}
	return digits
}

// UpdateAbandonedDetails handles PATCH /api/v1/store/{store_slug}/orders/abandoned/{id}/details.
func (h *Handler) UpdateAbandonedDetails(w http.ResponseWriter, r *http.Request) {
	dropID := chi.URLParam(r, "id")
	var req UpdateAbandonedDetailsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteBadRequest(w, r, "Invalid request payload: "+err.Error())
		return
	}

	phone := normalizeBDPhone(req.Phone)
	if phone == "" {
		response.WriteBadRequest(w, r, "A valid 11-digit Bangladeshi mobile number (01XXXXXXXXX) is required.")
		return
	}

	sc, err := storeCtx.FromContext(r.Context())
	if err != nil {
		response.WriteInternalError(w, r, "Missing store context")
		return
	}

	res, err := sc.TenantDB.ExecContext(r.Context(), `
		UPDATE abandoned_checkouts
		SET customer_name = $1,
		    phone = $2,
		    customer_email = $3,
		    district = $4,
		    thana = $5,
		    address = $6,
		    updated_at = NOW()
		WHERE id = $7 AND status <> 'converted';`,
		strings.TrimSpace(req.CustomerName),
		phone,
		strings.TrimSpace(req.CustomerEmail),
		strings.TrimSpace(req.District),
		strings.TrimSpace(req.Thana),
		strings.TrimSpace(req.Address),
		dropID,
	)
	if err != nil {
		response.WriteInternalError(w, r, "Failed to update customer details: "+err.Error())
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		response.WriteNotFound(w, r, "Abandoned checkout not found or already converted.")
		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]string{
		"status":  "updated",
		"message": "Customer details updated successfully",
		"phone":   phone,
	})
}

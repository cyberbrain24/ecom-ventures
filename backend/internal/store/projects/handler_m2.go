package projects

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"ecom-ventures/backend/pkg/response"
)

// CreatePurchaseOrder handles POST /api/v1/store/{store_slug}/projects/{id}/purchase-orders.
func (h *Handler) CreatePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	var req CreatePORequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, role := actorFromReq(r)
	po, err := h.service.CreatePurchaseOrder(r.Context(), chi.URLParam(r, "id"), userID, email, role, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, po)
}

// CreateChallan handles POST /api/v1/store/{store_slug}/projects/{id}/challans.
func (h *Handler) CreateChallan(w http.ResponseWriter, r *http.Request) {
	var req CreateChallanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, role := actorFromReq(r)
	c, err := h.service.CreateChallan(r.Context(), chi.URLParam(r, "id"), userID, email, role, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, c)
}

// CreateMilestone handles POST /api/v1/store/{store_slug}/projects/{id}/milestones.
func (h *Handler) CreateMilestone(w http.ResponseWriter, r *http.Request) {
	var req CreateMilestoneRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, role := actorFromReq(r)
	m, err := h.service.CreateMilestone(r.Context(), chi.URLParam(r, "id"), userID, email, role, req)
	if err != nil {
		if errors.Is(err, ErrProjectForbidden) {
			response.Problem(w, r, http.StatusForbidden, "PROJECT_FORBIDDEN", "Forbidden", "Only the project manager or an admin can edit milestones.")
			return
		}
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, m)
}

// RecordMilestonePayment handles POST /api/v1/store/{store_slug}/projects/{id}/milestones/{milestoneId}/payments.
func (h *Handler) RecordMilestonePayment(w http.ResponseWriter, r *http.Request) {
	var req RecordMilestonePaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, role := actorFromReq(r)
	m, err := h.service.RecordMilestonePayment(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "milestoneId"), userID, email, role, req)
	if err != nil {
		if errors.Is(err, ErrProjectForbidden) {
			response.Problem(w, r, http.StatusForbidden, "PROJECT_FORBIDDEN", "Forbidden", "Only the project manager or an admin can record payments.")
			return
		}
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, m)
}

// UpsertInstallLog handles PUT /api/v1/store/{store_slug}/projects/{id}/install-logs.
func (h *Handler) UpsertInstallLog(w http.ResponseWriter, r *http.Request) {
	var req UpsertInstallLogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, role := actorFromReq(r)
	l, err := h.service.UpsertInstallLog(r.Context(), chi.URLParam(r, "id"), userID, email, role, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, l)
}

// CreateExpense handles POST /api/v1/store/{store_slug}/projects/{id}/expenses.
func (h *Handler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	var req CreateExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, _ := actorFromReq(r)
	e, err := h.service.CreateExpense(r.Context(), chi.URLParam(r, "id"), userID, email, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, e)
}

// ApproveExpense handles POST /api/v1/store/{store_slug}/projects/{id}/expenses/{expenseId}/approve.
func (h *Handler) ApproveExpense(w http.ResponseWriter, r *http.Request) {
	userID, email, role := actorFromReq(r)
	e, err := h.service.ApproveExpense(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "expenseId"), userID, email, role)
	if err != nil {
		if errors.Is(err, ErrProjectForbidden) {
			response.Problem(w, r, http.StatusForbidden, "PROJECT_FORBIDDEN", "Forbidden", "Only admins or owners can approve expenses.")
			return
		}
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, e)
}

// ReverseExpense handles POST /api/v1/store/{store_slug}/projects/{id}/expenses/{expenseId}/reverse.
func (h *Handler) ReverseExpense(w http.ResponseWriter, r *http.Request) {
	var req ReverseExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, role := actorFromReq(r)
	e, err := h.service.ReverseExpense(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "expenseId"), userID, email, role, req.Reason)
	if err != nil {
		if errors.Is(err, ErrProjectForbidden) {
			response.Problem(w, r, http.StatusForbidden, "PROJECT_FORBIDDEN", "Forbidden", "Only admins or owners can reverse expenses.")
			return
		}
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, e)
}

// AddFile handles POST /api/v1/store/{store_slug}/projects/{id}/files.
func (h *Handler) AddFile(w http.ResponseWriter, r *http.Request) {
	var req AddProjectFileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, _ := actorFromReq(r)
	f, err := h.service.AddFile(r.Context(), chi.URLParam(r, "id"), userID, email, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, f)
}

// DeleteFile handles DELETE /api/v1/store/{store_slug}/projects/{id}/files/{fileId}.
func (h *Handler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	userID, email, _ := actorFromReq(r)
	if err := h.service.DeleteFile(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "fileId"), userID, email); err != nil {
		response.InternalServerError(w, r)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

// ConfigurePortal handles PUT /api/v1/store/{store_slug}/projects/{id}/portal.
func (h *Handler) ConfigurePortal(w http.ResponseWriter, r *http.Request) {
	var req ConfigurePortalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, role := actorFromReq(r)
	if err := h.service.ConfigurePortal(r.Context(), chi.URLParam(r, "id"), userID, email, role, req); err != nil {
		if errors.Is(err, ErrProjectForbidden) {
			response.Problem(w, r, http.StatusForbidden, "PROJECT_FORBIDDEN", "Forbidden", "Only the project manager or an admin can configure the client portal.")
			return
		}
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"updated": true})
}

// PostStaffPortalMessage handles POST /api/v1/store/{store_slug}/projects/{id}/portal/messages.
func (h *Handler) PostStaffPortalMessage(w http.ResponseWriter, r *http.Request) {
	var req PostPortalMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, _ := actorFromReq(r)
	m, err := h.service.PostStaffPortalMessage(r.Context(), chi.URLParam(r, "id"), userID, email, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, m)
}

// AccessPublicPortal handles POST /api/v1/storefront/projects/{project_number}/portal.
func (h *Handler) AccessPublicPortal(w http.ResponseWriter, r *http.Request) {
	var req PortalAccessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	view, err := h.service.GetPortalView(r.Context(), chi.URLParam(r, "project_number"), req.PIN)
	if err != nil {
		switch {
		case errors.Is(err, ErrProjectNotFound), errors.Is(err, ErrPortalDisabled):
			response.NotFound(w, r, "Project portal not found.")
		case errors.Is(err, ErrPortalLocked):
			response.Problem(w, r, http.StatusLocked, "PORTAL_LOCKED", "Locked", err.Error())
		case errors.Is(err, ErrInvalidPIN):
			response.Problem(w, r, http.StatusUnauthorized, "INVALID_PIN", "Unauthorized", err.Error())
		default:
			response.InternalServerError(w, r)
		}
		return
	}
	response.JSON(w, http.StatusOK, view)
}

// PostPublicPortalMessage handles POST /api/v1/storefront/projects/{project_number}/portal/messages.
func (h *Handler) PostPublicPortalMessage(w http.ResponseWriter, r *http.Request) {
	var req PostPortalMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	m, err := h.service.PostClientPortalMessage(r.Context(), chi.URLParam(r, "project_number"), req)
	if err != nil {
		switch {
		case errors.Is(err, ErrProjectNotFound), errors.Is(err, ErrPortalDisabled):
			response.NotFound(w, r, "Project portal not found.")
		case errors.Is(err, ErrPortalLocked):
			response.Problem(w, r, http.StatusLocked, "PORTAL_LOCKED", "Locked", err.Error())
		case errors.Is(err, ErrInvalidPIN):
			response.Problem(w, r, http.StatusUnauthorized, "INVALID_PIN", "Unauthorized", err.Error())
		default:
			response.BadRequest(w, r, err.Error())
		}
		return
	}
	response.JSON(w, http.StatusCreated, m)
}

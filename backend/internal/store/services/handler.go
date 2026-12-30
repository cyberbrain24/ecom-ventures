package services

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"ecom-ventures/backend/internal/middleware"
	pkgAuth "ecom-ventures/backend/pkg/auth"
	"ecom-ventures/backend/pkg/response"
)

// Handler exposes HTTP endpoints for the Services, AMC/SLA, Site Visits, and Tickets module.
type Handler struct {
	service *Service
}

// NewHandler constructs a services HTTP handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func actorFromReq(r *http.Request) (string, string, string) {
	if claims, ok := r.Context().Value(middleware.AuthClaimsKey).(*pkgAuth.Claims); ok && claims != nil {
		return claims.UserID, claims.Email, claims.Role
	}
	return "", "", ""
}

// ListContracts handles GET /api/v1/store/{store_slug}/services/contracts.
func (h *Handler) ListContracts(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListContracts(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		response.InternalServerError(w, r)
		return
	}
	response.JSON(w, http.StatusOK, list)
}

// CreateContract handles POST /api/v1/store/{store_slug}/services/contracts.
func (h *Handler) CreateContract(w http.ResponseWriter, r *http.Request) {
	var req CreateAMCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	_, email, _ := actorFromReq(r)
	detail, err := h.service.CreateContract(r.Context(), email, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, detail)
}

// GetContract handles GET /api/v1/store/{store_slug}/services/contracts/{id}.
func (h *Handler) GetContract(w http.ResponseWriter, r *http.Request) {
	detail, err := h.service.GetContractDetail(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.NotFound(w, r, "Contract not found.")
			return
		}
		response.InternalServerError(w, r)
		return
	}
	response.JSON(w, http.StatusOK, detail)
}

// CreateHandoverSLA handles POST /api/v1/store/{store_slug}/services/projects/{projectId}/handover-sla.
func (h *Handler) CreateHandoverSLA(w http.ResponseWriter, r *http.Request) {
	var req HandoverSLARequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err.Error() != "EOF" {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	_, email, _ := actorFromReq(r)
	detail, err := h.service.CreateHandoverSLA(r.Context(), chi.URLParam(r, "projectId"), email, req)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.NotFound(w, r, "Project not found.")
			return
		}
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, detail)
}

// ListVisits handles GET /api/v1/store/{store_slug}/services/visits.
func (h *Handler) ListVisits(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := h.service.ListVisits(r.Context(), q.Get("amc_id"), q.Get("project_id"), q.Get("status"))
	if err != nil {
		response.InternalServerError(w, r)
		return
	}
	response.JSON(w, http.StatusOK, list)
}

// CreateVisit handles POST /api/v1/store/{store_slug}/services/visits.
func (h *Handler) CreateVisit(w http.ResponseWriter, r *http.Request) {
	var req CreateVisitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	_, email, _ := actorFromReq(r)
	v, err := h.service.CreateVisit(r.Context(), email, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, v)
}

// GetVisit handles GET /api/v1/store/{store_slug}/services/visits/{id}.
func (h *Handler) GetVisit(w http.ResponseWriter, r *http.Request) {
	detail, err := h.service.GetVisitDetail(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.NotFound(w, r, "Site visit not found.")
			return
		}
		response.InternalServerError(w, r)
		return
	}
	response.JSON(w, http.StatusOK, detail)
}

// CompleteVisit handles POST /api/v1/store/{store_slug}/services/visits/{id}/complete.
func (h *Handler) CompleteVisit(w http.ResponseWriter, r *http.Request) {
	var req CompleteVisitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	v, err := h.service.CompleteVisit(r.Context(), chi.URLParam(r, "id"), req)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.NotFound(w, r, "Site visit not found.")
			return
		}
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, v)
}

// AddVisitPart handles POST /api/v1/store/{store_slug}/services/visits/{id}/parts.
func (h *Handler) AddVisitPart(w http.ResponseWriter, r *http.Request) {
	var req AddVisitPartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	p, err := h.service.AddVisitPart(r.Context(), chi.URLParam(r, "id"), req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, p)
}

// AddVisitExpense handles POST /api/v1/store/{store_slug}/services/visits/{id}/expenses.
func (h *Handler) AddVisitExpense(w http.ResponseWriter, r *http.Request) {
	var req AddVisitExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	_, email, _ := actorFromReq(r)
	e, err := h.service.AddVisitExpense(r.Context(), chi.URLParam(r, "id"), email, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, e)
}

// ReverseVisitExpense handles POST /api/v1/store/{store_slug}/services/visits/{id}/expenses/{expenseId}/reverse.
func (h *Handler) ReverseVisitExpense(w http.ResponseWriter, r *http.Request) {
	var req ReverseVisitExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, _, role := actorFromReq(r)
	e, err := h.service.ReverseVisitExpense(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "expenseId"), userID, role, req.Reason)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			response.Problem(w, r, http.StatusForbidden, "SERVICES_FORBIDDEN", "Forbidden", "Only admins or owners can reverse expenses.")
			return
		}
		if errors.Is(err, ErrNotFound) {
			response.NotFound(w, r, "Expense not found.")
			return
		}
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, e)
}

// ListTickets handles GET /api/v1/store/{store_slug}/services/tickets.
func (h *Handler) ListTickets(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := h.service.ListTickets(r.Context(), q.Get("amc_id"), q.Get("status"))
	if err != nil {
		response.InternalServerError(w, r)
		return
	}
	response.JSON(w, http.StatusOK, list)
}

// CreateTicket handles POST /api/v1/store/{store_slug}/services/tickets.
func (h *Handler) CreateTicket(w http.ResponseWriter, r *http.Request) {
	var req CreateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	t, err := h.service.CreateTicket(r.Context(), req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, t)
}

// UpdateTicket handles PATCH /api/v1/store/{store_slug}/services/tickets/{id}.
func (h *Handler) UpdateTicket(w http.ResponseWriter, r *http.Request) {
	var req UpdateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	t, err := h.service.UpdateTicket(r.Context(), chi.URLParam(r, "id"), req)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.NotFound(w, r, "Ticket not found.")
			return
		}
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, t)
}

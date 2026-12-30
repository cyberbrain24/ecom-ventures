package projects

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"ecom-ventures/backend/internal/middleware"
	pkgAuth "ecom-ventures/backend/pkg/auth"
	"ecom-ventures/backend/pkg/response"
)

// Handler exposes HTTP endpoints for the Projects module.
type Handler struct {
	service *Service
}

// NewHandler constructs a projects HTTP handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func actorFromReq(r *http.Request) (string, string, string) {
	if claims, ok := r.Context().Value(middleware.AuthClaimsKey).(*pkgAuth.Claims); ok && claims != nil {
		return claims.UserID, claims.Email, claims.Role
	}
	return "", "", ""
}

// ListProjects handles GET /api/v1/store/{store_slug}/projects.
func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	userID, _, role := actorFromReq(r)
	list, err := h.service.ListProjects(r.Context(), userID, role, r.URL.Query().Get("status"))
	if err != nil {
		response.InternalServerError(w, r)
		return
	}
	response.JSON(w, http.StatusOK, list)
}

// CreateProject handles POST /api/v1/store/{store_slug}/projects.
func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var req CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, _ := actorFromReq(r)
	p, err := h.service.CreateProject(r.Context(), userID, email, req)
	if err != nil {
		if errors.Is(err, ErrDuplicateQuote) {
			response.Problem(w, r, http.StatusConflict, "DUPLICATE_QUOTE_PROJECT", "Conflict", err.Error())
			return
		}
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, p)
}

// GetProject handles GET /api/v1/store/{store_slug}/projects/{id}.
func (h *Handler) GetProject(w http.ResponseWriter, r *http.Request) {
	userID, _, role := actorFromReq(r)
	detail, err := h.service.GetProjectDetail(r.Context(), chi.URLParam(r, "id"), userID, role)
	if err != nil {
		if errors.Is(err, ErrProjectNotFound) {
			response.NotFound(w, r, "Project not found.")
			return
		}
		response.InternalServerError(w, r)
		return
	}
	response.JSON(w, http.StatusOK, detail)
}

// UpdateProject handles PATCH /api/v1/store/{store_slug}/projects/{id}.
func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	var req UpdateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, role := actorFromReq(r)
	p, err := h.service.UpdateProject(r.Context(), chi.URLParam(r, "id"), userID, email, role, req)
	if err != nil {
		if errors.Is(err, ErrProjectNotFound) {
			response.NotFound(w, r, "Project not found.")
			return
		}
		if errors.Is(err, ErrProjectForbidden) {
			response.Problem(w, r, http.StatusForbidden, "PROJECT_FORBIDDEN", "Forbidden", "Only the project manager or an admin can edit plan and money.")
			return
		}
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, p)
}

// AddContact handles POST /api/v1/store/{store_slug}/projects/{id}/contacts.
func (h *Handler) AddContact(w http.ResponseWriter, r *http.Request) {
	var req AddContactRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, _ := actorFromReq(r)
	c, err := h.service.AddContact(r.Context(), chi.URLParam(r, "id"), userID, email, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, c)
}

// AddItem handles POST /api/v1/store/{store_slug}/projects/{id}/items.
func (h *Handler) AddItem(w http.ResponseWriter, r *http.Request) {
	var req AddItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, _ := actorFromReq(r)
	it, err := h.service.AddItem(r.Context(), chi.URLParam(r, "id"), userID, email, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, it)
}

// AddSupplierQuote handles POST /api/v1/store/{store_slug}/projects/{id}/quotes.
func (h *Handler) AddSupplierQuote(w http.ResponseWriter, r *http.Request) {
	var req AddSupplierQuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, r, "Invalid request JSON payload.")
		return
	}
	userID, email, _ := actorFromReq(r)
	q, err := h.service.AddSupplierQuote(r.Context(), chi.URLParam(r, "id"), userID, email, req)
	if err != nil {
		response.BadRequest(w, r, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, q)
}

// ChooseLowestAll handles POST /api/v1/store/{store_slug}/projects/{id}/quotes/choose-lowest.
func (h *Handler) ChooseLowestAll(w http.ResponseWriter, r *http.Request) {
	userID, email, _ := actorFromReq(r)
	applied, err := h.service.ChooseLowestAll(r.Context(), chi.URLParam(r, "id"), userID, email)
	if err != nil {
		response.InternalServerError(w, r)
		return
	}
	response.JSON(w, http.StatusOK, map[string]int{"applied": applied})
}

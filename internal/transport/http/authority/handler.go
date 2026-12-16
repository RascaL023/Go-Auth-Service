package authority

import (
	"encoding/json"
	"go-auth-service/internal/domain/authority"
	appHttp "go-auth-service/internal/transport/http"
	"go-auth-service/internal/transport/http/helper"
	"net/http"
)

type AuthorityHandler struct {
	service *authority.Service
}

func NewAuthorityHandler(service *authority.Service) *AuthorityHandler {
	return &AuthorityHandler{
		service: service,
	}
}

// =========== READ ===========
func (h *AuthorityHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := helper.ParseID(r.PathValue("id"))
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	entity, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	result := ToAuthorityPublicResponse(entity)
	helper.RespondSuccess(w, 200, "Authority successfully retrivied", result)
}

// =========== WRITE ===========
func (h *AuthorityHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request AuthorityAdminRequest
	if err := decode(r, &request); err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	entity := authority.Authority{
		Name:        request.Name,
		Description: request.Description,
	}

	saved, err := h.service.Create(r.Context(), entity)
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	response := ToAuthorityAdminResponse(saved)
	helper.RespondSuccess(w, 201, "Authority successfully created", response)
}

// =========== UTILS ===========
func decode(r *http.Request, target any) error {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		return appHttp.NewError(
			appHttp.ErrBadJSONBody,
			"JSON Body is invalid",
		)
	}

	return nil
}

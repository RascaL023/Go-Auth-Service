package authority

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-auth-service/internal/domain/authority"
	appHttp "go-auth-service/internal/transport/http"
	"go-auth-service/internal/transport/http/helper"
)

const MAX_REQUEST_BODY_SIZE = 1 << 20 // 1 MiB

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

	output, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	result := ToAuthorityPublicResponse(output)
	helper.RespondSuccess(w, 200, "Authority successfully retrivied", result)
}

// =========== WRITE ===========

func (h *AuthorityHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request AuthorityAdminRequest
	if err := decode(w, r, &request); err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	saved, err := h.service.Create(r.Context(), request.toCreateInput())
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	response := ToAuthorityAdminResponse(saved)
	helper.RespondSuccess(w, 201, "Authority successfully created", response)
}

func (h *AuthorityHandler) Replace(w http.ResponseWriter, r *http.Request) {
	id, err := helper.ParseID(r.PathValue("id"))
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	var request AuthorityAdminRequest
	if err := decode(w, r, &request); err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	saved, err := h.service.ReplaceAll(r.Context(), request.toUpdateInput(id))
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	helper.RespondSuccess(w, 200, "Authority successfully updated", ToAuthorityAdminResponse(saved))
}

func (h *AuthorityHandler) Patch(w http.ResponseWriter, r *http.Request) {
	id, err := helper.ParseID(r.PathValue("id"))
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	var request AuthorityAdminPatchRequest
	if err := decode(w, r, &request); err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	saved, err := h.service.ApplyPatch(r.Context(), request.toPatchInput(id))
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	helper.RespondSuccess(w, 200, "Authority successfully patched", ToAuthorityAdminResponse(saved))
}

// =========== UTIL ===========

func decode(w http.ResponseWriter, r *http.Request, target any) error {
	defer r.Body.Close()

	r.Body = http.MaxBytesReader(w, r.Body, MAX_REQUEST_BODY_SIZE)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return malformedJSONError(err)
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return appHttp.NewError(appHttp.ErrBadJSONBody, "JSON Body must contain a single object")
	}

	return nil
}

func malformedJSONError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return appHttp.NewError(appHttp.ErrPayloadTooLarge, "Request body is too large")
	}

	return appHttp.NewError(appHttp.ErrBadJSONBody, "JSON Body is invalid")
}

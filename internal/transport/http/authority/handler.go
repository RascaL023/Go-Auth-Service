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

type Handler struct {
	service *authority.Service
}

func NewHandler(service *authority.Service) *Handler {
	return &Handler{
		service: service,
	}
}

// =========== READ ===========

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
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

	result := toPublicResponse(output)
	helper.RespondSuccess(w, 200, "Authority successfully retrivied", result)
}

// =========== WRITE ===========

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var request AuthorityAdminRequest
	if err := decodeJSONBody(w, r, &request); err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	saved, err := h.service.Create(r.Context(), request.toCreateInput())
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	response := toAdminResponse(saved)
	helper.RespondSuccess(w, 201, "Authority successfully created", response)
}

func (h *Handler) Replace(w http.ResponseWriter, r *http.Request) {
	id, err := helper.ParseID(r.PathValue("id"))
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	var request AuthorityAdminRequest
	if err := decodeJSONBody(w, r, &request); err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	saved, err := h.service.Replace(r.Context(), request.toReplaceInput(id))
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	helper.RespondSuccess(w, 200, "Authority successfully updated", toAdminResponse(saved))
}

func (h *Handler) Patch(w http.ResponseWriter, r *http.Request) {
	id, err := helper.ParseID(r.PathValue("id"))
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	var request AuthorityAdminPatchRequest
	if err := decodeJSONBody(w, r, &request); err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	saved, err := h.service.Patch(r.Context(), request.toPatchInput(id))
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	helper.RespondSuccess(w, 200, "Authority successfully patched", toAdminResponse(saved))
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := helper.ParseID(r.PathValue("id"))
	if err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	if err := h.service.DeleteByID(r.Context(), id); err != nil {
		helper.RespondError(w, err.Error(), nil, err)
		return
	}

	helper.RespondSuccessNoContent(w)
}

// =========== UTIL ===========

func decodeJSONBody(w http.ResponseWriter, r *http.Request, target any) error {
	defer r.Body.Close()

	r.Body = http.MaxBytesReader(w, r.Body, MAX_REQUEST_BODY_SIZE)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return toRequestBodyError(err)
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return appHttp.NewError(appHttp.ErrBadJSONBody, "JSON Body must contain a single object")
	}

	return nil
}

func toRequestBodyError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return appHttp.NewError(appHttp.ErrPayloadTooLarge, "Request body is too large")
	}

	return appHttp.NewError(appHttp.ErrBadJSONBody, "JSON Body is invalid")
}

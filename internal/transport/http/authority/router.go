package authority

import (
	appHttp "go-auth-service/internal/transport/http"
	"go-auth-service/internal/transport/http/helper"
	"net/http"
)

type AuthorityRouter struct {
	mux     *http.ServeMux
	handler *Handler
}

const baseEndpoint = "/api/v1/authorities"

func NewAuthorityRouter(mux *http.ServeMux, handler *Handler) *AuthorityRouter {
	return &AuthorityRouter{
		mux:     mux,
		handler: handler,
	}
}

func (r *AuthorityRouter) RegisterRoutes() {
	allowed := "POST"
	r.mux.HandleFunc("POST "+baseEndpoint, r.handler.Create)

	r.mux.Handle(baseEndpoint, notAllowedMethod(allowed))

	itemByID := baseEndpoint + "/{id}"
	allowed = "GET, PUT, PATCH, DELETE, HEAD"
	r.mux.HandleFunc("GET "+itemByID, r.handler.GetByID)
	r.mux.HandleFunc("PUT "+itemByID, r.handler.Replace)
	r.mux.HandleFunc("PATCH "+itemByID, r.handler.Patch)
	r.mux.HandleFunc("DELETE "+itemByID, r.handler.Delete)

	r.mux.Handle(itemByID, notAllowedMethod(allowed))
}

func notAllowedMethod(allowed string) http.HandlerFunc {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		req *http.Request,
	) {
		helper.RespondError(
			w, appHttp.NewError(
				appHttp.ErrMethodNotAllowed,
				"Allowed method: "+allowed,
			),
		)
	})
}

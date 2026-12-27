package authority

import (
	"net/http"
)

type AuthorityRouter struct {
	mux     *http.ServeMux
	handler *AuthorityHandler
}

const baseEndpoint = "/api/v1/authorities"

func NewAuthorityRouter(mux *http.ServeMux, handler *AuthorityHandler) *AuthorityRouter {
	return &AuthorityRouter{
		mux:     mux,
		handler: handler,
	}
}

func (r *AuthorityRouter) Handle() {
	r.mux.HandleFunc("GET "+baseEndpoint+"/{id}", r.handler.GetByID)
	r.mux.HandleFunc("POST "+baseEndpoint, r.handler.Create)
	r.mux.HandleFunc("PUT "+baseEndpoint+"/{id}", r.handler.Replace)
	r.mux.HandleFunc("PATCH "+baseEndpoint+"/{id}", r.handler.Patch)
}

package http

import "net/http"

func (h *UserHandler) RegisterAuthRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/sign-up/", h.AuthSignUp)
}

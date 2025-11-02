package http

import (
	"net/http"
)

func (h *UserHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {

	http.Error(w, "error: forbidden", http.StatusForbidden)
	return

}

func (h *UserHandler) AuthSignUp(w http.ResponseWriter, r *http.Request) {

	w.WriteHeader(http.StatusCreated)
}

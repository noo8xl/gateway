package middlewares

import (
	"net/http"
	"os"
)

func ApiAccessMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		token := r.Header.Get("X-API-KEY")
		if token == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		t := os.Getenv("API_ACCESS_TOKEN")
		if t == "" {
			http.Error(w, "ServerError", http.StatusExpectationFailed)
			return
		}

		if token != t {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

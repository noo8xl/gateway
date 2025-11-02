package middlewares

import (
	"context"
	"net/http"
	"strings"

	"example.com/gateway/guards"
	pb "example.com/gen/auth"
)

type contextKey string

const CustomerKey contextKey = "customerDto"

func AuthMiddleware(next http.Handler, authClient pb.AuthServiceClient) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// ------------------------- authless routes
		if strings.Contains(r.URL.Path, "/auth") || strings.Contains(r.URL.Path, "/health") {
			next.ServeHTTP(w, r)
			return
		}

		token := r.Header.Get("Authorization")
		if token == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		t := strings.TrimSuffix(strings.Split(token, "Bearer ")[1], `"`)

		customer, err := authClient.ValidateToken(r.Context(), &pb.ValidateTokenRequest{Token: t})
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// ------------------------- admin routes guard
		if strings.Contains(r.URL.Path, "/admin/") {

			token := r.Header.Get("ADMIN-ACCESS-KEY")
			if token == "" {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			status := guards.AdminGuard(token, customer.Role)
			if status >= 200 && status < 300 {
				next.ServeHTTP(w, r)
				return
			} else {
				http.Error(w, "Forbidden", status)
				return
			}
		}

		// Use custom key type instead of string
		ctx := context.WithValue(r.Context(), CustomerKey, customer)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}

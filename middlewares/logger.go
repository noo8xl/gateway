package middlewares

import (
	"net/http"
	"strings"
	"time"

	"example.com/gateway/internal/repository/redis"
	"example.com/gateway/pkg/model"
	"example.com/pkg/utils/exceptions"

	authPb "example.com/gen/auth"
)

func LoggerMiddleware(next http.Handler, storage *redis.RedisService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// ------------------------- authless routes
		if strings.Contains(r.URL.Path, "/auth") || strings.Contains(r.URL.Path, "/health") {
			next.ServeHTTP(w, r)
			return
		}

		dto := &model.LoggerDto{
			Timestamp:    time.Now().Unix(),
			CustomerId:   r.Context().Value(CustomerKey).(*authPb.Customer).CustomerId,
			CustomerRole: r.Context().Value(CustomerKey).(*authPb.Customer).Role,

			IpAddress:     r.RemoteAddr,
			CustomerEmail: r.Context().Value(CustomerKey).(*authPb.Customer).Email,
			RequestMethod: r.Method,
			RequestUrl:    r.URL.Path,
			UserAgent:     r.UserAgent(),
			Referer:       r.Referer(),
			Host:          r.Host,
		}

		if err := storage.PublishLog("user-logs", dto); err != nil {
			exceptions.HandleAnException(err)
		}

		next.ServeHTTP(w, r)
	})
}

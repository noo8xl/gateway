package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	authPb "example.com/gen/auth"
	catalogPb "example.com/gen/catalog"
	cdnPb "example.com/gen/cdn"
	customerPb "example.com/gen/customer"
	notificationsPb "example.com/gen/notifications"
	ordersPb "example.com/gen/orders"
	"example.com/pkg/utils/exceptions"

	adminRoutes "example.com/gateway/internal/handler/http/admin"
	userRoutes "example.com/gateway/internal/handler/http/user"
	"example.com/gateway/pkg/model"
)

// ###############################################################################

func registerRoutes(mux *http.ServeMux, userHandler *userRoutes.UserHandler, adminHandler *adminRoutes.AdminHandler) {

	// register user routes
	userHandler.RegisterAuthRoutes(mux)

	// register admin routes
	adminHandler.RegisterAdminRoutes(mux)

}

// func closeClients(clients map[string]interface{}) {
// 	for _, client := range clients {
// 		if conn, ok := client.(*grpc.ClientConn); ok {
// 			conn.Close()
// 		}
// 	}
// }

func healthCheckHandler(clients map[string]any) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		var (
			// mu      sync.Mutex
			// wgErr   error
			allHealthy = true
			wg         sync.WaitGroup
			results    = make(chan (model.HealthCheckResult), len(clients))
		)

		for service, client := range clients {
			wg.Add(1)

			go func(client any) {

				defer wg.Done()
				isHealthy := isServiceHealthy(client)

				results <- model.HealthCheckResult{
					Service: service,
					Status:  isHealthy,
				}
			}(client)
		}

		go func() {
			wg.Wait()
			close(results)
		}()

		for result := range results {
			if !result.Status {
				_ = exceptions.HandleAnException(fmt.Errorf("%s service UNHEALTHY", result.Service))
				allHealthy = false
			}
		}

		if !allHealthy {
			http.Error(w, "one or more services are unhealthy", http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
	})
}

func isServiceHealthy(client any) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	switch c := client.(type) {
	case authPb.AuthServiceClient:
		_, err := c.HealthCheck(ctx, &authPb.HealthCheckRequest{})
		return err == nil
	case catalogPb.CatalogServiceClient:
		_, err := c.HealthCheck(ctx, &catalogPb.HealthCheckRequest{})
		return err == nil
	case cdnPb.CDNServiceClient:
		_, err := c.HealthCheck(ctx, &cdnPb.HealthCheckRequest{})
		return err == nil
	case customerPb.CustomerServiceClient:
		_, err := c.HealthCheck(ctx, &customerPb.HealthCheckRequest{})
		return err == nil
	case notificationsPb.NotificationsServiceClient:
		_, err := c.HealthCheck(ctx, &notificationsPb.HealthCheckRequest{})
		return err == nil
	case ordersPb.OrdersServiceClient:
		_, err := c.HealthCheck(ctx, &ordersPb.HealthCheckRequest{})
		return err == nil
	default:
		return false
	}
}

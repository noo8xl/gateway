package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"example.com/gateway/config"
	"example.com/pkg/utils/exceptions"
	"example.com/pkg/utils/server"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	authPb "example.com/gen/auth"
	catalogPb "example.com/gen/catalog"
	cdnPb "example.com/gen/cdn"
	customerPb "example.com/gen/customer"
	notificationsPb "example.com/gen/notifications"
	ordersPb "example.com/gen/orders"

	logconsumer "example.com/gateway/internal/consumer/log"
	adminRoutes "example.com/gateway/internal/handler/http/admin"
	userRoutes "example.com/gateway/internal/handler/http/user"
	"example.com/gateway/internal/repository/redis"

	"example.com/gateway/middlewares"
)

func init() {
	_ = godotenv.Load()
}

func main() {

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	httpServerAddress := server.GetLocalServerAddress("gateway")
	cfg := config.LoadConfig()

	clients := initClients(cfg, logger)
	defer func() {
		for _, client := range clients {
			if conn, ok := client.(*grpc.ClientConn); ok {
				if err := conn.Close(); err != nil {
					logger.Error("failed to close gRPC connection", zap.Error(err))
				}
			}
		}
	}()

	mux := http.NewServeMux()

	mux.Handle("/health/", healthCheckHandler(clients))
	mux.Handle("/metrics/", promhttp.Handler())

	userHandler := userRoutes.NewUserHandler(
		clients["auth"].(authPb.AuthServiceClient),
		clients["catalog"].(catalogPb.CatalogServiceClient),
		clients["cdn"].(cdnPb.CDNServiceClient),
		clients["customer"].(customerPb.CustomerServiceClient),
		clients["notifications"].(notificationsPb.NotificationsServiceClient),
		clients["orders"].(ordersPb.OrdersServiceClient),
	)

	adminHandler := adminRoutes.NewAdminHandler(
		clients["auth"].(authPb.AuthServiceClient),
		clients["catalog"].(catalogPb.CatalogServiceClient),
		clients["cdn"].(cdnPb.CDNServiceClient),
		clients["customer"].(customerPb.CustomerServiceClient),
		clients["notifications"].(notificationsPb.NotificationsServiceClient),
		clients["orders"].(ordersPb.OrdersServiceClient),
	)

	registerRoutes(mux, userHandler, adminHandler)

	storage := redis.New()
	consumer := logconsumer.New()

	// start log consumer here
	go consumer.Consume()

	// serverHandlers := middlewares .....
	serverHandlers := middlewares.AuthMiddleware(
		middlewares.LoggerMiddleware(
			middlewares.MetricsMiddleware(mux),
			storage,
		),
		clients["auth"].(authPb.AuthServiceClient),
	)

	server := config.GetServerConfig(httpServerAddress, serverHandlers)

	go func() {
		log.Printf("gateway server is running successfully on %s", httpServerAddress)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			msg := fmt.Errorf("failed to start http server: %v", err)
			exceptions.HandleAnException(msg)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("shutting down gracefully...")
	if err := server.Shutdown(shutdownCtx); err != nil {
		msg := fmt.Errorf("server forced to shutdown: %v", err)
		exceptions.HandleAnException(msg)
	}

	log.Println("server exited properly")

}

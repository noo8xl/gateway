package main

import (
	"crypto/tls"
	"fmt"
	"os"

	"example.com/gateway/pkg/model"
	"example.com/pkg/utils/exceptions"
	grpc_retry "github.com/grpc-ecosystem/go-grpc-middleware/retry"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"

	authPb "example.com/gen/auth"
	catalogPb "example.com/gen/catalog"
	cdnPb "example.com/gen/cdn"
	customerPb "example.com/gen/customer"
	notificationsPb "example.com/gen/notifications"
	ordersPb "example.com/gen/orders"
)

// ###############################################################################

// initClients -> get grpc client list as a response
func initClients(cfg *model.ServerConfig, logger *zap.Logger) map[string]any {

	clients := make(map[string]any)
	env := os.Getenv("GO_ENV")

	retryOpts := []grpc_retry.CallOption{
		grpc_retry.WithMax(uint(cfg.RetryConfig.MaxAttempts)),
		grpc_retry.WithBackoff(grpc_retry.BackoffLinear(cfg.RetryConfig.Backoff)),
	}

	for service, address := range cfg.Services {
		var conn *grpc.ClientConn
		var err error

		switch env {
		case "production":
			conn, err = initConnectionWithRetry(address, retryOpts, cfg.TLS)
		default:
			conn, err = initConnection(address, retryOpts)
		}

		if err != nil {
			logger.Fatal("failed to initialize client",
				zap.String("service", service),
				zap.Error(exceptions.HandleAnException(err)))
		}

		client := initService(service, conn)
		clients[service] = client

	}

	return clients
}

// initConnection -> init and returns grpc client
func initConnection(serverAddress string, retryOpts []grpc_retry.CallOption) (*grpc.ClientConn, error) {

	var creds credentials.TransportCredentials
	var err error
	creds = insecure.NewCredentials()

	conn, err := grpc.NewClient(
		serverAddress,
		grpc.WithTransportCredentials(creds),
		grpc.WithChainUnaryInterceptor(
			grpc_retry.UnaryClientInterceptor(retryOpts...),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create grpc client <serverAddress: %s>: %v", serverAddress, err)
	}

	return conn, nil
}

// initConnectionWithRetry -> init and returns one of the grpc service client
// ## (prod use only)
func initConnectionWithRetry(address string, retryOpts []grpc_retry.CallOption, tlsConfig model.TLSConfig) (*grpc.ClientConn, error) {

	var creds credentials.TransportCredentials

	if os.Getenv("GO_ENV") == "production" {
		if tlsConfig.CertFile == "" || tlsConfig.KeyFile == "" {
			return nil, fmt.Errorf("TLS cert file or key file is not set")
		}

		cert, err := tls.LoadX509KeyPair(tlsConfig.CertFile, tlsConfig.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load TLS cert: %v", err)
		}
		creds = credentials.NewServerTLSFromCert(&cert)
	} else {
		creds = insecure.NewCredentials()
	}

	return grpc.NewClient(
		address,
		grpc.WithTransportCredentials(creds),
		grpc.WithChainUnaryInterceptor(
			grpc_retry.UnaryClientInterceptor(retryOpts...),
		),
	)
}

// initService -> init and returns one of the grpc service client
func initService(serviceName string, conn *grpc.ClientConn) any {
	switch serviceName {
	case "auth":
		return authPb.NewAuthServiceClient(conn)
	case "catalog":
		return catalogPb.NewCatalogServiceClient(conn)
	case "cdn":
		return cdnPb.NewCDNServiceClient(conn)
	case "customer":
		return customerPb.NewCustomerServiceClient(conn)
	case "notifications":
		return notificationsPb.NewNotificationsServiceClient(conn)
	case "orders":
		return ordersPb.NewOrdersServiceClient(conn)
	// case "promotions":
	// 	return promotionsPb.NewPromotionsServiceClient(conn)
	default:
		msg := fmt.Errorf("unknown service: %s", serviceName)
		exceptions.HandleAnException(msg)
		return nil

	}
}

package config

import (
	"net/http"
	"os"
	"time"

	"example.com/gateway/pkg/model"
)

func GetServerConfig(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:           address,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		IdleTimeout:    10 * time.Second,
		MaxHeaderBytes: 1 << 20,
		Handler:        handler,
	}
}

func LoadConfig() *model.ServerConfig {
	conf := &model.ServerConfig{
		Services: map[string]string{
			"auth":          "auth-service:10001",
			"catalog":       "catalog-service:10002",
			"cdn":           "cdn-service:10003",
			"customer":      "customer-service:10004",
			"notifications": "notifications-service:10006",
			"orders":        "orders-service:10007",
			// "promotions":      "promotions-service:10008",
		},
		RetryConfig: model.RetryConfig{
			MaxAttempts: 3,
			Backoff:     1 * time.Second,
		},
	}

	env := os.Getenv("GO_ENV")

	if env == "production" {
		conf.TLS = model.TLSConfig{
			CertFile: "certs/prod.crt",
			KeyFile:  "certs/prod.key",
		}
	} else {
		// set TLS config for development or testing environment
		conf.TLS = model.TLSConfig{}
	}

	return conf
}

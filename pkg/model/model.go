package model

import "time"

type ServerConfig struct {
	Services    map[string]string
	TLS         TLSConfig
	RetryConfig RetryConfig
}

type TLSConfig struct {
	CertFile string
	KeyFile  string
}

type RetryConfig struct {
	MaxAttempts int
	Backoff     time.Duration
}

type HealthCheckResult struct {
	Service string
	Status  bool
}

type LoggerDto struct {
	Timestamp    int64
	CustomerId   uint64
	CustomerRole string

	IpAddress     string
	CustomerEmail string
	RequestMethod string
	RequestUrl    string
	UserAgent     string
	Referer       string
	Host          string
}

package config_test

import (
	"testing"

	"example.com/gateway/config"
)

func TestGetRedisConfig(t *testing.T) {

	opts, err := config.GetRedisConfig()
	if err != nil {
		t.Fatalf("got en error")
	}

	if opts == nil {
		t.Fatalf("got an empty redis opts: %v", opts)
	}
}

func TestServerConfig(t *testing.T) {
	server := config.GetServerConfig("localhost:3000", nil)
	if server == nil {
		t.Fatalf("got an empty server config")
	}
}

func TestLoadConfig(t *testing.T) {
	cfg := config.LoadConfig()
	if cfg == nil {
		t.Fatalf("got an empty server config")
	}
}

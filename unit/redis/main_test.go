package redis_test

import (
	"testing"

	"example.com/gateway/internal/repository/redis"
	"github.com/joho/godotenv"
)

var (
	svc    *redis.RedisService = nil
	key                        = "testKey"
	key2                       = "testKey2"
	value                      = "testValue"
	values                     = map[string]string{
		"key1": "value1",
		"key2": "value2",
	}
)

func TestInitCacheService(t *testing.T) {

	err := godotenv.Load("../../../../.env")
	if err != nil {
		t.Fatalf("error loading .env file: %v", err)
	}

	svc = redis.New()
	if svc == nil {
		t.Fatal("got an empty service")
	}
}

func TestPingCacheService(t *testing.T) {
	err := svc.Ping()
	if err != nil {
		t.Fatalf("got an error during the db ping: %v", err)
	}
}

func TestDisconnectCacheService(t *testing.T) {
	err := svc.Disconnect()
	if err != nil {
		t.Fatalf("got an error during the db disconnect: %v", err)
	}
}

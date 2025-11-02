package redis_test

import (
	"testing"

	"example.com/gateway/internal/repository/redis"
)

func TestCreateSingleCacheData(t *testing.T) {

	svc = redis.New()
	if svc == nil {
		t.Fatal("got an empty service")
	}

	err := svc.WriteSingleData(key, value)
	if err != nil {
		t.Fatalf("wright single cache data failed with: %v", err)
	}

}

func TestReadSingleCacheData(t *testing.T) {

	svc = redis.New()
	if svc == nil {
		t.Fatal("got an empty service")
	}

	res := svc.ReadSingleData(key)
	if res[key] == "" {
		t.Fatalf("reading single cache data failed with: %v", res)
	}
	if res[key] != value {
		t.Fatalf("reading single cache data failed with: %v", res)
	}

}

func TestClearSingleCacheData(t *testing.T) {

	key := "testKey"
	svc = redis.New()

	err := svc.ClearSingleData(key)
	if err != nil {
		t.Fatalf("clearing single cache data failed with: %v", err)
	}

}

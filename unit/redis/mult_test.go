package redis_test

import (
	"testing"

	"example.com/gateway/internal/repository/redis"
)

func TestCreateMultCacheData(t *testing.T) {

	svc = redis.New()
	if svc == nil {
		t.Fatal("got an empty service")
	}

	err := svc.WriteMultCacheData(key, values)
	if err != nil {
		t.Fatalf("wright mult cache data failed with: %v", err)
	}

	err = svc.WriteMultCacheData(key2, values)
	if err != nil {
		t.Fatalf("wright mult cache data failed with: %v", err)
	}

}

func TestReadMultCacheData(t *testing.T) {

	svc = redis.New()
	if svc == nil {
		t.Fatal("got an empty service")
	}

	_, err := svc.ReadMultCacheData(key)
	if err != nil {
		t.Fatalf("reading mult cache data failed with: %v", err)
	}

}

func TestClearMultCacheData(t *testing.T) {

	svc = redis.New()

	err := svc.ClearMultKeysData(key, key2)
	if err != nil {
		t.Fatalf("clearing mult cache data failed with: %v", err)
	}

}

package redis

import (
	"context"
	"log"

	"example.com/gateway/config"
	"example.com/pkg/utils/exceptions"
	"github.com/redis/go-redis/v9"
)

type RedisService struct {
	rdb *redis.Client
}

func New() *RedisService {

	client := connectClient()
	if client == nil {
		log.Fatalf("got an empty cache service instance")
	}

	return &RedisService{rdb: client}
}

func connectClient() *redis.Client {

	var client *redis.Client
	var opts *redis.Options
	var err error

	opts, err = config.GetRedisConfig()
	if err != nil {
		return nil
	}

	client = redis.NewClient(opts)
	return client
}

func (s *RedisService) Ping() error {
	ctx := context.Background()

	_, err := s.rdb.Ping(ctx).Result()
	if err != nil {
		return err
	}

	return nil
}

func (s *RedisService) Disconnect() error {

	err := s.rdb.Close()
	if err != nil {
		return exceptions.HandleAnException(err)
	}

	return nil
}

package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"example.com/gateway/pkg/model"
	"example.com/pkg/utils/exceptions"
	"github.com/redis/go-redis/v9"
)

func (storage *RedisService) PublishLog(channel string, dto *model.LoggerDto) error {

	jsonData, err := json.Marshal(dto)
	if err != nil {
		return fmt.Errorf("failed to marshal log data: %v", err)
	}

	// async sending in the new goroutine
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		err := storage.rdb.Publish(ctx, channel, jsonData).Err()
		if err != nil {
			exceptions.HandleAnException(err)
			// log.Printf("❌ Failed to publish log to Redis: %v", err)

			// Fallback: local file writing
			// fallbackLog(jsonData)
		}
	}()

	return nil
}

func (storage *RedisService) Subscribe(channel string) *redis.PubSub {
	return storage.rdb.Subscribe(context.Background(), channel)
}

// func (storage *RedisService) GetClient() *redis.Client {
// 	return rdb
// }

// func (storage *RedisService) Close() error {
// 	return rdb.Close()
// }

// Fallback -> if redis crashed
// func (storage *RedisService) fallbackLog(data []byte) {
// 	log.Printf("📝 FALLBACK LOG: %s", string(data))
// }

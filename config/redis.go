package config

import (
	"errors"
	"os"

	"example.com/pkg/utils/exceptions"
	"github.com/redis/go-redis/v9"
)

func GetRedisConfig() (*redis.Options, error) {

	var opts *redis.Options
	env := os.Getenv("GO_ENV")

	switch env {
	case "development":
		opts = &redis.Options{
			Addr: "127.0.0.1" + ":" + "6379",
			DB:   0,
		}
	case "production":
		opts = &redis.Options{
			Addr:     os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"),
			Username: os.Getenv("REDIS_USERNAME"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       0,
		}
	case "test":
		opts = &redis.Options{
			Addr: "127.0.0.1" + ":" + "6379",
			DB:   0,
		}
	default:
		return nil, exceptions.HandleAnException(errors.New("gateway: invalid service name to get redis config"))
	}

	return opts, nil
}

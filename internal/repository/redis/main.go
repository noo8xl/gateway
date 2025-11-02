package redis

import (
	"context"
	"time"
)

// ####################################################################################
// ####################################################################################
// ####################################################################################
// ####################################################################################
// ###################### basic cache manipulation functions below ####################
// ####################################################################################

func (s *RedisService) WriteSingleData(key string, value string) error {

	err := s.rdb.Set(context.Background(), key, value, 5*time.Minute).Err()
	if err != nil {
		return err
	}

	return nil
}

func (s *RedisService) ReadSingleData(key string) map[string]string {

	res := make(map[string]string)

	str := s.rdb.Get(context.Background(), key)
	res[key] = str.Val()

	return res
}

func (s *RedisService) ClearSingleData(key string) error {

	err := s.rdb.Del(context.Background(), key).Err()
	if err != nil {
		return err
	}

	return nil
}

// ####################################################################################

func (s *RedisService) WriteMultCacheData(key string, data map[string]string) error {
	ctx := context.Background()

	pipe := s.rdb.Pipeline()
	pipe.HSet(context.Background(), key, data)
	pipe.Expire(context.Background(), key, 5*time.Minute)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (s *RedisService) ReadMultCacheData(key string) (map[string]string, error) {
	return s.rdb.HGetAll(context.Background(), key).Result()
}

func (s *RedisService) ClearMultKeysData(key ...string) error {

	for _, k := range key {
		err := s.rdb.Del(context.Background(), k).Err()
		if err != nil {
			return err
		}
	}

	return nil
}

package utils

import "github.com/go-redis/redis/v8"

func NewRedisClient(config *Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     config.Server,
		Password: config.Password,
		DB:       config.DB,
	})
}

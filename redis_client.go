package main

import "github.com/redis/go-redis/v9"
import "os"
import "sync"

var redisClient *redis.Client
var once sync.Once

func getRedisClient() *redis.Client {
	once.Do(func() {
		addr := os.Getenv("REDIS_ADDR")
		if addr == "" {
			addr = "localhost:6379"
		}
		password := os.Getenv("REDIS_PASSWORD")
		db := 0 // You can parse from env if needed

		redisClient = redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: password,
			DB:       db,
			Protocol: 2,
		})
	})
	return redisClient
}

package db

import (
	"context"
	"fmt"
	"sync"

	"cloudpan/config"

	"github.com/redis/go-redis/v9"
)

var (
	rdb      *redis.Client
	redOnce  sync.Once
)

func GetRedis() *redis.Client {
	redOnce.Do(func() {
		c := config.Get().Redis
		rdb = redis.NewClient(&redis.Options{
			Addr:     fmt.Sprintf("%s:%d", c.Host, c.Port),
			Password: c.Password,
			DB:       c.DB,
		})
		if err := rdb.Ping(context.Background()).Err(); err != nil {
			panic("failed to connect redis: " + err.Error())
		}
	})
	return rdb
}

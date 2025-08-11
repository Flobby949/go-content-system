package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
)

func main() {
	rdb := connRdb()
	ctx := context.Background()
	if err := rdb.Set(ctx, "demo", 1, 5*time.Second).Err(); err != nil {
		return
	}
	result, err := rdb.Get(ctx, "demo").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return
	}
	fmt.Println(result)
}

func connRdb() *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		panic(err)
	}

	return rdb
}

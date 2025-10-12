// internal/repository/redis/streams.go
package redisrepo

import (
  "github.com/redis/go-redis/v9"
)

type Streams struct{ rdb *redis.Client }

func NewStreams(addr, password string) *Streams {
  return &Streams{ rdb: redis.NewClient(&redis.Options{Addr: addr, Password: password}) }
}



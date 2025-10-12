// internal/repository/redis/cache.go
package redisrepo

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct{ rdb *redis.Client }

func New(addr, password string) *Cache {
	return &Cache{rdb: redis.NewClient(&redis.Options{Addr: addr, Password: password})}
}

	func (c *Cache) SetOrderStatus(ctx context.Context, orderID, status string, ttlSeconds int64) error {
		return c.rdb.Set(ctx, "order:status:"+orderID, status, time.Duration(ttlSeconds)*time.Second).Err()
	}

	func (c *Cache) GetOrderStatus(ctx context.Context, orderID string) (string, error) {
		return c.rdb.Get(ctx, "order:status:"+orderID).Result()
	}

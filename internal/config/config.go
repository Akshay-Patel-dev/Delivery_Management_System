// internal/config/config.go
package config

import (
  "os"
  "time"
)

type Config struct {
  HTTPAddr     string
  PGURL        string
  RedisAddr    string
  RedisPassword string
  JWTSecret    string
  TrackingTick time.Duration
}

func FromEnv() Config {
    // Default tick duration
    tick := 3 * time.Second

    // Try to parse TRACKING_TICK_SEC if provided
    if v := os.Getenv("TRACKING_TICK_SEC"); v != "" {
      d, err := time.ParseDuration(v)
      if err == nil {
        tick = d
      }
    }
    
  return Config{
    HTTPAddr:      normalizeAddr(getenv("HTTP_ADDR", "8080")),
    PGURL:         getenv("PG_URL", "postgres://myuser:mypassword@localhost:5432/mydb?sslmode=disable"),
    RedisAddr:     getenv("REDIS_ADDR", "localhost:6379"),
    RedisPassword: getenv("REDIS_PASSWORD", "mypassword"),
    JWTSecret:     getenv("JWT_SECRET", "devsecret"),
    TrackingTick:  tick,
  }
}

func getenv(k, def string) string {
  if v := os.Getenv(k); v != "" { return v }
  return def
}

func normalizeAddr(addr string) string {
  if len(addr) > 0 && addr[0] != ':' {
      return ":" + addr
  }
  return addr
}

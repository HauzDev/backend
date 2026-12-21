package extra

import (
	"os"
	"sync"

	"github.com/redis/go-redis/v9"
)

var (
	redisOnce   sync.Once
	redisClient *redis.Client
)

// Redis devolve o cliente compartilhado. REDIS_URL (padrão: redis://localhost:6379/0).
func Redis() *redis.Client {
	redisOnce.Do(func() {
		url := os.Getenv("REDIS_URL")
		if url == "" {
			url = "redis://localhost:6379/0"
		}
		opts, err := redis.ParseURL(url)
		if err != nil {
			panic("REDIS_URL inválida: " + err.Error())
		}
		redisClient = redis.NewClient(opts)
	})
	return redisClient
}

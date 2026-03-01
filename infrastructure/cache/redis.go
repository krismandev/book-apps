package cache

import (
	"context"
	"errors"
	"sync"
	"time"

	"book-apps/internal/config"

	"github.com/redis/go-redis/v9"
)

type RedisConnection struct {
	Client *redis.Client
	Data   map[string]string
}

var (
	redisInstance *RedisConnection
	redisOnce     sync.Once
)

func NewRedisConnection(cfg *config.Config) (*RedisConnection, error) {
	var err error
	// redisOnce.Do(func() {
	// 	client := redis.NewClient(&redis.Options{
	// 		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
	// 		Password: cfg.RedisPassword,
	// 		DB:       cfg.RedisDB,
	// 	})

	// 	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// 	defer cancel()

	// 	if pingErr := client.Ping(ctx).Err(); pingErr != nil {
	// 		logrus.Errorf("Failed to connect to Redis: %v", pingErr)
	// 		err = pingErr
	// 		return
	// 	}

	// 	logrus.Info("Redis connection initiated")
	// 	redisInstance = &RedisConnection{Client: client}
	// })
	return redisInstance, err
}

func (r *RedisConnection) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	r.Data[key] = value
	return nil
}

func (r *RedisConnection) Get(ctx context.Context, key string) (string, error) {
	if value, ok := r.Data[key]; ok {
		return value, nil
	}
	return "", errors.New("key " + key + "not found")
}

func (r *RedisConnection) Delete(ctx context.Context, key string) error {
	delete(r.Data, key)
	return nil
}

func (r *RedisConnection) Exists(ctx context.Context, key string) (bool, error) {
	_, ok := r.Data[key]
	return ok, nil
}

func (r *RedisConnection) DeleteByPattern(ctx context.Context, pattern string) error {
	// var cursor uint64
	// for {
	//     keys, nextCursor, err := r.client.Scan(ctx, cursor, pattern, 100).Result()
	//     if err != nil {
	//         return err
	//     }
	//     if len(keys) > 0 {
	//         r.client.Del(ctx, keys...)
	//     }
	//     cursor = nextCursor
	//     if cursor == 0 {
	//         break
	//     }
	// }
	return nil
}

func GetRedisInstance() *RedisConnection {
	if redisInstance != nil {
		return redisInstance
	}
	panic("Redis connection not initiated")
}

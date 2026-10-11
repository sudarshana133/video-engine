package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache interface {
	Get(ctx context.Context, key string, data any) error
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

func GetOrSet[T any](
	ctx context.Context,
	cache Cache,
	key string,
	ttl time.Duration,
	fetch func(ctx context.Context) (T, error),
) (T, error) {
	var zero T

	var value T

	err := cache.Get(ctx, key, &value)

	if err == nil {
		// cache hit and we have value
		return value, nil
	}

	if !errors.Is(err, redis.Nil) {
		// Real Redis error. Fail open: go straight to the source.
		return fetch(ctx)
	}

	// cache miss -> fetch from db
	raw, err := fetch(ctx)
	if err != nil {
		return zero, err
	}

	// Best effort write; do not fail the requests
	_ = cache.Set(ctx, key, raw, ttl)
	return raw, nil
}

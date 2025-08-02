// internal/services/cache.go
package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

type CacheService struct {
	client *redis.Client
}

func NewCacheService(client *redis.Client) *CacheService {
	return &CacheService{client: client}
}

// Set stores a value in cache with expiration
func (s *CacheService) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	jsonValue, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	return s.client.Set(ctx, key, jsonValue, expiration).Err()
}

// Get retrieves a value from cache
func (s *CacheService) Get(ctx context.Context, key string, dest interface{}) error {
	val, err := s.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("key not found")
		}
		return fmt.Errorf("failed to get value: %w", err)
	}

	return json.Unmarshal([]byte(val), dest)
}

// Delete removes a key from cache
func (s *CacheService) Delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, key).Err()
}

// Exists checks if a key exists in cache
func (s *CacheService) Exists(ctx context.Context, key string) (bool, error) {
	result, err := s.client.Exists(ctx, key).Result()
	return result > 0, err
}

// SetWithTags stores a value with tags for group invalidation
func (s *CacheService) SetWithTags(ctx context.Context, key string, value interface{}, tags []string, expiration time.Duration) error {
	// Store the main value
	if err := s.Set(ctx, key, value, expiration); err != nil {
		return err
	}

	// Store tag relationships
	for _, tag := range tags {
		tagKey := fmt.Sprintf("tag:%s", tag)
		s.client.SAdd(ctx, tagKey, key)
		s.client.Expire(ctx, tagKey, expiration)
	}

	return nil
}

// InvalidateByTag removes all keys associated with a tag
func (s *CacheService) InvalidateByTag(ctx context.Context, tag string) error {
	tagKey := fmt.Sprintf("tag:%s", tag)
	keys, err := s.client.SMembers(ctx, tagKey).Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		// Delete all keys associated with the tag
		if err := s.client.Del(ctx, keys...).Err(); err != nil {
			return err
		}
	}

	// Delete the tag set itself
	return s.client.Del(ctx, tagKey).Err()
}

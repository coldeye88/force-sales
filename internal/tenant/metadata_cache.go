package tenant

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Metadata struct {
	ID          string `json:"id"`
	Subdomain   string `json:"subdomain"`
	Status      string `json:"status"`
	DatabaseURL string `json:"database_url"`
}

type MetadataCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewMetadataCache(client *redis.Client, ttl time.Duration) *MetadataCache {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &MetadataCache{client: client, ttl: ttl}
}
func (c *MetadataCache) Get(ctx context.Context, tenantID string) (Metadata, bool, error) {
	b, err := c.client.Get(ctx, fmt.Sprintf("tenant:%s:metadata", tenantID)).Bytes()
	if err == redis.Nil {
		return Metadata{}, false, nil
	}
	if err != nil {
		return Metadata{}, false, err
	}
	var m Metadata
	if err = json.Unmarshal(b, &m); err != nil {
		return Metadata{}, false, err
	}
	return m, true, nil
}
func (c *MetadataCache) Set(ctx context.Context, m Metadata) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, fmt.Sprintf("tenant:%s:metadata", m.ID), b, c.ttl).Err()
}
func (c *MetadataCache) Invalidate(ctx context.Context, tenantID string) error {
	return c.client.Del(ctx, fmt.Sprintf("tenant:%s:metadata", tenantID)).Err()
}

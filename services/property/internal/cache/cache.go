// Package cache — кэш каталога в Redis по схеме cache-aside.
// Карточка объекта кэшируется по ключу property:<id>. Результаты поиска
// кэшируются под ключом с «версией каталога»: при любом изменении версия
// увеличивается, и старые результаты поиска перестают использоваться.
package cache

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/FITHI72/rentestate/services/property/internal/domain"
)

const (
	propertyTTL = 5 * time.Minute
	searchTTL   = 60 * time.Second
	versionKey  = "catalog:version"
)

type Cache struct {
	rdb *redis.Client
}

func New(rdb *redis.Client) *Cache { return &Cache{rdb: rdb} }

func propertyKey(id string) string { return "property:" + id }

// GetProperty возвращает объект из кэша; ok=false при промахе.
func (c *Cache) GetProperty(ctx context.Context, id string) (*domain.Property, bool) {
	b, err := c.rdb.Get(ctx, propertyKey(id)).Bytes()
	if err != nil {
		return nil, false
	}
	var p domain.Property
	if json.Unmarshal(b, &p) != nil {
		return nil, false
	}
	return &p, true
}

func (c *Cache) SetProperty(ctx context.Context, p *domain.Property) {
	if b, err := json.Marshal(p); err == nil {
		c.rdb.Set(ctx, propertyKey(p.ID), b, propertyTTL)
	}
}

// SearchResult — закэшированная страница поиска.
type SearchResult struct {
	Items []*domain.Property
	Total int32
}

func (c *Cache) searchKey(ctx context.Context, f domain.Filter) string {
	ver, _ := c.rdb.Get(ctx, versionKey).Int64()
	raw, _ := json.Marshal(f)
	sum := sha1.Sum(raw)
	return fmt.Sprintf("search:v%d:%s", ver, hex.EncodeToString(sum[:]))
}

func (c *Cache) GetSearch(ctx context.Context, f domain.Filter) (*SearchResult, bool) {
	b, err := c.rdb.Get(ctx, c.searchKey(ctx, f)).Bytes()
	if err != nil {
		return nil, false
	}
	var res SearchResult
	if json.Unmarshal(b, &res) != nil {
		return nil, false
	}
	return &res, true
}

func (c *Cache) SetSearch(ctx context.Context, f domain.Filter, res *SearchResult) {
	if b, err := json.Marshal(res); err == nil {
		c.rdb.Set(ctx, c.searchKey(ctx, f), b, searchTTL)
	}
}

// Invalidate сбрасывает карточку объекта и все результаты поиска.
func (c *Cache) Invalidate(ctx context.Context, id string) {
	pipe := c.rdb.TxPipeline()
	pipe.Del(ctx, propertyKey(id))
	pipe.Incr(ctx, versionKey)
	_, _ = pipe.Exec(ctx)
}

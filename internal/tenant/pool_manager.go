package tenant

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/singleflight"
)

const (
	maxTenantConns = 5
	idlePoolTTL    = 15 * time.Minute
)

type poolEntry struct {
	pool     *pgxpool.Pool
	lastUsed time.Time
}

// PoolManager owns lazy tenant pools, limits each pool to five connections,
// deduplicates concurrent pool creation, and evicts idle pools.
type PoolManager struct {
	mu           sync.Mutex
	pools        map[string]*poolEntry
	globalBudget int32
	used         int32
	group        singleflight.Group
	idleTTL      time.Duration
}

func NewPoolManager(globalBudget int32) *PoolManager {
	return &PoolManager{pools: make(map[string]*poolEntry), globalBudget: globalBudget, idleTTL: idlePoolTTL}
}

func (m *PoolManager) Get(ctx context.Context, tenantID, databaseURL string) (*pgxpool.Pool, error) {
	m.mu.Lock()
	if e := m.pools[tenantID]; e != nil {
		e.lastUsed = time.Now()
		p := e.pool
		m.mu.Unlock()
		return p, nil
	}
	m.mu.Unlock()
	v, err, _ := m.group.Do(tenantID, func() (any, error) {
		m.mu.Lock()
		if e := m.pools[tenantID]; e != nil {
			e.lastUsed = time.Now()
			p := e.pool
			m.mu.Unlock()
			return p, nil
		}
		if m.globalBudget > 0 && m.used+maxTenantConns > m.globalBudget {
			m.mu.Unlock()
			m.EvictIdle()
			m.mu.Lock()
			if m.used+maxTenantConns > m.globalBudget {
				m.mu.Unlock()
				return nil, fmt.Errorf("tenant connection budget exhausted")
			}
		}
		m.used += maxTenantConns
		m.mu.Unlock()
		cfg, err := pgxpool.ParseConfig(databaseURL)
		if err != nil {
			m.releaseBudget()
			return nil, fmt.Errorf("parse tenant database config: %w", err)
		}
		cfg.MaxConns = maxTenantConns
		cfg.MinConns = 0
		cfg.MaxConnIdleTime = m.idleTTL
		p, err := pgxpool.NewWithConfig(ctx, cfg)
		if err != nil {
			m.releaseBudget()
			return nil, fmt.Errorf("create tenant pool: %w", err)
		}
		m.mu.Lock()
		m.pools[tenantID] = &poolEntry{pool: p, lastUsed: time.Now()}
		m.mu.Unlock()
		return p, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*pgxpool.Pool), nil
}

func (m *PoolManager) releaseBudget() { m.mu.Lock(); m.used -= maxTenantConns; m.mu.Unlock() }

func (m *PoolManager) EvictIdle() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	count := 0
	for id, e := range m.pools {
		if now.Sub(e.lastUsed) >= m.idleTTL {
			e.pool.Close()
			delete(m.pools, id)
			m.used -= maxTenantConns
			count++
		}
	}
	return count
}

func (m *PoolManager) CloseTenant(tenantID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.pools[tenantID]; e != nil {
		e.pool.Close()
		delete(m.pools, tenantID)
		m.used -= maxTenantConns
	}
}

func (m *PoolManager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, e := range m.pools {
		e.pool.Close()
		delete(m.pools, id)
	}
	m.used = 0
}

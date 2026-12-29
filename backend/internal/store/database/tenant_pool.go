// Package database provides dynamic connection pooling across dedicated tenant databases.
// It maintains, manages, and verifies *sql.DB handles dynamically to avoid connection leaks.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"ecom-ventures/backend/internal/platform/models"
	_ "github.com/lib/pq"
)

const (
	defaultTenantMaxOpen = 5
	defaultTenantMaxIdle = 2
	defaultConnMaxIdle   = 5 * time.Minute
)

// TenantPoolManager manages dynamic connection pools mapped by store ID with
// idle eviction to avoid exhausting shared PostgreSQL max_connections.
type TenantPoolManager struct {
	mu           sync.RWMutex
	pools        map[string]*sql.DB
	lastUsed     map[string]time.Time
	maxOpenConns int
	maxIdleConns int
	connLifetime time.Duration
	connMaxIdle  time.Duration
}

// NewTenantPoolManager constructs a thread-safe connection pool manager for tenant databases.
func NewTenantPoolManager(maxOpen, maxIdle int, lifetime time.Duration) *TenantPoolManager {
	if maxOpen <= 0 {
		maxOpen = defaultTenantMaxOpen
	}
	if maxIdle < 0 {
		maxIdle = defaultTenantMaxIdle
	}
	if maxIdle > maxOpen {
		maxIdle = maxOpen
	}
	return &TenantPoolManager{
		pools:        make(map[string]*sql.DB),
		lastUsed:     make(map[string]time.Time),
		maxOpenConns: maxOpen,
		maxIdleConns: maxIdle,
		connLifetime: lifetime,
		connMaxIdle:  defaultConnMaxIdle,
	}
}

// GetOrOpen acquires an existing active connection pool for a store or opens a new one dynamically.
// It avoids per-request PingContext calls on the hot path; database/sql validates and recycles stale connections.
func (m *TenantPoolManager) GetOrOpen(ctx context.Context, store *models.Store, decryptedPassword string) (*sql.DB, error) {
	if store == nil || store.ID == "" {
		return nil, fmt.Errorf("tenant_pool: store record or ID cannot be nil")
	}

	m.mu.RLock()
	existingDB, exists := m.pools[store.ID]
	m.mu.RUnlock()

	if exists {
		m.touch(store.ID)
		return existingDB, nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if existingDB, exists := m.pools[store.ID]; exists {
		m.lastUsed[store.ID] = time.Now().UTC()
		return existingDB, nil
	}

	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		store.DBHost, store.DBPort, store.DBUser, decryptedPassword, store.DBName, store.DBSSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("tenant_pool: failed to open postgres connection for store %s: %w", store.Slug, err)
	}

	db.SetMaxOpenConns(m.maxOpenConns)
	db.SetMaxIdleConns(m.maxIdleConns)
	db.SetConnMaxLifetime(m.connLifetime)
	db.SetConnMaxIdleTime(m.connMaxIdle)

	pingCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("tenant_pool: ping failed for newly opened pool %s (%s): %w", store.Slug, store.DBName, err)
	}

	m.pools[store.ID] = db
	m.lastUsed[store.ID] = time.Now().UTC()
	slog.Default().Info("tenant_pool: established pool",
		slog.String("slug", store.Slug),
		slog.String("store_id", store.ID),
		slog.String("db", store.DBName),
		slog.Int("max_open", m.maxOpenConns),
	)

	return db, nil
}

// GetPool acquires or initializes a connection pool for a tenant given explicit database coordinates.
func (m *TenantPoolManager) GetPool(storeID, host string, port int, dbName, user, password, sslMode string) (*sql.DB, error) {
	if storeID == "" {
		return nil, fmt.Errorf("tenant_pool: storeID cannot be empty")
	}

	m.mu.RLock()
	existingDB, exists := m.pools[storeID]
	m.mu.RUnlock()

	if exists {
		m.touch(storeID)
		return existingDB, nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if existingDB, exists := m.pools[storeID]; exists {
		m.lastUsed[storeID] = time.Now().UTC()
		return existingDB, nil
	}

	if sslMode == "" {
		sslMode = "disable"
	}

	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbName, sslMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("tenant_pool: failed to open postgres connection for store ID %s: %w", storeID, err)
	}

	db.SetMaxOpenConns(m.maxOpenConns)
	db.SetMaxIdleConns(m.maxIdleConns)
	db.SetConnMaxLifetime(m.connLifetime)
	db.SetConnMaxIdleTime(m.connMaxIdle)

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("tenant_pool: ping failed for newly opened pool %s (%s): %w", storeID, dbName, err)
	}

	m.pools[storeID] = db
	m.lastUsed[storeID] = time.Now().UTC()
	return db, nil
}

func (m *TenantPoolManager) touch(storeID string) {
	m.mu.Lock()
	m.lastUsed[storeID] = time.Now().UTC()
	m.mu.Unlock()
}

// EvictIdle closes tenant pools that have not been used within maxIdle and have no in-use connections.
func (m *TenantPoolManager) EvictIdle(maxIdle time.Duration) int {
	if maxIdle <= 0 {
		return 0
	}
	cutoff := time.Now().UTC().Add(-maxIdle)

	m.mu.Lock()
	defer m.mu.Unlock()

	evicted := 0
	for storeID, db := range m.pools {
		last := m.lastUsed[storeID]
		if !last.IsZero() && last.Before(cutoff) && db.Stats().InUse == 0 {
			_ = db.Close()
			delete(m.pools, storeID)
			delete(m.lastUsed, storeID)
			evicted++
		}
	}
	if evicted > 0 {
		slog.Default().Info("tenant_pool: evicted idle pools", slog.Int("count", evicted))
	}
	return evicted
}

// StartEvictionLoop periodically evicts idle tenant pools until ctx is canceled.
func (m *TenantPoolManager) StartEvictionLoop(ctx context.Context, interval, maxIdle time.Duration) {
	if interval <= 0 || maxIdle <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.EvictIdle(maxIdle)
			}
		}
	}()
}

// CloseTenant closes and removes a specific tenant's pool (used during store maintenance or suspension).
func (m *TenantPoolManager) CloseTenant(storeID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	db, exists := m.pools[storeID]
	if !exists {
		return nil
	}

	delete(m.pools, storeID)
	delete(m.lastUsed, storeID)
	slog.Default().Info("tenant_pool: closed pool", slog.String("store_id", storeID))
	return db.Close()
}

// CloseAll terminates all tenant pools cleanly during application graceful shutdown.
func (m *TenantPoolManager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for storeID, db := range m.pools {
		if err := db.Close(); err != nil {
			slog.Default().Warn("tenant_pool: error closing pool",
				slog.String("store_id", storeID),
				slog.String("error", err.Error()),
			)
		}
	}
	m.pools = make(map[string]*sql.DB)
	m.lastUsed = make(map[string]time.Time)
	slog.Default().Info("tenant_pool: all tenant pools closed")
}

// ActivePoolsCount returns the number of active tenant connections held in memory.
func (m *TenantPoolManager) ActivePoolsCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.pools)
}

// PoolStats returns the live connection statistics for an open store pool.
func (m *TenantPoolManager) PoolStats(storeID string) (sql.DBStats, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	db, exists := m.pools[storeID]
	if !exists {
		return sql.DBStats{}, false
	}
	return db.Stats(), true
}

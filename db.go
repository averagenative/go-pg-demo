package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

func NewDB(ctx context.Context, dbURL string) (*DB, error) {
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return nil, fmt.Errorf("parse db url: %w", err)
	}

	// Sensible defaults for a demo; tune as needed.
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.HealthCheckPeriod = 30 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("pgxpool new: %w", err)
	}

	// Force a real connection now (don't leave this to first request).
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db ping: %w", err)
	}

	db := &DB{Pool: pool}

	// Create a trivial table for the demo.
	if err := db.ensureSchema(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return db, nil
}

func (d *DB) Close() { d.Pool.Close() }

func (d *DB) ensureSchema(ctx context.Context) error {
	ddl := `
CREATE TABLE IF NOT EXISTS hits (
  id          BIGSERIAL PRIMARY KEY,
  ts          TIMESTAMPTZ NOT NULL DEFAULT now(),
  path        TEXT NOT NULL,
  user_agent  TEXT NOT NULL
);`
	_, err := d.Pool.Exec(ctx, ddl)
	if err != nil {
		return fmt.Errorf("ensure schema: %w", err)
	}
	return nil
}

func (d *DB) InsertHit(ctx context.Context, path, ua string) (int64, error) {
	var id int64
	err := d.Pool.QueryRow(ctx,
		`INSERT INTO hits(path, user_agent) VALUES ($1, $2) RETURNING id`,
		path, ua,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert hit: %w", err)
	}
	return id, nil
}

func (d *DB) CountHits(ctx context.Context) (int64, error) {
	var n int64
	if err := d.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM hits`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count hits: %w", err)
	}
	return n, nil
}


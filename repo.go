package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Repository struct {
	pg  *pgxpool.Pool
	rdb *redis.Client
	ttl time.Duration
}

func NewRepositoryFromEnv(ctx context.Context) (*Repository, error) {
	dbURL := "postgres://postgres:password@localhost:5432/postgres?sslmode=disable"
	redisAddr := "localhost:6379"
	ttl := 24 * time.Hour

	pgpool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, err
	}

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	if err := pgpool.Ping(ctx); err != nil {
		pgpool.Close()
		return nil, err
	}
	if err := rdb.Ping(ctx).Err(); err != nil {
		pgpool.Close()
		return nil, err
	}

	return &Repository{pg: pgpool, rdb: rdb, ttl: ttl}, nil
}

func (r *Repository) Close(ctx context.Context) {
	if r.pg != nil {
		r.pg.Close()
	}
	if r.rdb != nil {
		_ = r.rdb.Close()
	}
}

var ErrNotFound = errors.New("not found")
var ErrCacheMiss = errors.New("cache miss")
var ErrShortCodeCollision = errors.New("short code collision")
var ErrLongURLExists = errors.New("long url exists")

func (r *Repository) CacheGet(ctx context.Context, code string) (string, error) {
	val, err := r.rdb.Get(ctx, "short:"+code).Result()
	if err == redis.Nil {
		return "", ErrCacheMiss
	}
	if err != nil {
		return "", err
	}
	_ = r.rdb.Expire(ctx, "short:"+code, r.ttl).Err()
	return val, nil
}

func (r *Repository) CacheSet(ctx context.Context, code, longURL string) error {
	return r.rdb.Set(ctx, "short:"+code, longURL, r.ttl).Err()
}

func (r *Repository) GetByCode(ctx context.Context, code string) (*URLMapping, error) {
	row := r.pg.QueryRow(ctx, "SELECT id, short_code, long_url, click_count, created_at FROM url_mappings WHERE short_code=$1", code)
	var m URLMapping
	if err := row.Scan(&m.ID, &m.ShortCode, &m.LongURL, &m.Clicks, &m.CreatedAt); err != nil {
		return nil, ErrNotFound
	}
	return &m, nil
}

func (r *Repository) GetByLongURL(ctx context.Context, longURL string) (*URLMapping, error) {
	row := r.pg.QueryRow(ctx, "SELECT id, short_code, long_url, click_count, created_at FROM url_mappings WHERE long_url=$1", longURL)
	var m URLMapping
	if err := row.Scan(&m.ID, &m.ShortCode, &m.LongURL, &m.Clicks, &m.CreatedAt); err != nil {
		return nil, ErrNotFound
	}
	return &m, nil
}

func (r *Repository) IncrementClicks(ctx context.Context, code string) error {
	_, err := r.pg.Exec(ctx, "UPDATE url_mappings SET click_count = click_count + 1 WHERE short_code=$1", code)
	return err
}

func (r *Repository) InsertMapping(ctx context.Context, code, longURL string) (*URLMapping, error) {
	tag, err := r.pg.Exec(ctx, `INSERT INTO url_mappings (short_code, long_url) VALUES ($1, $2) ON CONFLICT DO NOTHING`, code, longURL)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 1 {
		return r.GetByCode(ctx, code)
	}
	if existing, err := r.GetByLongURL(ctx, longURL); err == nil {
		return existing, ErrLongURLExists
	}
	if existing, err := r.GetByCode(ctx, code); err == nil {
		if existing.LongURL != longURL {
			return nil, ErrShortCodeCollision
		}
		return existing, nil
	}
	return nil, errors.New("insert failed")
}

func generateHashCode(longURL string, length int, salt string) string {
	h := sha256.Sum256([]byte(longURL + salt))
	var v uint64
	for i := 0; i < 8; i++ {
		v = (v << 8) | uint64(h[i])
	}
	return base62Encode(v)[:length]
}

var base62Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func base62Encode(v uint64) string {
	if v == 0 {
		return "0"
	}
	out := ""
	for v > 0 {
		out = string(base62Chars[v%62]) + out
		v /= 62
	}
	return out
}

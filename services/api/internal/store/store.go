package store

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

type Store struct {
	mysql *sql.DB
	redis *redis.Client
}

func New(mysqlDSN string, redisAddr string, redisPassword string, redisDB int) (*Store, error) {
	mysqlDB, err := sql.Open("mysql", mysqlDSN)
	if err != nil {
		return nil, err
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})

	return &Store{
		mysql: mysqlDB,
		redis: redisClient,
	}, nil
}

func (s *Store) Close() error {
	if s == nil {
		return nil
	}

	if s.redis != nil {
		if err := s.redis.Close(); err != nil {
			return err
		}
	}

	if s.mysql != nil {
		return s.mysql.Close()
	}

	return nil
}

func (s *Store) CheckMySQL(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return s.mysql.PingContext(ctx)
}

func (s *Store) CheckRedis(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return s.redis.Ping(ctx).Err()
}

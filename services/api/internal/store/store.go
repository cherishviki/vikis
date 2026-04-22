package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

//go:embed schema.sql
var schemaFS embed.FS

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

	store := &Store{
		mysql: mysqlDB,
		redis: redisClient,
	}

	if err := store.ensureSchema(context.Background()); err != nil {
		return nil, err
	}

	return store, nil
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

func (s *Store) CreateUser(ctx context.Context, name string, email string, passwordHash string) (UserRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.mysql.ExecContext(
		ctx,
		`INSERT INTO users (name, email, password_hash) VALUES (?, ?, ?)`,
		name,
		email,
		passwordHash,
	)
	if err != nil {
		if isDuplicateEntry(err) {
			return UserRecord{}, ErrDuplicateEmail
		}
		return UserRecord{}, err
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return UserRecord{}, err
	}

	return s.FindUserByID(ctx, userID)
}

func (s *Store) FindUserByEmail(ctx context.Context, email string) (UserRecord, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	const query = `
SELECT id, name, email, password_hash, created_at
FROM users
WHERE email = ?
LIMIT 1`

	var user UserRecord
	var passwordHash string
	err := s.mysql.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&passwordHash,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UserRecord{}, "", ErrUserNotFound
		}
		return UserRecord{}, "", err
	}

	return user, passwordHash, nil
}

func (s *Store) FindUserByID(ctx context.Context, id int64) (UserRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	const query = `
SELECT id, name, email, created_at
FROM users
WHERE id = ?
LIMIT 1`

	var user UserRecord
	err := s.mysql.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UserRecord{}, ErrUserNotFound
		}
		return UserRecord{}, err
	}

	return user, nil
}

func (s *Store) SaveSession(ctx context.Context, token string, userID int64, ttl time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	return s.redis.Set(ctx, sessionKey(token), strconv.FormatInt(userID, 10), ttl).Err()
}

func (s *Store) FindSessionUserID(ctx context.Context, token string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	value, err := s.redis.Get(ctx, sessionKey(token)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, ErrSessionNotFound
		}
		return 0, err
	}

	userID, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, err
	}

	return userID, nil
}

func (s *Store) ensureSchema(ctx context.Context) error {
	if err := s.CheckMySQL(ctx); err != nil {
		return fmt.Errorf("ping mysql: %w", err)
	}

	schema, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return err
	}

	if _, err := s.mysql.ExecContext(ctx, string(schema)); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}

	return nil
}

func sessionKey(token string) string {
	return "session:" + token
}

func isDuplicateEntry(err error) bool {
	return strings.Contains(err.Error(), "Duplicate entry")
}

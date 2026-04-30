package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"

	"vikings/services/api/internal/model"
)

//go:embed schema.sql
var schemaFS embed.FS

type Store struct {
	mysql *sql.DB
	redis *redis.Client
}

var ErrSessionNotFound = errors.New("session not found")

type UserRecord struct {
	ID             int64
	Email          string
	PasswordHash   string
	Nickname       string
	PreferenceMode string
	IsAdmin        bool
	CreatedAt      time.Time
}

type UserQuoteRecord struct {
	ID         int64
	UserID     int64
	Content    string
	Visibility string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type SystemQuoteRecord struct {
	ID        int64
	Content   string
	Category  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type FavoriteRef struct {
	QuoteSource string
	QuoteID     int64
}

type CommentRecord struct {
	ID               int64     `json:"id"`
	UserID           int64     `json:"userId"`
	Nickname         string    `json:"nickname"`
	QuoteSource      string    `json:"quoteSource"`
	QuoteID          int64     `json:"quoteId"`
	Text             *string   `json:"text,omitempty"`
	VoiceURL         *string   `json:"voiceUrl,omitempty"`
	VoiceDurationSec *int      `json:"voiceDurationSec,omitempty"`
	VoiceSizeBytes   *int64    `json:"voiceSizeBytes,omitempty"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
	Liked            bool      `json:"liked"`
	LikeCount        int64     `json:"likeCount"`
}

type InteractionSummary struct {
	Liked         bool
	Favorited     bool
	LikeCount     int64
	FavoriteCount int64
	CommentCount  int64
}

type ReportRecord struct {
	ReporterID   int64
	TargetType   string
	TargetSource string
	TargetID     int64
	Reason       string
	Status       string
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

func (s *Store) Redis() *redis.Client {
	return s.redis
}

func (s *Store) CreateUser(ctx context.Context, email string, passwordHash string, nickname string) (model.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	count, err := s.CountUsers(ctx)
	if err != nil {
		return model.User{}, err
	}
	isAdmin := count == 0
	now := time.Now()
	columns, err := s.columnsForTable(ctx, "users")
	if err != nil {
		return model.User{}, err
	}

	query := `INSERT INTO users (email, password_hash, nickname, preference_mode, is_admin, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`
	args := []any{email, passwordHash, nickname, model.PreferenceMulti, isAdmin, now, now}
	if _, ok := columns["name"]; ok {
		query = `INSERT INTO users (email, password_hash, nickname, preference_mode, is_admin, created_at, updated_at, name) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
		args = append(args, nickname)
	}

	result, err := s.mysql.ExecContext(ctx, query, args...)
	if err != nil {
		if isDuplicateEntry(err) {
			return model.User{}, errors.New("email already exists")
		}
		return model.User{}, err
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return model.User{}, err
	}

	return s.FindUserByID(ctx, userID)
}

func (s *Store) CountUsers(ctx context.Context) (int64, error) {
	var count int64
	err := s.mysql.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	return count, err
}

func (s *Store) FindUserWithPasswordByEmail(ctx context.Context, email string) (model.User, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	const query = `
SELECT id, email, password_hash, nickname, preference_mode, is_admin, created_at
FROM users
WHERE email = ?
LIMIT 1`

	var user model.User
	var passwordHash string
	var isAdmin bool
	err := s.mysql.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&passwordHash,
		&user.Nickname,
		&user.PreferenceMode,
		&isAdmin,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, "", errors.New("user not found")
		}
		return model.User{}, "", err
	}
	user.IsAdmin = isAdmin

	return user, passwordHash, nil
}

func (s *Store) FindUserByID(ctx context.Context, id int64) (model.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	const query = `
SELECT id, email, nickname, preference_mode, is_admin, created_at
FROM users
WHERE id = ?
LIMIT 1`

	var user model.User
	var isAdmin bool
	err := s.mysql.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Nickname,
		&user.PreferenceMode,
		&isAdmin,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, errors.New("user not found")
		}
		return model.User{}, err
	}
	user.IsAdmin = isAdmin

	return user, nil
}

func (s *Store) UpdatePreferenceMode(ctx context.Context, userID int64, mode string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err := s.mysql.ExecContext(ctx, `UPDATE users SET preference_mode = ?, updated_at = ? WHERE id = ?`, mode, time.Now(), userID)
	return err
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

func (s *Store) SaveAccessToken(ctx context.Context, token string, userID int64, ttl time.Duration) error {
	return s.SaveSession(ctx, "access:"+token, userID, ttl)
}

func (s *Store) SaveRefreshToken(ctx context.Context, token string, userID int64, ttl time.Duration) error {
	return s.SaveSession(ctx, "refresh:"+token, userID, ttl)
}

func (s *Store) FindUserIDByAccessToken(ctx context.Context, token string) (int64, error) {
	return s.FindSessionUserID(ctx, "access:"+token)
}

func (s *Store) FindUserIDByRefreshToken(ctx context.Context, token string) (int64, error) {
	return s.FindSessionUserID(ctx, "refresh:"+token)
}

func (s *Store) CreateUserQuote(ctx context.Context, userID int64, content string, visibility string) (UserQuoteRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	now := time.Now()
	result, err := s.mysql.ExecContext(ctx, `INSERT INTO user_quotes (user_id, content, visibility, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, userID, content, visibility, now, now)
	if err != nil {
		return UserQuoteRecord{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return UserQuoteRecord{}, err
	}
	return s.GetUserQuoteByID(ctx, id)
}

func (s *Store) CreateSystemQuotes(ctx context.Context, quotes []SystemQuoteRecord) error {
	if len(quotes) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := s.mysql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, quote := range quotes {
		category := quote.Category
		if category == "" {
			category = "general"
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO system_quotes (content, category, created_at, updated_at) VALUES (?, ?, ?, ?)`, quote.Content, category, now, now); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListPublicUserQuotes(ctx context.Context, offset int, limit int) ([]UserQuoteRecord, error) {
	return s.listUserQuotes(ctx, `SELECT id, user_id, content, visibility, created_at, updated_at FROM user_quotes WHERE visibility = ? ORDER BY id DESC LIMIT ? OFFSET ?`, model.VisibilityPublic, limit, offset)
}

func (s *Store) ListSystemQuotes(ctx context.Context, offset int, limit int) ([]SystemQuoteRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := s.mysql.QueryContext(ctx, `SELECT id, content, category, created_at, updated_at FROM system_quotes ORDER BY id DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []SystemQuoteRecord
	for rows.Next() {
		var row SystemQuoteRecord
		if err := rows.Scan(&row.ID, &row.Content, &row.Category, &row.CreatedAt, &row.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (s *Store) ListUserQuotesByUser(ctx context.Context, userID int64, offset int, limit int) ([]UserQuoteRecord, error) {
	return s.listUserQuotes(ctx, `SELECT id, user_id, content, visibility, created_at, updated_at FROM user_quotes WHERE user_id = ? ORDER BY id DESC LIMIT ? OFFSET ?`, userID, limit, offset)
}

func (s *Store) listUserQuotes(ctx context.Context, query string, args ...any) ([]UserQuoteRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := s.mysql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []UserQuoteRecord
	for rows.Next() {
		var row UserQuoteRecord
		if err := rows.Scan(&row.ID, &row.UserID, &row.Content, &row.Visibility, &row.CreatedAt, &row.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (s *Store) GetUserQuoteByID(ctx context.Context, quoteID int64) (UserQuoteRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var row UserQuoteRecord
	err := s.mysql.QueryRowContext(ctx, `SELECT id, user_id, content, visibility, created_at, updated_at FROM user_quotes WHERE id = ? LIMIT 1`, quoteID).Scan(
		&row.ID, &row.UserID, &row.Content, &row.Visibility, &row.CreatedAt, &row.UpdatedAt,
	)
	return row, err
}

func (s *Store) GetSystemQuoteByID(ctx context.Context, quoteID int64) (SystemQuoteRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var row SystemQuoteRecord
	err := s.mysql.QueryRowContext(ctx, `SELECT id, content, category, created_at, updated_at FROM system_quotes WHERE id = ? LIMIT 1`, quoteID).Scan(
		&row.ID, &row.Content, &row.Category, &row.CreatedAt, &row.UpdatedAt,
	)
	return row, err
}

func (s *Store) GetUserQuotesByIDs(ctx context.Context, ids []int64) ([]UserQuoteRecord, error) {
	return s.getUserQuotesByIDs(ctx, ids)
}

func (s *Store) GetSystemQuotesByIDs(ctx context.Context, ids []int64) ([]SystemQuoteRecord, error) {
	if len(ids) == 0 {
		return []SystemQuoteRecord{}, nil
	}
	query, args := buildInQuery(`SELECT id, content, category, created_at, updated_at FROM system_quotes WHERE id IN (?)`, ids)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := s.mysql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []SystemQuoteRecord
	for rows.Next() {
		var row SystemQuoteRecord
		if err := rows.Scan(&row.ID, &row.Content, &row.Category, &row.CreatedAt, &row.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (s *Store) getUserQuotesByIDs(ctx context.Context, ids []int64) ([]UserQuoteRecord, error) {
	if len(ids) == 0 {
		return []UserQuoteRecord{}, nil
	}
	query, args := buildInQuery(`SELECT id, user_id, content, visibility, created_at, updated_at FROM user_quotes WHERE id IN (?)`, ids)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := s.mysql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []UserQuoteRecord
	for rows.Next() {
		var row UserQuoteRecord
		if err := rows.Scan(&row.ID, &row.UserID, &row.Content, &row.Visibility, &row.CreatedAt, &row.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (s *Store) ToggleLike(ctx context.Context, userID int64, source string, quoteID int64) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	exists, err := s.hasInteraction(ctx, "quote_likes", userID, source, quoteID)
	if err != nil {
		return false, err
	}
	if exists {
		_, err = s.mysql.ExecContext(ctx, `DELETE FROM quote_likes WHERE user_id = ? AND quote_source = ? AND quote_id = ?`, userID, source, quoteID)
		return false, err
	}
	_, err = s.mysql.ExecContext(ctx, `INSERT INTO quote_likes (user_id, quote_source, quote_id, created_at) VALUES (?, ?, ?, ?)`, userID, source, quoteID, time.Now())
	return err == nil, err
}

func (s *Store) ToggleFavorite(ctx context.Context, userID int64, source string, quoteID int64) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	exists, err := s.hasInteraction(ctx, "quote_favorites", userID, source, quoteID)
	if err != nil {
		return false, err
	}
	if exists {
		_, err = s.mysql.ExecContext(ctx, `DELETE FROM quote_favorites WHERE user_id = ? AND quote_source = ? AND quote_id = ?`, userID, source, quoteID)
		return false, err
	}
	_, err = s.mysql.ExecContext(ctx, `INSERT INTO quote_favorites (user_id, quote_source, quote_id, created_at) VALUES (?, ?, ?, ?)`, userID, source, quoteID, time.Now())
	return err == nil, err
}

func (s *Store) ListFavoritesByUser(ctx context.Context, userID int64, offset int, limit int) ([]FavoriteRef, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := s.mysql.QueryContext(ctx, `SELECT quote_source, quote_id FROM quote_favorites WHERE user_id = ? ORDER BY id DESC LIMIT ? OFFSET ?`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []FavoriteRef
	for rows.Next() {
		var row FavoriteRef
		if err := rows.Scan(&row.QuoteSource, &row.QuoteID); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (s *Store) CreateComment(ctx context.Context, comment CommentRecord) (CommentRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	now := time.Now()
	result, err := s.mysql.ExecContext(ctx, `INSERT INTO quote_comments (user_id, quote_source, quote_id, text, voice_url, voice_duration_sec, voice_size_bytes, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		comment.UserID, comment.QuoteSource, comment.QuoteID, comment.Text, comment.VoiceURL, comment.VoiceDurationSec, comment.VoiceSizeBytes, now, now)
	if err != nil {
		return CommentRecord{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return CommentRecord{}, err
	}
	comment.ID = id
	comment.CreatedAt = now
	comment.UpdatedAt = now
	comment.LikeCount = 0
	comment.Liked = false
	user, userErr := s.FindUserByID(ctx, comment.UserID)
	if userErr == nil {
		comment.Nickname = user.Nickname
	}
	return comment, nil
}

func (s *Store) GetCommentByID(ctx context.Context, commentID int64) (CommentRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	row := CommentRecord{}
	err := s.mysql.QueryRowContext(ctx, `
SELECT id, user_id, quote_source, quote_id, text, voice_url, voice_duration_sec, voice_size_bytes, created_at, updated_at
FROM quote_comments
WHERE id = ?
LIMIT 1`, commentID).Scan(
		&row.ID,
		&row.UserID,
		&row.QuoteSource,
		&row.QuoteID,
		&row.Text,
		&row.VoiceURL,
		&row.VoiceDurationSec,
		&row.VoiceSizeBytes,
		&row.CreatedAt,
		&row.UpdatedAt,
	)
	if err != nil {
		return CommentRecord{}, err
	}
	user, userErr := s.FindUserByID(ctx, row.UserID)
	if userErr == nil {
		row.Nickname = user.Nickname
	}
	return row, nil
}

func (s *Store) ListComments(ctx context.Context, viewerID int64, source string, quoteID int64, offset int, limit int) ([]CommentRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := s.mysql.QueryContext(ctx, `
SELECT
  c.id,
  c.user_id,
  u.nickname,
  c.quote_source,
  c.quote_id,
  c.text,
  c.voice_url,
  c.voice_duration_sec,
  c.voice_size_bytes,
  c.created_at,
  c.updated_at,
  COUNT(cl.id) AS like_count,
  MAX(CASE WHEN cl.user_id = ? THEN 1 ELSE 0 END) AS liked
FROM quote_comments c
JOIN users u ON u.id = c.user_id
LEFT JOIN comment_likes cl ON cl.comment_id = c.id
WHERE c.quote_source = ? AND c.quote_id = ?
GROUP BY c.id, c.user_id, u.nickname, c.quote_source, c.quote_id, c.text, c.voice_url, c.voice_duration_sec, c.voice_size_bytes, c.created_at, c.updated_at
ORDER BY like_count DESC, c.updated_at DESC, c.id DESC
LIMIT ? OFFSET ?`, viewerID, source, quoteID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []CommentRecord
	for rows.Next() {
		var row CommentRecord
		var liked int
		if err := rows.Scan(&row.ID, &row.UserID, &row.Nickname, &row.QuoteSource, &row.QuoteID, &row.Text, &row.VoiceURL, &row.VoiceDurationSec, &row.VoiceSizeBytes, &row.CreatedAt, &row.UpdatedAt, &row.LikeCount, &liked); err != nil {
			return nil, err
		}
		row.Liked = liked > 0
		result = append(result, row)
	}
	return result, rows.Err()
}

func (s *Store) ToggleCommentLike(ctx context.Context, userID int64, commentID int64) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var count int
	if err := s.mysql.QueryRowContext(ctx, `SELECT COUNT(*) FROM comment_likes WHERE user_id = ? AND comment_id = ?`, userID, commentID).Scan(&count); err != nil {
		return false, err
	}
	now := time.Now()
	if count > 0 {
		if _, err := s.mysql.ExecContext(ctx, `DELETE FROM comment_likes WHERE user_id = ? AND comment_id = ?`, userID, commentID); err != nil {
			return false, err
		}
		if _, err := s.mysql.ExecContext(ctx, `UPDATE quote_comments SET updated_at = ? WHERE id = ?`, now, commentID); err != nil {
			return false, err
		}
		return false, nil
	}
	if _, err := s.mysql.ExecContext(ctx, `INSERT INTO comment_likes (user_id, comment_id, created_at) VALUES (?, ?, ?)`, userID, commentID, now); err != nil {
		return false, err
	}
	if _, err := s.mysql.ExecContext(ctx, `UPDATE quote_comments SET updated_at = ? WHERE id = ?`, now, commentID); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) GetCommentLikeSummary(ctx context.Context, userID int64, commentID int64) (int64, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var likeCount int64
	if err := s.mysql.QueryRowContext(ctx, `SELECT COUNT(*) FROM comment_likes WHERE comment_id = ?`, commentID).Scan(&likeCount); err != nil {
		return 0, false, err
	}
	liked := false
	if userID != 0 {
		var count int
		if err := s.mysql.QueryRowContext(ctx, `SELECT COUNT(*) FROM comment_likes WHERE user_id = ? AND comment_id = ?`, userID, commentID).Scan(&count); err != nil {
			return 0, false, err
		}
		liked = count > 0
	}
	return likeCount, liked, nil
}

func (s *Store) GetInteractionSummary(ctx context.Context, viewerID int64, source string, quoteID int64) (InteractionSummary, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	summary := InteractionSummary{}
	if err := s.mysql.QueryRowContext(ctx, `SELECT COUNT(*) FROM quote_likes WHERE quote_source = ? AND quote_id = ?`, source, quoteID).Scan(&summary.LikeCount); err != nil {
		return summary, err
	}
	if err := s.mysql.QueryRowContext(ctx, `SELECT COUNT(*) FROM quote_favorites WHERE quote_source = ? AND quote_id = ?`, source, quoteID).Scan(&summary.FavoriteCount); err != nil {
		return summary, err
	}
	if err := s.mysql.QueryRowContext(ctx, `SELECT COUNT(*) FROM quote_comments WHERE quote_source = ? AND quote_id = ?`, source, quoteID).Scan(&summary.CommentCount); err != nil {
		return summary, err
	}
	if viewerID != 0 {
		summary.Liked, _ = s.hasInteraction(ctx, "quote_likes", viewerID, source, quoteID)
		summary.Favorited, _ = s.hasInteraction(ctx, "quote_favorites", viewerID, source, quoteID)
	}
	return summary, nil
}

func (s *Store) hasInteraction(ctx context.Context, table string, userID int64, source string, quoteID int64) (bool, error) {
	var count int
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE user_id = ? AND quote_source = ? AND quote_id = ?`, table)
	if err := s.mysql.QueryRowContext(ctx, query, userID, source, quoteID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Store) ListKeywords(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := s.mysql.QueryContext(ctx, `SELECT keyword FROM moderation_keywords ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var keyword string
		if err := rows.Scan(&keyword); err != nil {
			return nil, err
		}
		result = append(result, keyword)
	}
	return result, rows.Err()
}

func (s *Store) AddKeywords(ctx context.Context, keywords []string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := s.mysql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, keyword := range keywords {
		keyword = strings.TrimSpace(keyword)
		if keyword == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO moderation_keywords (keyword, created_at) VALUES (?, ?)`, keyword, now); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) CreateReport(ctx context.Context, report ReportRecord) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err := s.mysql.ExecContext(ctx, `INSERT INTO reports (reporter_id, target_type, target_source, target_id, reason, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		report.ReporterID, report.TargetType, report.TargetSource, report.TargetID, report.Reason, report.Status, time.Now(), time.Now(),
	)
	return err
}

func (s *Store) ensureSchema(ctx context.Context) error {
	if err := s.CheckMySQL(ctx); err != nil {
		return fmt.Errorf("ping mysql: %w", err)
	}

	if err := s.ensureUserColumns(ctx); err != nil {
		return fmt.Errorf("apply migration: %w", err)
	}

	schema, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return err
	}

	for _, statement := range splitStatements(string(schema)) {
		if _, err := s.mysql.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("apply schema: %w", err)
		}
	}

	return nil
}

func sessionKey(token string) string {
	return "session:" + token
}

func isDuplicateEntry(err error) bool {
	return strings.Contains(err.Error(), "Duplicate entry")
}

func buildInQuery(base string, ids []int64) (string, []any) {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	placeholders := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	return strings.Replace(base, "(?)", "("+strings.Join(placeholders, ",")+")", 1), args
}

func splitStatements(schema string) []string {
	raw := strings.Split(schema, ";")
	statements := make([]string, 0, len(raw))
	for _, statement := range raw {
		trimmed := strings.TrimSpace(statement)
		if trimmed == "" {
			continue
		}
		statements = append(statements, trimmed)
	}
	return statements
}

func migrationStatements() []string {
	return nil
}

func (s *Store) ensureUserColumns(ctx context.Context) error {
	exists, err := s.tableExists(ctx, "users")
	if err != nil || !exists {
		return err
	}

	columns, err := s.columnsForTable(ctx, "users")
	if err != nil {
		return err
	}

	if _, ok := columns["nickname"]; !ok {
		if _, err := s.mysql.ExecContext(ctx, `ALTER TABLE users ADD COLUMN nickname VARCHAR(64) NULL AFTER password_hash`); err != nil {
			return err
		}
	}
	if _, ok := columns["preference_mode"]; !ok {
		if _, err := s.mysql.ExecContext(ctx, `ALTER TABLE users ADD COLUMN preference_mode VARCHAR(16) NOT NULL DEFAULT 'multi' AFTER nickname`); err != nil {
			return err
		}
	}
	if _, ok := columns["is_admin"]; !ok {
		if _, err := s.mysql.ExecContext(ctx, `ALTER TABLE users ADD COLUMN is_admin TINYINT(1) NOT NULL DEFAULT 0 AFTER preference_mode`); err != nil {
			return err
		}
	}
	if _, err := s.mysql.ExecContext(ctx, `UPDATE users SET nickname = COALESCE(NULLIF(nickname, ''), name, CONCAT('user-', id))`); err != nil {
		return err
	}
	if _, err := s.mysql.ExecContext(ctx, `ALTER TABLE users MODIFY COLUMN nickname VARCHAR(64) NOT NULL`); err != nil {
		return err
	}
	return nil
}

func (s *Store) tableExists(ctx context.Context, table string) (bool, error) {
	var count int
	err := s.mysql.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM information_schema.tables
WHERE table_schema = DATABASE() AND table_name = ?`, table).Scan(&count)
	return count > 0, err
}

func (s *Store) columnsForTable(ctx context.Context, table string) (map[string]struct{}, error) {
	rows, err := s.mysql.QueryContext(ctx, `
SELECT column_name
FROM information_schema.columns
WHERE table_schema = DATABASE() AND table_name = ?`, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]struct{})
	for rows.Next() {
		var column string
		if err := rows.Scan(&column); err != nil {
			return nil, err
		}
		result[column] = struct{}{}
	}
	return result, rows.Err()
}

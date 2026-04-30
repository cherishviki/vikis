CREATE TABLE IF NOT EXISTS users (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  email VARCHAR(255) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  nickname VARCHAR(64) NOT NULL,
  preference_mode VARCHAR(16) NOT NULL DEFAULT 'multi',
  is_admin TINYINT(1) NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL
);

CREATE TABLE IF NOT EXISTS user_quotes (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  content TEXT NOT NULL,
  visibility VARCHAR(16) NOT NULL DEFAULT 'public',
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  INDEX idx_user_quotes_user_id (user_id),
  INDEX idx_user_quotes_visibility (visibility)
);

CREATE TABLE IF NOT EXISTS system_quotes (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  content TEXT NOT NULL,
  category VARCHAR(64) NOT NULL DEFAULT 'general',
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL
);

CREATE TABLE IF NOT EXISTS quote_likes (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  quote_source VARCHAR(16) NOT NULL,
  quote_id BIGINT UNSIGNED NOT NULL,
  created_at DATETIME(3) NOT NULL,
  UNIQUE KEY uniq_like (user_id, quote_source, quote_id)
);

CREATE TABLE IF NOT EXISTS quote_favorites (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  quote_source VARCHAR(16) NOT NULL,
  quote_id BIGINT UNSIGNED NOT NULL,
  created_at DATETIME(3) NOT NULL,
  UNIQUE KEY uniq_favorite (user_id, quote_source, quote_id)
);

CREATE TABLE IF NOT EXISTS quote_comments (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  quote_source VARCHAR(16) NOT NULL,
  quote_id BIGINT UNSIGNED NOT NULL,
  text TEXT NULL,
  voice_url VARCHAR(1024) NULL,
  voice_duration_sec INT NULL,
  voice_size_bytes BIGINT NULL,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  INDEX idx_quote_comments_quote (quote_source, quote_id)
);

CREATE TABLE IF NOT EXISTS comment_likes (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  comment_id BIGINT UNSIGNED NOT NULL,
  created_at DATETIME(3) NOT NULL,
  UNIQUE KEY uniq_comment_like (user_id, comment_id),
  INDEX idx_comment_likes_comment_id (comment_id)
);

CREATE TABLE IF NOT EXISTS reports (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  reporter_id BIGINT UNSIGNED NOT NULL,
  target_type VARCHAR(16) NOT NULL,
  target_source VARCHAR(16) NOT NULL,
  target_id BIGINT UNSIGNED NOT NULL,
  reason VARCHAR(512) NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'pending',
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  INDEX idx_reports_reporter_id (reporter_id)
);

CREATE TABLE IF NOT EXISTS moderation_keywords (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  keyword VARCHAR(64) NOT NULL UNIQUE,
  created_at DATETIME(3) NOT NULL
);

package model

import "time"

const (
	PreferenceSingle = "single"
	PreferenceMulti  = "multi"

	QuoteSourceUser   = "user"
	QuoteSourceSystem = "system"

	VisibilityPublic  = "public"
	VisibilityPrivate = "private"
)

type User struct {
	ID             int64     `json:"id"`
	Email          string    `json:"email"`
	Nickname       string    `json:"nickname"`
	PreferenceMode string    `json:"preferenceMode"`
	IsAdmin        bool      `json:"isAdmin"`
	CreatedAt      time.Time `json:"createdAt"`
}

type AuthResult struct {
	AccessToken           string    `json:"accessToken"`
	AccessTokenExpiresAt  time.Time `json:"accessTokenExpiresAt"`
	RefreshToken          string    `json:"refreshToken"`
	RefreshTokenExpiresAt time.Time `json:"refreshTokenExpiresAt"`
	User                  User      `json:"user"`
}

type RefreshResult struct {
	AccessToken          string    `json:"accessToken"`
	AccessTokenExpiresAt time.Time `json:"accessTokenExpiresAt"`
}

type FeedItem struct {
	Source    string    `json:"source"`
	QuoteID   int64     `json:"quoteId"`
	Content   string    `json:"content"`
	Nickname  string    `json:"nickname,omitempty"`
	OwnerID   int64     `json:"ownerId,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type FeedResult struct {
	Items      []FeedItem `json:"items"`
	NextCursor string     `json:"nextCursor"`
}

type VoiceUploadResult struct {
	UploadURL      string `json:"uploadUrl"`
	ObjectKey      string `json:"objectKey"`
	PublicURL      string `json:"publicUrl"`
	MaxSizeBytes   int64  `json:"maxSizeBytes"`
	MaxDurationSec int    `json:"maxDurationSec"`
}

type HealthCheck struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

type HealthResponse struct {
	Status  string                 `json:"status"`
	Service string                 `json:"service"`
	Checks  map[string]HealthCheck `json:"checks"`
}

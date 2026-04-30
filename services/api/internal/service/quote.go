package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"vikings/services/api/internal/model"
	"vikings/services/api/internal/store"
)

const (
	MaxVoiceDurationSec = 30
	MaxVoiceSizeBytes   = 5 * 1024 * 1024
)

var (
	ErrInvalidQuoteSource = errors.New("invalid quote source")
	ErrQuoteNotFound      = errors.New("quote not found")
	ErrQuoteForbidden     = errors.New("quote access forbidden")
	ErrInvalidVisibility  = errors.New("invalid visibility")
	ErrInvalidContent     = errors.New("invalid content")
	ErrInvalidComment     = errors.New("invalid comment payload")
	ErrVoiceTooLong       = errors.New("voice exceeds 30 seconds")
	ErrVoiceTooLarge      = errors.New("voice exceeds 5MB")
)

type QuoteService struct {
	store      *store.Store
	moderation *ModerationService
	appBaseURL string
}

type CreateCommentInput struct {
	UserID           int64
	QuoteSource      string
	QuoteID          int64
	Text             *string
	VoiceURL         *string
	VoiceDurationSec *int
	VoiceSizeBytes   *int64
}

type InteractionResult struct {
	Liked         bool  `json:"liked,omitempty"`
	Favorited     bool  `json:"favorited,omitempty"`
	LikeCount     int64 `json:"likeCount"`
	FavoriteCount int64 `json:"favoriteCount"`
	CommentCount  int64 `json:"commentCount"`
}

type CommentInteractionResult struct {
	Liked     bool  `json:"liked"`
	LikeCount int64 `json:"likeCount"`
}

func NewQuoteService(store *store.Store, moderation *ModerationService, appBaseURL string) *QuoteService {
	return &QuoteService{store: store, moderation: moderation, appBaseURL: strings.TrimRight(appBaseURL, "/")}
}

func (s *QuoteService) CreateQuote(ctx context.Context, userID int64, content string, visibility string) (*store.UserQuoteRecord, error) {
	content = strings.TrimSpace(content)
	if content == "" || len([]rune(content)) > 2000 {
		return nil, ErrInvalidContent
	}
	if visibility == "" {
		visibility = model.VisibilityPublic
	}
	if visibility != model.VisibilityPublic && visibility != model.VisibilityPrivate {
		return nil, ErrInvalidVisibility
	}
	if err := s.moderation.ValidateText(ctx, content); err != nil {
		return nil, err
	}

	record, err := s.store.CreateUserQuote(ctx, userID, content, visibility)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (s *QuoteService) LikeQuote(ctx context.Context, userID int64, source string, quoteID int64) (*InteractionResult, error) {
	if err := s.ensureQuoteAccessible(ctx, userID, source, quoteID); err != nil {
		return nil, err
	}
	liked, err := s.store.ToggleLike(ctx, userID, source, quoteID)
	if err != nil {
		return nil, err
	}
	summary, err := s.store.GetInteractionSummary(ctx, userID, source, quoteID)
	if err != nil {
		return nil, err
	}
	return &InteractionResult{
		Liked:         liked,
		Favorited:     summary.Favorited,
		LikeCount:     summary.LikeCount,
		FavoriteCount: summary.FavoriteCount,
		CommentCount:  summary.CommentCount,
	}, nil
}

func (s *QuoteService) FavoriteQuote(ctx context.Context, userID int64, source string, quoteID int64) (*InteractionResult, error) {
	if err := s.ensureQuoteAccessible(ctx, userID, source, quoteID); err != nil {
		return nil, err
	}
	favorited, err := s.store.ToggleFavorite(ctx, userID, source, quoteID)
	if err != nil {
		return nil, err
	}
	summary, err := s.store.GetInteractionSummary(ctx, userID, source, quoteID)
	if err != nil {
		return nil, err
	}
	return &InteractionResult{
		Liked:         summary.Liked,
		Favorited:     favorited,
		LikeCount:     summary.LikeCount,
		FavoriteCount: summary.FavoriteCount,
		CommentCount:  summary.CommentCount,
	}, nil
}

func (s *QuoteService) CreateComment(ctx context.Context, input CreateCommentInput) (*store.CommentRecord, int64, error) {
	if err := s.ensureQuoteAccessible(ctx, input.UserID, input.QuoteSource, input.QuoteID); err != nil {
		return nil, 0, err
	}

	hasText := input.Text != nil && strings.TrimSpace(*input.Text) != ""
	hasVoice := input.VoiceURL != nil && strings.TrimSpace(*input.VoiceURL) != ""
	if hasText == hasVoice {
		return nil, 0, ErrInvalidComment
	}
	if hasText {
		text := strings.TrimSpace(*input.Text)
		if len([]rune(text)) > 1000 {
			return nil, 0, ErrInvalidComment
		}
		if err := s.moderation.ValidateText(ctx, text); err != nil {
			return nil, 0, err
		}
		input.Text = &text
	}
	if hasVoice {
		if input.VoiceDurationSec == nil || *input.VoiceDurationSec <= 0 || *input.VoiceDurationSec > MaxVoiceDurationSec {
			return nil, 0, ErrVoiceTooLong
		}
		if input.VoiceSizeBytes == nil || *input.VoiceSizeBytes <= 0 || *input.VoiceSizeBytes > MaxVoiceSizeBytes {
			return nil, 0, ErrVoiceTooLarge
		}
	}

	comment, err := s.store.CreateComment(ctx, store.CommentRecord{
		UserID:           input.UserID,
		QuoteSource:      input.QuoteSource,
		QuoteID:          input.QuoteID,
		Text:             input.Text,
		VoiceURL:         input.VoiceURL,
		VoiceDurationSec: input.VoiceDurationSec,
		VoiceSizeBytes:   input.VoiceSizeBytes,
	})
	if err != nil {
		return nil, 0, err
	}
	summary, err := s.store.GetInteractionSummary(ctx, input.UserID, input.QuoteSource, input.QuoteID)
	if err != nil {
		return nil, 0, err
	}
	return &comment, summary.CommentCount, nil
}

func (s *QuoteService) ListComments(ctx context.Context, userID int64, source string, quoteID int64, cursor string, limit int) (*model.CommentListResult, error) {
	if err := s.ensureQuoteAccessible(ctx, userID, source, quoteID); err != nil {
		return nil, err
	}
	offset, err := parseCommentCursor(cursor)
	if err != nil {
		return nil, err
	}
	limit = normalizeCommentLimit(limit)
	comments, err := s.store.ListComments(ctx, userID, source, quoteID, offset, limit)
	if err != nil {
		return nil, err
	}
	result := make([]model.QuoteComment, 0, len(comments))
	for _, comment := range comments {
		result = append(result, model.QuoteComment{
			ID:               comment.ID,
			UserID:           comment.UserID,
			Nickname:         comment.Nickname,
			Text:             comment.Text,
			VoiceURL:         comment.VoiceURL,
			VoiceDurationSec: comment.VoiceDurationSec,
			VoiceSizeBytes:   comment.VoiceSizeBytes,
			CreatedAt:        comment.CreatedAt,
			UpdatedAt:        comment.UpdatedAt,
			Liked:            comment.Liked,
			LikeCount:        comment.LikeCount,
		})
	}
	nextCursor := ""
	if len(comments) == limit {
		nextCursor = fmt.Sprintf("%d", offset+len(comments))
	}
	return &model.CommentListResult{
		Comments:   result,
		NextCursor: nextCursor,
	}, nil
}

func (s *QuoteService) ToggleCommentLike(ctx context.Context, userID int64, commentID int64) (*CommentInteractionResult, error) {
	comment, err := s.store.GetCommentByID(ctx, commentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrQuoteNotFound
		}
		return nil, err
	}
	if err := s.ensureQuoteAccessible(ctx, userID, comment.QuoteSource, comment.QuoteID); err != nil {
		return nil, err
	}
	liked, err := s.store.ToggleCommentLike(ctx, userID, commentID)
	if err != nil {
		return nil, err
	}
	likeCount, _, err := s.store.GetCommentLikeSummary(ctx, userID, commentID)
	if err != nil {
		return nil, err
	}
	return &CommentInteractionResult{
		Liked:     liked,
		LikeCount: likeCount,
	}, nil
}

func (s *QuoteService) IssueVoiceUploadURL(ctx context.Context, userID int64, durationSec int, sizeBytes int64) (*model.VoiceUploadResult, error) {
	if durationSec <= 0 || durationSec > MaxVoiceDurationSec {
		return nil, ErrVoiceTooLong
	}
	if sizeBytes <= 0 || sizeBytes > MaxVoiceSizeBytes {
		return nil, ErrVoiceTooLarge
	}

	objectKey := fmt.Sprintf("voice/%d/%d.webm", userID, time.Now().UnixNano())
	return &model.VoiceUploadResult{
		UploadURL:      fmt.Sprintf("%s/api/v1/uploads/%s", s.appBaseURL, objectKey),
		ObjectKey:      objectKey,
		PublicURL:      fmt.Sprintf("%s/uploads/%s", s.appBaseURL, objectKey),
		MaxSizeBytes:   MaxVoiceSizeBytes,
		MaxDurationSec: MaxVoiceDurationSec,
	}, nil
}

func (s *QuoteService) ensureQuoteAccessible(ctx context.Context, userID int64, source string, quoteID int64) error {
	switch source {
	case model.QuoteSourceUser:
		quote, err := s.store.GetUserQuoteByID(ctx, quoteID)
		if err != nil {
			return ErrQuoteNotFound
		}
		if quote.Visibility == model.VisibilityPrivate && quote.UserID != userID {
			return ErrQuoteForbidden
		}
		return nil
	case model.QuoteSourceSystem:
		if _, err := s.store.GetSystemQuoteByID(ctx, quoteID); err != nil {
			return ErrQuoteNotFound
		}
		return nil
	default:
		return ErrInvalidQuoteSource
	}
}

func normalizeCommentLimit(limit int) int {
	if limit <= 0 {
		return 12
	}
	if limit > 50 {
		return 50
	}
	return limit
}

func parseCommentCursor(cursor string) (int, error) {
	cursor = strings.TrimSpace(cursor)
	if cursor == "" {
		return 0, nil
	}
	var offset int
	_, err := fmt.Sscanf(cursor, "%d", &offset)
	if err != nil || offset < 0 {
		return 0, ErrInvalidComment
	}
	return offset, nil
}

package service

import (
	"context"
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

func (s *QuoteService) LikeQuote(ctx context.Context, userID int64, source string, quoteID int64) error {
	if err := s.ensureQuoteAccessible(ctx, userID, source, quoteID); err != nil {
		return err
	}
	return s.store.AddLike(ctx, userID, source, quoteID)
}

func (s *QuoteService) FavoriteQuote(ctx context.Context, userID int64, source string, quoteID int64) error {
	if err := s.ensureQuoteAccessible(ctx, userID, source, quoteID); err != nil {
		return err
	}
	return s.store.AddFavorite(ctx, userID, source, quoteID)
}

func (s *QuoteService) CreateComment(ctx context.Context, input CreateCommentInput) (*store.CommentRecord, error) {
	if err := s.ensureQuoteAccessible(ctx, input.UserID, input.QuoteSource, input.QuoteID); err != nil {
		return nil, err
	}

	hasText := input.Text != nil && strings.TrimSpace(*input.Text) != ""
	hasVoice := input.VoiceURL != nil && strings.TrimSpace(*input.VoiceURL) != ""
	if hasText == hasVoice {
		return nil, ErrInvalidComment
	}
	if hasText {
		text := strings.TrimSpace(*input.Text)
		if len([]rune(text)) > 1000 {
			return nil, ErrInvalidComment
		}
		if err := s.moderation.ValidateText(ctx, text); err != nil {
			return nil, err
		}
		input.Text = &text
	}
	if hasVoice {
		if input.VoiceDurationSec == nil || *input.VoiceDurationSec <= 0 || *input.VoiceDurationSec > MaxVoiceDurationSec {
			return nil, ErrVoiceTooLong
		}
		if input.VoiceSizeBytes == nil || *input.VoiceSizeBytes <= 0 || *input.VoiceSizeBytes > MaxVoiceSizeBytes {
			return nil, ErrVoiceTooLarge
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
		return nil, err
	}
	return &comment, nil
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

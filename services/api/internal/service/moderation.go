package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"vikings/services/api/internal/store"
)

var (
	ErrSensitiveContent = errors.New("content contains blocked keywords")
	ErrRateLimited      = errors.New("too many reports")
	ErrDuplicateReport  = errors.New("duplicate report")
	ErrInvalidReport    = errors.New("invalid report")
)

type ModerationService struct {
	store *store.Store
}

type ImportSystemQuoteInput struct {
	Content  string `json:"content"`
	Category string `json:"category"`
}

type CreateReportInput struct {
	ReporterID   int64
	TargetType   string
	TargetSource string
	TargetID     int64
	Reason       string
}

func NewModerationService(store *store.Store) *ModerationService {
	return &ModerationService{store: store}
}

func (s *ModerationService) ValidateText(ctx context.Context, text string) error {
	keywords, err := s.store.ListKeywords(ctx)
	if err != nil {
		return err
	}
	trimmed := strings.TrimSpace(strings.ToLower(text))
	for _, keyword := range keywords {
		if keyword != "" && strings.Contains(trimmed, strings.ToLower(keyword)) {
			return ErrSensitiveContent
		}
	}
	return nil
}

func (s *ModerationService) ImportSystemQuotes(ctx context.Context, inputs []ImportSystemQuoteInput) error {
	quotes := make([]store.SystemQuoteRecord, 0, len(inputs))
	for _, item := range inputs {
		content := strings.TrimSpace(item.Content)
		if content == "" {
			continue
		}
		category := strings.TrimSpace(item.Category)
		if category == "" {
			category = "general"
		}
		quotes = append(quotes, store.SystemQuoteRecord{Content: content, Category: category})
	}
	return s.store.CreateSystemQuotes(ctx, quotes)
}

func (s *ModerationService) AddKeywords(ctx context.Context, keywords []string) error {
	return s.store.AddKeywords(ctx, keywords)
}

func (s *ModerationService) CreateReport(ctx context.Context, input CreateReportInput) error {
	input.TargetType = strings.TrimSpace(input.TargetType)
	input.TargetSource = strings.TrimSpace(input.TargetSource)
	input.Reason = strings.TrimSpace(input.Reason)
	if input.ReporterID == 0 || input.TargetType == "" || input.TargetSource == "" || input.TargetID == 0 || input.Reason == "" {
		return ErrInvalidReport
	}

	rateKey := fmt.Sprintf("report:rate:%d:%s", input.ReporterID, time.Now().Format("200601021504"))
	count, err := s.store.Redis().Incr(ctx, rateKey).Result()
	if err != nil {
		return err
	}
	if count == 1 {
		_ = s.store.Redis().Expire(ctx, rateKey, time.Minute).Err()
	}
	if count > 20 {
		return ErrRateLimited
	}

	dedupeKey := fmt.Sprintf("report:dedupe:%d:%s:%s:%d", input.ReporterID, input.TargetType, input.TargetSource, input.TargetID)
	ok, err := s.store.Redis().SetNX(ctx, dedupeKey, "1", 24*time.Hour).Result()
	if err != nil {
		return err
	}
	if !ok {
		return ErrDuplicateReport
	}

	return s.store.CreateReport(ctx, store.ReportRecord{
		ReporterID:   input.ReporterID,
		TargetType:   input.TargetType,
		TargetSource: input.TargetSource,
		TargetID:     input.TargetID,
		Reason:       input.Reason,
		Status:       "pending",
	})
}

func isRedisNil(err error) bool {
	return errors.Is(err, redis.Nil)
}

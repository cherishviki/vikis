package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"

	"vikings/services/api/internal/model"
	"vikings/services/api/internal/store"
)

const (
	defaultFeedLimit = 10
	publicRatioUser  = 0.7
)

var ErrInvalidCursor = errors.New("invalid cursor")

type FeedService struct {
	store *store.Store
}

type publicCursor struct {
	UserOffset   int `json:"uo"`
	SystemOffset int `json:"so"`
}

type privateCursor struct {
	OwnOffset      int `json:"oo"`
	FavoriteOffset int `json:"fo"`
}

func NewFeedService(store *store.Store) *FeedService {
	return &FeedService{store: store}
}

func (s *FeedService) GetPublicFeed(ctx context.Context, viewerID int64, cursor string, limit int) (*model.FeedResult, error) {
	limit = normalizeLimit(limit)
	cur, err := decodePublicCursor(cursor)
	if err != nil {
		return nil, err
	}

	userTarget := int(math.Round(float64(limit) * publicRatioUser))
	if userTarget > limit {
		userTarget = limit
	}
	systemTarget := limit - userTarget

	userQuotes, err := s.store.ListPublicUserQuotes(ctx, cur.UserOffset, userTarget)
	if err != nil {
		return nil, err
	}
	systemQuotes, err := s.store.ListSystemQuotes(ctx, cur.SystemOffset, systemTarget)
	if err != nil {
		return nil, err
	}

	if len(userQuotes) < userTarget {
		more, err := s.store.ListSystemQuotes(ctx, cur.SystemOffset+len(systemQuotes), userTarget-len(userQuotes))
		if err != nil {
			return nil, err
		}
		systemQuotes = append(systemQuotes, more...)
	}
	if len(systemQuotes) < systemTarget {
		more, err := s.store.ListPublicUserQuotes(ctx, cur.UserOffset+len(userQuotes), systemTarget-len(systemQuotes))
		if err != nil {
			return nil, err
		}
		userQuotes = append(userQuotes, more...)
	}

	items, err := s.mixPublicItems(ctx, viewerID, userQuotes, systemQuotes, limit)
	if err != nil {
		return nil, err
	}

	return &model.FeedResult{
		Items: items,
		NextCursor: encodeCursor(publicCursor{
			UserOffset:   cur.UserOffset + len(userQuotes),
			SystemOffset: cur.SystemOffset + len(systemQuotes),
		}),
	}, nil
}

func (s *FeedService) GetPrivateFeed(ctx context.Context, userID int64, cursor string, limit int) (*model.FeedResult, error) {
	limit = normalizeLimit(limit)
	cur, err := decodePrivateCursor(cursor)
	if err != nil {
		return nil, err
	}

	ownTarget := (limit + 1) / 2
	favoriteTarget := limit - ownTarget

	ownQuotes, err := s.store.ListUserQuotesByUser(ctx, userID, cur.OwnOffset, ownTarget)
	if err != nil {
		return nil, err
	}
	favoriteRefs, err := s.store.ListFavoritesByUser(ctx, userID, cur.FavoriteOffset, favoriteTarget)
	if err != nil {
		return nil, err
	}
	user, err := s.store.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	items := make([]model.FeedItem, 0, limit)
	for _, quote := range ownQuotes {
		summary, err := s.store.GetInteractionSummary(ctx, userID, model.QuoteSourceUser, quote.ID)
		if err != nil {
			return nil, err
		}
		items = append(items, model.FeedItem{
			Source:        model.QuoteSourceUser,
			QuoteID:       quote.ID,
			Content:       quote.Content,
			OwnerID:       quote.UserID,
			Nickname:      user.Nickname,
			CreatedAt:     quote.CreatedAt,
			Liked:         summary.Liked,
			Favorited:     summary.Favorited,
			LikeCount:     summary.LikeCount,
			FavoriteCount: summary.FavoriteCount,
			CommentCount:  summary.CommentCount,
		})
	}

	favoriteItems, err := s.favoriteItems(ctx, userID, favoriteRefs)
	if err != nil {
		return nil, err
	}
	items = append(items, favoriteItems...)
	if len(items) > limit {
		items = items[:limit]
	}

	return &model.FeedResult{
		Items: items,
		NextCursor: encodeCursor(privateCursor{
			OwnOffset:      cur.OwnOffset + len(ownQuotes),
			FavoriteOffset: cur.FavoriteOffset + len(favoriteRefs),
		}),
	}, nil
}

func (s *FeedService) mixPublicItems(ctx context.Context, viewerID int64, users []store.UserQuoteRecord, systems []store.SystemQuoteRecord, limit int) ([]model.FeedItem, error) {
	items := make([]model.FeedItem, 0, limit)
	pattern := []string{
		model.QuoteSourceUser, model.QuoteSourceUser, model.QuoteSourceSystem,
		model.QuoteSourceUser, model.QuoteSourceUser, model.QuoteSourceSystem,
		model.QuoteSourceUser, model.QuoteSourceUser, model.QuoteSourceSystem,
		model.QuoteSourceUser,
	}
	userIndex := 0
	systemIndex := 0

	for len(items) < limit && (userIndex < len(users) || systemIndex < len(systems)) {
		want := pattern[len(items)%len(pattern)]
		if want == model.QuoteSourceUser && userIndex < len(users) {
			user, err := s.store.FindUserByID(ctx, users[userIndex].UserID)
			if err != nil {
				return nil, err
			}
			summary, err := s.store.GetInteractionSummary(ctx, viewerID, model.QuoteSourceUser, users[userIndex].ID)
			if err != nil {
				return nil, err
			}
			items = append(items, model.FeedItem{
				Source:        model.QuoteSourceUser,
				QuoteID:       users[userIndex].ID,
				Content:       users[userIndex].Content,
				OwnerID:       users[userIndex].UserID,
				Nickname:      user.Nickname,
				CreatedAt:     users[userIndex].CreatedAt,
				Liked:         summary.Liked,
				Favorited:     summary.Favorited,
				LikeCount:     summary.LikeCount,
				FavoriteCount: summary.FavoriteCount,
				CommentCount:  summary.CommentCount,
			})
			userIndex++
			continue
		}
		if want == model.QuoteSourceSystem && systemIndex < len(systems) {
			summary, err := s.store.GetInteractionSummary(ctx, viewerID, model.QuoteSourceSystem, systems[systemIndex].ID)
			if err != nil {
				return nil, err
			}
			items = append(items, model.FeedItem{
				Source:        model.QuoteSourceSystem,
				QuoteID:       systems[systemIndex].ID,
				Content:       systems[systemIndex].Content,
				CreatedAt:     systems[systemIndex].CreatedAt,
				Liked:         summary.Liked,
				Favorited:     summary.Favorited,
				LikeCount:     summary.LikeCount,
				FavoriteCount: summary.FavoriteCount,
				CommentCount:  summary.CommentCount,
			})
			systemIndex++
			continue
		}
		if userIndex < len(users) {
			user, err := s.store.FindUserByID(ctx, users[userIndex].UserID)
			if err != nil {
				return nil, err
			}
			summary, err := s.store.GetInteractionSummary(ctx, viewerID, model.QuoteSourceUser, users[userIndex].ID)
			if err != nil {
				return nil, err
			}
			items = append(items, model.FeedItem{
				Source:        model.QuoteSourceUser,
				QuoteID:       users[userIndex].ID,
				Content:       users[userIndex].Content,
				OwnerID:       users[userIndex].UserID,
				Nickname:      user.Nickname,
				CreatedAt:     users[userIndex].CreatedAt,
				Liked:         summary.Liked,
				Favorited:     summary.Favorited,
				LikeCount:     summary.LikeCount,
				FavoriteCount: summary.FavoriteCount,
				CommentCount:  summary.CommentCount,
			})
			userIndex++
			continue
		}
		if systemIndex < len(systems) {
			summary, err := s.store.GetInteractionSummary(ctx, viewerID, model.QuoteSourceSystem, systems[systemIndex].ID)
			if err != nil {
				return nil, err
			}
			items = append(items, model.FeedItem{
				Source:        model.QuoteSourceSystem,
				QuoteID:       systems[systemIndex].ID,
				Content:       systems[systemIndex].Content,
				CreatedAt:     systems[systemIndex].CreatedAt,
				Liked:         summary.Liked,
				Favorited:     summary.Favorited,
				LikeCount:     summary.LikeCount,
				FavoriteCount: summary.FavoriteCount,
				CommentCount:  summary.CommentCount,
			})
			systemIndex++
		}
	}

	return items, nil
}

func (s *FeedService) favoriteItems(ctx context.Context, viewerID int64, refs []store.FavoriteRef) ([]model.FeedItem, error) {
	items := make([]model.FeedItem, 0, len(refs))
	userIDs := make([]int64, 0)
	systemIDs := make([]int64, 0)

	for _, ref := range refs {
		if ref.QuoteSource == model.QuoteSourceUser {
			userIDs = append(userIDs, ref.QuoteID)
		} else if ref.QuoteSource == model.QuoteSourceSystem {
			systemIDs = append(systemIDs, ref.QuoteID)
		}
	}

	userQuotes, err := s.store.GetUserQuotesByIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	systemQuotes, err := s.store.GetSystemQuotesByIDs(ctx, systemIDs)
	if err != nil {
		return nil, err
	}
	userMap := make(map[int64]store.UserQuoteRecord, len(userQuotes))
	for _, quote := range userQuotes {
		userMap[quote.ID] = quote
	}
	systemMap := make(map[int64]store.SystemQuoteRecord, len(systemQuotes))
	for _, quote := range systemQuotes {
		systemMap[quote.ID] = quote
	}

	for _, ref := range refs {
		if ref.QuoteSource == model.QuoteSourceUser {
			quote, ok := userMap[ref.QuoteID]
			if !ok {
				continue
			}
			user, err := s.store.FindUserByID(ctx, quote.UserID)
			if err != nil {
				return nil, err
			}
			summary, err := s.store.GetInteractionSummary(ctx, viewerID, model.QuoteSourceUser, quote.ID)
			if err != nil {
				return nil, err
			}
			items = append(items, model.FeedItem{
				Source:        model.QuoteSourceUser,
				QuoteID:       quote.ID,
				Content:       quote.Content,
				OwnerID:       quote.UserID,
				Nickname:      user.Nickname,
				CreatedAt:     quote.CreatedAt,
				Liked:         summary.Liked,
				Favorited:     summary.Favorited,
				LikeCount:     summary.LikeCount,
				FavoriteCount: summary.FavoriteCount,
				CommentCount:  summary.CommentCount,
			})
			continue
		}
		quote, ok := systemMap[ref.QuoteID]
		if !ok {
			continue
		}
		summary, err := s.store.GetInteractionSummary(ctx, viewerID, model.QuoteSourceSystem, quote.ID)
		if err != nil {
			return nil, err
		}
		items = append(items, model.FeedItem{
			Source:        model.QuoteSourceSystem,
			QuoteID:       quote.ID,
			Content:       quote.Content,
			CreatedAt:     quote.CreatedAt,
			Liked:         summary.Liked,
			Favorited:     summary.Favorited,
			LikeCount:     summary.LikeCount,
			FavoriteCount: summary.FavoriteCount,
			CommentCount:  summary.CommentCount,
		})
	}

	return items, nil
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultFeedLimit
	}
	if limit > 30 {
		return 30
	}
	return limit
}

func encodeCursor(value any) string {
	payload, _ := json.Marshal(value)
	return base64.RawURLEncoding.EncodeToString(payload)
}

func decodePublicCursor(cursor string) (publicCursor, error) {
	if cursor == "" {
		return publicCursor{}, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return publicCursor{}, ErrInvalidCursor
	}
	var result publicCursor
	if err := json.Unmarshal(raw, &result); err != nil {
		return publicCursor{}, ErrInvalidCursor
	}
	return result, nil
}

func decodePrivateCursor(cursor string) (privateCursor, error) {
	if cursor == "" {
		return privateCursor{}, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return privateCursor{}, ErrInvalidCursor
	}
	var result privateCursor
	if err := json.Unmarshal(raw, &result); err != nil {
		return privateCursor{}, ErrInvalidCursor
	}
	return result, nil
}

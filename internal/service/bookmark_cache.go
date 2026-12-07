package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/SonDo580/bookmark-manager/internal/model"
	"github.com/SonDo580/bookmark-manager/internal/repository/cache"
	"github.com/rs/zerolog/log"
)

type bookmarkServiceWithCache struct {
	svc   BookmarkService
	cache cache.Cache
}

func NewBookmarkServiceWithCache(svc BookmarkService, cache cache.Cache) BookmarkService {
	return &bookmarkServiceWithCache{
		svc:   svc,
		cache: cache,
	}
}

const (
	getBookmarksCacheGroupFormat = "get_bookmarks_%s" // get_bookmarks_<user_id>
	getBookmarksCacheKeyFormat   = "offset_%d_limit_%d"
	getBookmarksCacheTTL         = 1 * time.Hour
)

type getBookmarksResult struct {
	Bookmarks []*model.Bookmark `json:"bookmarks"`
	Total     int64             `json:"total"`
}

func (s *bookmarkServiceWithCache) GetBookmarks(
	ctx context.Context, userID string, offset, limit int,
) ([]*model.Bookmark, int64, error) {
	cacheGroup := fmt.Sprintf(getBookmarksCacheGroupFormat, userID)
	cacheKey := fmt.Sprintf(getBookmarksCacheKeyFormat, offset, limit)

	cacheData, err := s.cache.Get(ctx, cacheGroup, cacheKey)
	if err == nil && len(cacheData) > 0 {
		var result getBookmarksResult
		unmarshalErr := json.Unmarshal(cacheData, &result)
		if unmarshalErr == nil {
			return result.Bookmarks, result.Total, nil
		}

		log.Warn().Err(unmarshalErr).Msgf(
			"Error unmarshaling cache data for user %s (group=%s, key=%s)",
			userID, cacheGroup, cacheKey)

		delErr := s.cache.DeleteGroup(ctx, cacheGroup)
		if delErr != nil {
			log.Warn().Err(delErr).Msgf(
				"Error deleting corrupted cache group for user %s (group=%s)",
				userID, cacheGroup,
			)
		}
	}

	bookmarks, total, err := s.svc.GetBookmarks(ctx, userID, offset, limit)

	if err == nil {
		result := getBookmarksResult{Bookmarks: bookmarks, Total: total}
		resultBytes, marshalErr := json.Marshal(result)
		if marshalErr != nil {
			log.Warn().Err(marshalErr).Msgf(
				"Error marshaling cache data for user %s (group=%s, key=%s)",
				userID, cacheGroup, cacheKey)
		}

		setErr := s.cache.Set(ctx, cacheGroup, cacheKey, resultBytes, getBookmarksCacheTTL)
		if setErr != nil {
			log.Warn().Err(setErr).Msgf(
				"Error setting cache data for user %s (group=%s)",
				userID, cacheGroup)
		}
	}

	return bookmarks, total, err

}

func (s *bookmarkServiceWithCache) AddBookmark(ctx context.Context, description, url, userID string) (*model.Bookmark, error) {
	bookmark, err := s.svc.AddBookmark(ctx, description, url, userID)
	if err != nil {
		return nil, err
	}

	cacheGroup := fmt.Sprintf(getBookmarksCacheGroupFormat, userID)
	if delErr := s.cache.DeleteGroup(ctx, cacheGroup); delErr != nil {
		log.Warn().Err(delErr).Msgf(
			"Error invalidating cache data for user %s (group=%s)",
			userID, cacheGroup,
		)
	}

	return bookmark, nil
}

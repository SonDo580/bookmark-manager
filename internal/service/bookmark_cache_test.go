package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/SonDo580/bookmark-manager/internal/model"
	repository_mocks "github.com/SonDo580/bookmark-manager/internal/repository/mocks"
	service_mocks "github.com/SonDo580/bookmark-manager/internal/service/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestBookmarkServiceWithCache_GetBookmarks(t *testing.T) {
	t.Parallel()

	const (
		testUserID = "<uuid>"
		testOffset = 10
		testLimit  = 2
		testTotal  = int64(25)
	)

	cacheGroup := fmt.Sprintf(getBookmarksCacheGroupFormat, testUserID)
	cacheKey := fmt.Sprintf(getBookmarksCacheKeyFormat, testOffset, testLimit)

	bookmarks := []*model.Bookmark{
		{URL: "https://example.com/1", UserID: testUserID, Description: "First"},
		{URL: "https://example.com/2", UserID: testUserID, Description: "Second"},
	}

	validPayload, err := json.Marshal(getBookmarksResult{
		Bookmarks: bookmarks,
		Total:     testTotal,
	})
	require.NoError(t, err)

	errCacheMiss := errors.New("cache miss")
	errCacheSet := errors.New("redis set failed")
	errSvcGetBookmarks := errors.New("service get bookmarks failed")

	testCases := []struct {
		name       string
		setupMocks func(
			ctx context.Context,
			mockSvc *service_mocks.BookmarkService,
			mockCache *repository_mocks.Cache,
		)
		expectedBookmarks []*model.Bookmark
		expectedTotal     int64
		expectedErr       error
	}{
		{
			name: "cache hit",
			setupMocks: func(
				ctx context.Context,
				mockSvc *service_mocks.BookmarkService,
				mockCache *repository_mocks.Cache,
			) {
				mockCache.On("Get", ctx, cacheGroup, cacheKey).
					Return(validPayload, nil).Once()
			},
			expectedBookmarks: bookmarks,
			expectedTotal:     testTotal,
			expectedErr:       nil,
		},
		{
			name: "cache miss: fetch from service and set cache",
			setupMocks: func(
				ctx context.Context,
				mockSvc *service_mocks.BookmarkService,
				mockCache *repository_mocks.Cache,
			) {
				mockCache.On("Get", ctx, cacheGroup, cacheKey).
					Return(nil, errCacheMiss).Once()

				mockSvc.On("GetBookmarks", ctx, testUserID, testOffset, testLimit).
					Return(bookmarks, testTotal, nil).Once()

				mockCache.On("Set", ctx, cacheGroup, cacheKey, mock.AnythingOfType("[]uint8"), getBookmarksCacheTTL).
					Return(nil).Once()
			},
			expectedBookmarks: bookmarks,
			expectedTotal:     testTotal,
			expectedErr:       nil,
		},
		{
			name: "corrupted cache: delete group and fall back to service",
			setupMocks: func(
				ctx context.Context,
				mockSvc *service_mocks.BookmarkService,
				mockCache *repository_mocks.Cache,
			) {
				mockCache.On("Get", ctx, cacheGroup, cacheKey).
					Return([]uint8("invalid-json"), nil).Once()

				mockCache.On("DeleteGroup", ctx, cacheGroup).
					Return(nil).Once()

				mockSvc.On("GetBookmarks", ctx, testUserID, testOffset, testLimit).
					Return(bookmarks, testTotal, nil).Once()

				mockCache.On("Set", ctx, cacheGroup, cacheKey, mock.AnythingOfType("[]uint8"), getBookmarksCacheTTL).
					Return(nil).Once()
			},
			expectedBookmarks: bookmarks,
			expectedTotal:     testTotal,
			expectedErr:       nil,
		},
		{
			name: "cache set failure: still return service result",
			setupMocks: func(
				ctx context.Context,
				mockSvc *service_mocks.BookmarkService,
				mockCache *repository_mocks.Cache,
			) {
				mockCache.On("Get", ctx, cacheGroup, cacheKey).
					Return(nil, errCacheMiss).Once()

				mockSvc.On("GetBookmarks", ctx, testUserID, testOffset, testLimit).
					Return(bookmarks, testTotal, nil).Once()

				mockCache.On("Set", ctx, cacheGroup, cacheKey, mock.AnythingOfType("[]uint8"), getBookmarksCacheTTL).
					Return(errCacheSet).Once()
			},
			expectedBookmarks: bookmarks,
			expectedTotal:     testTotal,
			expectedErr:       nil,
		},
		{
			name: "service error",
			setupMocks: func(
				ctx context.Context,
				mockSvc *service_mocks.BookmarkService,
				mockCache *repository_mocks.Cache,
			) {
				mockCache.On("Get", ctx, cacheGroup, cacheKey).
					Return(nil, errCacheMiss).Once()

				mockSvc.On("GetBookmarks", ctx, testUserID, testOffset, testLimit).
					Return(nil, int64(0), errSvcGetBookmarks).Once()
			},
			expectedBookmarks: nil,
			expectedTotal:     0,
			expectedErr:       errSvcGetBookmarks,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			mockSvc := service_mocks.NewBookmarkService(t)
			mockCache := repository_mocks.NewCache(t)
			tc.setupMocks(ctx, mockSvc, mockCache)

			svc := NewBookmarkServiceWithCache(mockSvc, mockCache)
			gotBookmarks, gotTotal, err := svc.GetBookmarks(ctx, testUserID, testOffset, testLimit)

			assert.Equal(t, tc.expectedBookmarks, gotBookmarks)
			assert.Equal(t, tc.expectedTotal, gotTotal)
			assert.ErrorIs(t, err, tc.expectedErr)

			mockSvc.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}

func TestBookmarkServiceWithCache_AddBookmark(t *testing.T) {
	t.Parallel()

	const (
		testDescription = "Go docs"
		testURL         = "https://go.dev/doc"
		testUserID      = "<uuid>"
	)

	cacheGroup := fmt.Sprintf(getBookmarksCacheGroupFormat, testUserID)

	createdBookmark := &model.Bookmark{
		Description: testDescription,
		URL:         testURL,
		UserID:      testUserID,
	}

	errSvcAddBookmark := errors.New("fail to add bookmark")
	errCacheDeleteGroup := errors.New("fail to delete group")

	testCases := []struct {
		name       string
		setupMocks func(
			ctx context.Context,
			mockSvc *service_mocks.BookmarkService,
			mockCache *repository_mocks.Cache,
		)
		expectedBookmark *model.Bookmark
		expectedErr      error
	}{
		{
			name: "success: invalidates cache group",
			setupMocks: func(
				ctx context.Context,
				mockSvc *service_mocks.BookmarkService,
				mockCache *repository_mocks.Cache,
			) {
				mockSvc.On("AddBookmark", ctx, testDescription, testURL, testUserID).
					Return(createdBookmark, nil).Once()

				mockCache.On("DeleteGroup", ctx, cacheGroup).
					Return(nil).Once()
			},
			expectedBookmark: createdBookmark,
			expectedErr:      nil,
		},
		{
			name: "delete group error: still returns created bookmark",
			setupMocks: func(
				ctx context.Context,
				mockSvc *service_mocks.BookmarkService,
				mockCache *repository_mocks.Cache,
			) {
				mockSvc.On("AddBookmark", ctx, testDescription, testURL, testUserID).
					Return(createdBookmark, nil).Once()

				mockCache.On("DeleteGroup", ctx, cacheGroup).
					Return(errCacheDeleteGroup).Once()
			},
			expectedBookmark: createdBookmark,
			expectedErr:      nil,
		},
		{
			name: "service error",
			setupMocks: func(
				ctx context.Context,
				mockSvc *service_mocks.BookmarkService,
				mockCache *repository_mocks.Cache,
			) {
				mockSvc.On("AddBookmark", ctx, testDescription, testURL, testUserID).
					Return(nil, errSvcAddBookmark).Once()
			},
			expectedBookmark: nil,
			expectedErr:      errSvcAddBookmark,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			mockSvc := service_mocks.NewBookmarkService(t)
			mockCache := repository_mocks.NewCache(t)
			tc.setupMocks(ctx, mockSvc, mockCache)

			svc := NewBookmarkServiceWithCache(mockSvc, mockCache)
			gotBookmark, err := svc.AddBookmark(ctx, testDescription, testURL, testUserID)

			assert.Equal(t, tc.expectedBookmark, gotBookmark)
			assert.ErrorIs(t, err, tc.expectedErr)

			mockSvc.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/SonDo580/bookmark-manager/internal/model"
	"github.com/SonDo580/bookmark-manager/internal/repository"
	repository_mocks "github.com/SonDo580/bookmark-manager/internal/repository/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestBookmarkService_AddBookmark(t *testing.T) {
	t.Parallel()

	const (
		testDescription = "Go docs"
		testURL         = "https://go.dev/doc"
		testUserID      = "<uuid>"
	)

	errCreateBookmark := errors.New("fail to create bookmark")

	testCases := []struct {
		name        string
		setupMocks  func(ctx context.Context, mockBookmarkRepo *repository_mocks.BookmarkRepository)
		expectedErr error
	}{
		{
			name: "success",
			setupMocks: func(ctx context.Context, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockBookmarkRepo.
					On("CreateBookmark", ctx, mock.AnythingOfType("*model.Bookmark")).
					Return(nil).
					Once()
			},
			expectedErr: nil,
		},
		{
			name: "fail: duplicate bookmark URL by user",
			setupMocks: func(ctx context.Context, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockBookmarkRepo.
					On("CreateBookmark", ctx, mock.AnythingOfType("*model.Bookmark")).
					Return(repository.ErrDuplicateBookmarkURLByUser).
					Once()
			},
			expectedErr: ErrDuplicateBookmarkURLByUser,
		},
		{
			name: "fail: other repository error",
			setupMocks: func(ctx context.Context, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockBookmarkRepo.
					On("CreateBookmark", ctx, mock.AnythingOfType("*model.Bookmark")).
					Return(errCreateBookmark).
					Once()
			},
			expectedErr: errCreateBookmark,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			mockBookmarkRepo := repository_mocks.NewBookmarkRepository(t)
			tc.setupMocks(ctx, mockBookmarkRepo)

			svc := NewBookmarkService(mockBookmarkRepo)
			bookmark, err := svc.AddBookmark(ctx, testDescription, testURL, testUserID)

			if tc.expectedErr != nil {
				assert.Nil(t, bookmark)
				require.ErrorIs(t, err, tc.expectedErr)
			} else {
				require.NoError(t, err)
				require.NotNil(t, bookmark)
				assert.Equal(t, testDescription, bookmark.Description)
				assert.Equal(t, testURL, bookmark.URL)
				assert.Equal(t, testUserID, bookmark.UserID)
			}

			mockBookmarkRepo.AssertExpectations(t)
		})
	}
}

func TestBookmarkService_GetBookmarks(t *testing.T) {
	t.Parallel()

	const (
		testUserID = "<uuid>"
		testOffset = 10
		testLimit  = 2
		testTotal  = int64(25)
	)

	bookmarks := []*model.Bookmark{
		{URL: "https://example.com/1", UserID: testUserID, Description: "First"},
		{URL: "https://example.com/2", UserID: testUserID, Description: "Second"},
	}

	errGetCount := errors.New("fail to get bookmarks count")
	errGetBookmarks := errors.New("fail to get bookmarks")

	testCases := []struct {
		name              string
		setupMocks        func(ctx context.Context, mockBookmarkRepo *repository_mocks.BookmarkRepository)
		expectedBookmarks []*model.Bookmark
		expectedTotal     int64
		expectedErr       error
	}{
		{
			name: "success",
			setupMocks: func(ctx context.Context, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockBookmarkRepo.
					On("GetBookmarksCount", ctx, testUserID).
					Return(testTotal, nil).
					Once()
				mockBookmarkRepo.
					On("GetBookmarks", ctx, testUserID, testOffset, testLimit).
					Return(bookmarks, nil).
					Once()
			},
			expectedBookmarks: bookmarks,
			expectedTotal:     testTotal,
			expectedErr:       nil,
		},
		{
			name: "fail: get bookmarks count error",
			setupMocks: func(ctx context.Context, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockBookmarkRepo.
					On("GetBookmarksCount", ctx, testUserID).
					Return(int64(0), errGetCount).
					Once()
			},
			expectedBookmarks: nil,
			expectedTotal:     0,
			expectedErr:       errGetCount,
		},
		{
			name: "fail: get bookmarks error",
			setupMocks: func(ctx context.Context, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockBookmarkRepo.
					On("GetBookmarksCount", ctx, testUserID).
					Return(testTotal, nil).
					Once()
				mockBookmarkRepo.
					On("GetBookmarks", ctx, testUserID, testOffset, testLimit).
					Return(nil, errGetBookmarks).
					Once()
			},
			expectedBookmarks: nil,
			expectedTotal:     0,
			expectedErr:       errGetBookmarks,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			mockBookmarkRepo := repository_mocks.NewBookmarkRepository(t)
			tc.setupMocks(ctx, mockBookmarkRepo)

			svc := NewBookmarkService(mockBookmarkRepo)
			bookmarks, total, err := svc.GetBookmarks(ctx, testUserID, testOffset, testLimit)

			assert.Equal(t, tc.expectedBookmarks, bookmarks)
			assert.Equal(t, tc.expectedTotal, total)
			assert.ErrorIs(t, err, tc.expectedErr)

			mockBookmarkRepo.AssertExpectations(t)
		})
	}
}

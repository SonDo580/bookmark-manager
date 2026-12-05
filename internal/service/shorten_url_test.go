package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SonDo580/bookmark-manager/internal/model"
	"github.com/SonDo580/bookmark-manager/internal/repository"
	repository_mocks "github.com/SonDo580/bookmark-manager/internal/repository/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestShortenURL_CreateShortenedLink(t *testing.T) {
	t.Parallel()

	const (
		testURL = "https://facebook.com"
		testExp = 1 * time.Hour
	)

	errStore := errors.New("fail to store")

	testCases := []struct {
		name        string
		setupMocks  func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage)
		expectCode  bool
		expectedErr error
	}{
		{
			name: "success",
			setupMocks: func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage) {
				mockTempLinkRepo.On("StoreURL", ctx, mock.AnythingOfType("string"), testURL, testExp).
					Return(true, nil).Once()
			},
			expectCode:  true,
			expectedErr: nil,
		},
		{
			name: "success: retry on collision",
			setupMocks: func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage) {
				// Collide
				mockTempLinkRepo.On("StoreURL", ctx, mock.AnythingOfType("string"), testURL, testExp).
					Return(false, nil).Once()

				// Retry
				mockTempLinkRepo.On("StoreURL", ctx, mock.AnythingOfType("string"), testURL, testExp).
					Return(true, nil).Once()
			},
			expectCode:  true,
			expectedErr: nil,
		},
		{
			name: "fail: storage error",
			setupMocks: func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage) {
				mockTempLinkRepo.On("StoreURL", ctx, mock.AnythingOfType("string"), testURL, testExp).
					Return(false, errStore).Once()
			},
			expectCode:  false,
			expectedErr: errStore,
		},
		{
			name: "fail: exhaust max retries",
			setupMocks: func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage) {
				mockTempLinkRepo.On("StoreURL", ctx, mock.AnythingOfType("string"), testURL, testExp).
					Return(false, nil).Times(MaxRetries)
			},
			expectCode:  false,
			expectedErr: ErrMaxRetriesExceeded,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			mockTempLinkRepo := repository_mocks.NewURLStorage(t)
			mockBookmarkRepo := repository_mocks.NewBookmarkRepository(t)
			tc.setupMocks(ctx, mockTempLinkRepo)

			svc := NewShortenURL(mockTempLinkRepo, mockBookmarkRepo)

			code, err := svc.CreateShortenedLink(ctx, testURL, testExp)

			if tc.expectCode {
				require.NoError(t, err)
				assert.NotEmpty(t, code)
			} else {
				assert.Empty(t, code)
				require.ErrorIs(t, err, tc.expectedErr)
			}

			mockTempLinkRepo.AssertExpectations(t)
		})
	}
}

func TestShortenURL_GetURLFromCode(t *testing.T) {
	t.Parallel()

	const (
		testURL      = "https://facebook.com"
		testTempCode = "abcd1234"
	)
	testPermanentCode := "hilk1234"

	errGetURL := errors.New("fail to get URL")

	testCases := []struct {
		name        string
		code        string
		setupMocks  func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage, mockBookmarkRepo *repository_mocks.BookmarkRepository)
		expectedURL string
		expectedErr error
	}{
		{
			name: "(temp code) found",
			code: testTempCode,
			setupMocks: func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockTempLinkRepo.On("GetURL", ctx, testTempCode).
					Return(testURL, nil).Once()
			},
			expectedURL: testURL,
			expectedErr: nil,
		},
		{
			name: "(temp code) fail: not found",
			code: testTempCode,
			setupMocks: func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockTempLinkRepo.On("GetURL", ctx, testTempCode).
					Return("", ErrURLNotFound).Once()
			},
			expectedURL: "",
			expectedErr: ErrURLNotFound,
		},
		{
			name: "(temp code) fail: other repository error",
			code: testTempCode,
			setupMocks: func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockTempLinkRepo.On("GetURL", ctx, testTempCode).
					Return("", errGetURL).Once()
			},
			expectedURL: "",
			expectedErr: errGetURL,
		},
		{
			name: "(permanent code) found",
			code: testPermanentCode,
			setupMocks: func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockBookmarkRepo.
					On("GetBookmarkByCode", ctx, testPermanentCode).
					Return(&model.Bookmark{Code: &testPermanentCode, URL: testURL}, nil).
					Once()
			},
			expectedURL: testURL,
		},
		{
			name: "(permanent code) fail: not found",
			code: testPermanentCode,
			setupMocks: func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockBookmarkRepo.
					On("GetBookmarkByCode", mock.Anything, testPermanentCode).
					Return(nil, repository.ErrBookmarkNotFound).
					Once()
			},
			expectedErr: ErrURLNotFound,
		},
		{
			name: "(permanent code) fail: other repository error",
			code: testPermanentCode,
			setupMocks: func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				mockBookmarkRepo.
					On("GetBookmarkByCode", mock.Anything, testPermanentCode).
					Return(nil, errGetURL).
					Once()
			},
			expectedErr: errGetURL,
		},
		{
			name: "fail: invalid code",
			code: "1234abcd", // invalid prefix
			setupMocks: func(ctx context.Context, mockTempLinkRepo *repository_mocks.URLStorage, mockBookmarkRepo *repository_mocks.BookmarkRepository) {
				// Neither repo should be called
			},
			expectedErr: ErrURLNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			mockTempLinkRepo := repository_mocks.NewURLStorage(t)
			mockBookmarkRepo := repository_mocks.NewBookmarkRepository(t)
			tc.setupMocks(ctx, mockTempLinkRepo, mockBookmarkRepo)

			svc := NewShortenURL(mockTempLinkRepo, mockBookmarkRepo)

			url, err := svc.GetURLFromCode(ctx, tc.code)

			assert.Equal(t, tc.expectedURL, url)

			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
			} else {
				assert.NoError(t, err)
			}

			mockTempLinkRepo.AssertExpectations(t)
			mockBookmarkRepo.AssertExpectations(t)
		})
	}
}

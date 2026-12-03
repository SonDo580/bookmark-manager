package service

import (
	"context"
	"errors"
	"testing"
	"time"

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
		setupMocks  func(ctx context.Context, mockRepo *repository_mocks.URLStorage)
		expectCode  bool
		expectedErr error
	}{
		{
			name: "success",
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.URLStorage) {
				mockRepo.On("StoreURL", ctx, mock.AnythingOfType("string"), testURL, testExp).
					Return(true, nil).Once()
			},
			expectCode:  true,
			expectedErr: nil,
		},
		{
			name: "success: retry on collision",
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.URLStorage) {
				// Collide
				mockRepo.On("StoreURL", ctx, mock.AnythingOfType("string"), testURL, testExp).
					Return(false, nil).Once()

				// Retry
				mockRepo.On("StoreURL", ctx, mock.AnythingOfType("string"), testURL, testExp).
					Return(true, nil).Once()
			},
			expectCode:  true,
			expectedErr: nil,
		},
		{
			name: "fail: storage error",
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.URLStorage) {
				mockRepo.On("StoreURL", ctx, mock.AnythingOfType("string"), testURL, testExp).
					Return(false, errStore).Once()
			},
			expectCode:  false,
			expectedErr: errStore,
		},
		{
			name: "fail: exhaust max retries",
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.URLStorage) {
				mockRepo.On("StoreURL", ctx, mock.AnythingOfType("string"), testURL, testExp).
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

			mockRepo := repository_mocks.NewURLStorage(t)
			tc.setupMocks(ctx, mockRepo)

			svc := NewShortenURL(mockRepo)

			code, err := svc.CreateShortenedLink(ctx, testURL, testExp)

			if tc.expectCode {
				require.NoError(t, err)
				assert.NotEmpty(t, code)
			} else {
				assert.Empty(t, code)
				require.ErrorIs(t, err, tc.expectedErr)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestShortenURL_GetURLFromCode(t *testing.T) {
	t.Parallel()

	const (
		testURL  = "https://facebook.com"
		testCode = "abc1234"
	)

	errGetURL := errors.New("fail to get URL")

	testCases := []struct {
		name        string
		code        string
		setupMocks  func(ctx context.Context, mockRepo *repository_mocks.URLStorage)
		expectedURL string
		expectedErr error
	}{
		{
			name: "success",
			code: testCode,
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.URLStorage) {
				mockRepo.On("GetURL", ctx, testCode).
					Return(testURL, nil).Once()
			},
			expectedURL: testURL,
			expectedErr: nil,
		},
		{
			name: "fail: URL not found",
			code: testCode,
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.URLStorage) {
				mockRepo.On("GetURL", ctx, testCode).
					Return("", ErrURLNotFound).Once()
			},
			expectedURL: "",
			expectedErr: ErrURLNotFound,
		},
		{
			name: "fail: other error",
			code: testCode,
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.URLStorage) {
				mockRepo.On("GetURL", ctx, testCode).
					Return("", errGetURL).Once()
			},
			expectedURL: "",
			expectedErr: errGetURL,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			mockRepo := repository_mocks.NewURLStorage(t)
			tc.setupMocks(ctx, mockRepo)

			svc := NewShortenURL(mockRepo)

			url, err := svc.GetURLFromCode(ctx, tc.code)

			assert.Equal(t, tc.expectedURL, url)

			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

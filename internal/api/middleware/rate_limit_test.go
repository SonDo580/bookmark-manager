package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SonDo580/bookmark-manager/internal/constants"
	"github.com/SonDo580/bookmark-manager/internal/dto"
	repository_mocks "github.com/SonDo580/bookmark-manager/internal/repository/mocks"
	"github.com/SonDo580/bookmark-manager/internal/repository/ratelimit"
	"github.com/SonDo580/bookmark-manager/pkg/request"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRateLimitMiddleware_Limit(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	const (
		limit       = 10
		window      = time.Minute
		userID      = "<user-id>"
		expectedKey = "user:" + userID + ":GET:" // c.FullPath() is "" when calling the handler directly without a matched Gin route
	)

	setUserIDInCtxFn := func(c *gin.Context, userID string) {
		request.SetClaimsInCtx(c, jwt.MapClaims{"sub": userID})
	}

	testCases := []struct {
		name           string
		setupCtx       func(c *gin.Context)
		setupMock      func(ctx context.Context, limiter *repository_mocks.RateLimiter)
		expectedStatus int
		expectedErrMsg string
	}{
		{
			name: "allowed",
			setupCtx: func(c *gin.Context) {
				setUserIDInCtxFn(c, userID)
			},
			setupMock: func(ctx context.Context, limiter *repository_mocks.RateLimiter) {
				limiter.On("Allow", ctx, expectedKey, limit, window).
					Return(ratelimit.Decision{Allowed: true}, nil).
					Once()
			},
		},
		{
			name: "exceed rate limit",
			setupCtx: func(c *gin.Context) {
				setUserIDInCtxFn(c, userID)
			},
			setupMock: func(ctx context.Context, limiter *repository_mocks.RateLimiter) {
				limiter.On("Allow", ctx, expectedKey, limit, window).
					Return(ratelimit.Decision{Allowed: false}, nil).
					Once()
			},
			expectedStatus: http.StatusTooManyRequests,
			expectedErrMsg: constants.MsgTooManyRequests,
		},
		{
			name:      "missing user ID fails open",
			setupCtx:  func(c *gin.Context) {},
			setupMock: func(ctx context.Context, limiter *repository_mocks.RateLimiter) {},
		},
		{
			name: "limiter error fails open",
			setupCtx: func(c *gin.Context) {
				setUserIDInCtxFn(c, userID)
			},
			setupMock: func(ctx context.Context, limiter *repository_mocks.RateLimiter) {
				limiter.On("Allow", ctx, expectedKey, limit, window).
					Return(ratelimit.Decision{}, errors.New("redis unavailable")).
					Once()
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockLimiter := repository_mocks.NewRateLimiter(t)

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

			tc.setupCtx(c)
			tc.setupMock(c, mockLimiter)

			mw := NewRateLimitMiddleware(mockLimiter)
			handler := mw.Limit(limit, window)
			handler(c)

			if tc.expectedErrMsg != "" {
				assert.True(t, c.IsAborted())
				assert.Equal(t, tc.expectedStatus, rec.Code)

				var resp dto.ErrorResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, tc.expectedErrMsg, resp.Message)
			} else {
				assert.False(t, c.IsAborted())
			}

			mockLimiter.AssertExpectations(t)
		})
	}
}

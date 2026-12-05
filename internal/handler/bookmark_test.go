package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SonDo580/bookmark-manager/internal/constants"
	"github.com/SonDo580/bookmark-manager/internal/dto"
	"github.com/SonDo580/bookmark-manager/internal/model"
	"github.com/SonDo580/bookmark-manager/internal/service"
	service_mocks "github.com/SonDo580/bookmark-manager/internal/service/mocks"
	"github.com/SonDo580/bookmark-manager/pkg/request"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBookmarkHandler_AddBookmark(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	const (
		testUserID      = "<uuid>"
		testURL         = "https://google.com"
		testDescription = "Google"
	)

	validReqBody := dto.AddBookmarkRequestBody{
		URL:         testURL,
		Description: testDescription,
	}

	expectedBookmark := &model.Bookmark{
		URL:         testURL,
		Description: testDescription,
		UserID:      testUserID,
	}

	errAddBookmark := errors.New("fail to add bookmark")

	setAuthClaims := func(c *gin.Context) {
		request.SetClaimsInCtx(c, jwt.MapClaims{
			"sub": testUserID,
		})
	}

	testCases := []struct {
		name            string
		setupCtx        func(c *gin.Context)
		input           dto.AddBookmarkRequestBody
		setupMocks      func(ctx context.Context, mockSvc *service_mocks.BookmarkService)
		expectedStatus  int
		successResponse *dto.AddBookmarkResponse
		expectedErrMsg  string
	}{
		{
			name:     "success",
			setupCtx: setAuthClaims,
			input:    validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {
				mockSvc.On("AddBookmark", ctx, testDescription, testURL, testUserID).
					Return(expectedBookmark, nil).
					Once()
			},
			expectedStatus: http.StatusCreated,
			successResponse: &dto.AddBookmarkResponse{
				Message: "Create a bookmark successfully!",
				Data:    expectedBookmark,
			},
		},
		{
			name:           "fail: missing claims in context",
			setupCtx:       func(c *gin.Context) {},
			input:          validReqBody,
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {},
			expectedStatus: http.StatusUnauthorized,
			expectedErrMsg: constants.MsgInvalidToken,
		},
		{
			name:     "fail: missing required fields",
			setupCtx: setAuthClaims,
			input:    dto.AddBookmarkRequestBody{},
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name:     "fail: invalid url",
			setupCtx: setAuthClaims,
			input: dto.AddBookmarkRequestBody{
				URL:         "invalid-url",
				Description: testDescription,
			},
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name:     "fail: duplicate bookmark url by user",
			setupCtx: setAuthClaims,
			input:    validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {
				mockSvc.On("AddBookmark", ctx, testDescription, testURL, testUserID).
					Return(nil, service.ErrDuplicateBookmarkURLByUser).
					Once()
			},
			expectedStatus: http.StatusConflict,
			expectedErrMsg: constants.MsgDuplicateBookmarkURLByUser,
		},
		{
			name:     "fail: service error",
			setupCtx: setAuthClaims,
			input:    validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {
				mockSvc.On("AddBookmark", ctx, testDescription, testURL, testUserID).
					Return(nil, errAddBookmark).
					Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedErrMsg: constants.MsgInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			inputBytes, err := json.Marshal(tc.input)
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/v1/bookmarks", bytes.NewBuffer(inputBytes))
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			ginCtx, _ := gin.CreateTestContext(rec)
			ginCtx.Request = req

			tc.setupCtx(ginCtx)

			mockSvc := service_mocks.NewBookmarkService(t)
			tc.setupMocks(ginCtx, mockSvc)

			handler := NewBookmarkHandler(mockSvc)
			handler.AddBookmark(ginCtx)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			if tc.successResponse != nil {
				assert.Empty(t, tc.expectedErrMsg)
				var resp dto.AddBookmarkResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, *tc.successResponse, resp)
			}

			if tc.expectedErrMsg != "" {
				assert.Nil(t, tc.successResponse)
				var resp dto.ErrorResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, tc.expectedErrMsg, resp.Message)
			}

			mockSvc.AssertExpectations(t)
		})
	}
}

func TestBookmarkHandler_GetBookmarks(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	const (
		testUserID = "<uuid>"
		testPage   = 5
		testLimit  = 2
		testOffset = (testPage - 1) * testLimit
		testTotal  = int64(25)
	)
	validQueryStr := fmt.Sprintf("?page=%d&limit=%d", testPage, testLimit)

	expectedBookmarks := []*model.Bookmark{
		{URL: "https://example.com/1", Description: "One", UserID: testUserID},
		{URL: "https://example.com/2", Description: "Two", UserID: testUserID},
	}

	errGetBookmarks := errors.New("fail to get bookmarks")

	setAuthClaims := func(c *gin.Context) {
		request.SetClaimsInCtx(c, jwt.MapClaims{
			"sub": testUserID,
		})
	}

	testCases := []struct {
		name            string
		setupCtx        func(c *gin.Context)
		query           string
		setupMocks      func(ctx context.Context, mockSvc *service_mocks.BookmarkService)
		expectedStatus  int
		successResponse *dto.GetBookmarksResponse
		expectedErrMsg  string
	}{
		{
			name:     "success",
			setupCtx: setAuthClaims,
			query:    validQueryStr,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {
				mockSvc.On("GetBookmarks", ctx, testUserID, testOffset, testLimit).
					Return(expectedBookmarks, testTotal, nil).
					Once()
			},
			expectedStatus: http.StatusOK,
			successResponse: &dto.GetBookmarksResponse{
				Data: expectedBookmarks,
				Pagination: dto.Pagination{
					Page:  testPage,
					Limit: testLimit,
					Total: int(testTotal),
				},
			},
		},
		{
			name:           "fail: missing claims in context",
			setupCtx:       func(c *gin.Context) {},
			query:          validQueryStr,
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {},
			expectedStatus: http.StatusUnauthorized,
			expectedErrMsg: constants.MsgInvalidToken,
		},
		{
			name:           "fail: missing query params",
			setupCtx:       setAuthClaims,
			query:          "",
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name:           "fail: invalid page (below min)",
			setupCtx:       setAuthClaims,
			query:          "?page=0&limit=10",
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name:           "fail: invalid limit (above max)",
			setupCtx:       setAuthClaims,
			query:          "?page=1&limit=101",
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name:     "fail: service error",
			setupCtx: setAuthClaims,
			query:    validQueryStr,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.BookmarkService) {
				mockSvc.On("GetBookmarks", ctx, testUserID, testOffset, testLimit).
					Return(nil, int64(0), errGetBookmarks).
					Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedErrMsg: constants.MsgInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, "/v1/bookmarks"+tc.query, nil)
			rec := httptest.NewRecorder()
			ginCtx, _ := gin.CreateTestContext(rec)
			ginCtx.Request = req

			tc.setupCtx(ginCtx)

			mockSvc := service_mocks.NewBookmarkService(t)
			tc.setupMocks(ginCtx, mockSvc)

			handler := NewBookmarkHandler(mockSvc)
			handler.GetBookmarks(ginCtx)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			if tc.successResponse != nil {
				assert.Empty(t, tc.expectedErrMsg)
				var resp dto.GetBookmarksResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, *tc.successResponse, resp)
			}

			if tc.expectedErrMsg != "" {
				assert.Nil(t, tc.successResponse)
				var resp dto.ErrorResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, tc.expectedErrMsg, resp.Message)
			}

			mockSvc.AssertExpectations(t)
		})
	}
}

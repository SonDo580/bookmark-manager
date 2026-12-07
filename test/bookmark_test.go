package test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SonDo580/bookmark-manager/internal/api"
	"github.com/SonDo580/bookmark-manager/internal/config"
	"github.com/SonDo580/bookmark-manager/internal/constants"
	"github.com/SonDo580/bookmark-manager/internal/dto"
	"github.com/SonDo580/bookmark-manager/internal/model"
	dbPkg "github.com/SonDo580/bookmark-manager/pkg/db"
	jwtutils_mocks "github.com/SonDo580/bookmark-manager/pkg/jwtutils/mocks"
	redisPkg "github.com/SonDo580/bookmark-manager/pkg/redis"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestBookmark_AddBookmark(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	cfg := &config.Config{}

	const (
		correctMethod   = http.MethodPost
		correctEndpoint = "/v1/bookmarks"

		testUserID      = "<user_id>"
		testToken       = "<valid_jwt>"
		testURL         = "https://google.com"
		testDescription = "Google"
	)

	defaultInput := dto.AddBookmarkRequestBody{
		URL:         testURL,
		Description: testDescription,
	}

	newAuthJSONRequest := func(t *testing.T, body any) *http.Request {
		req := newJSONRequest(t, correctMethod, correctEndpoint, body)
		req.Header.Set("Authorization", "Bearer "+testToken)
		return req
	}

	testCases := []struct {
		name             string
		setupDB          func(ctx context.Context, t *testing.T, db *gorm.DB)
		setupMocks       func(mockJWTVal *jwtutils_mocks.JWTValidator)
		setupTestRequest func(t *testing.T) *http.Request
		expectedStatus   int
		expectedErrMsg   string
	}{
		{
			name:    "success",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {},
			setupMocks: func(mockJWTVal *jwtutils_mocks.JWTValidator) {
				mockJWTVal.On("Validate", testToken).
					Return(jwt.MapClaims{"sub": testUserID}, nil).
					Once()
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newAuthJSONRequest(t, defaultInput)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:       "fail: missing token",
			setupDB:    func(ctx context.Context, t *testing.T, db *gorm.DB) {},
			setupMocks: func(mockJWTVal *jwtutils_mocks.JWTValidator) {},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newJSONRequest(t, correctMethod, correctEndpoint, defaultInput)
			},
			expectedStatus: http.StatusUnauthorized,
			expectedErrMsg: constants.MsgLackAuthHeader,
		},
		{
			name:    "fail: invalid request body",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {},
			setupMocks: func(mockJWTVal *jwtutils_mocks.JWTValidator) {
				mockJWTVal.On("Validate", testToken).
					Return(jwt.MapClaims{"sub": testUserID}, nil).
					Once()
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newAuthJSONRequest(t, dto.AddBookmarkRequestBody{})
			},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name: "fail: duplicate bookmark url by user",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {
				// Seed a bookmark with the same URL
				err := db.WithContext(ctx).Create(&model.Bookmark{
					URL:         testURL,
					Description: testDescription,
					UserID:      testUserID,
				}).Error
				require.NoError(t, err)
			},
			setupMocks: func(mockJWTVal *jwtutils_mocks.JWTValidator) {
				mockJWTVal.On("Validate", testToken).
					Return(jwt.MapClaims{"sub": testUserID}, nil).
					Once()
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newAuthJSONRequest(t, defaultInput)
			},
			expectedStatus: http.StatusConflict,
			expectedErrMsg: constants.MsgDuplicateBookmarkURLByUser,
		},
		{
			name: "fail: internal server error",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {
				err := db.WithContext(ctx).Migrator().DropTable(&model.Bookmark{})
				require.NoError(t, err)
			},
			setupMocks: func(mockJWTVal *jwtutils_mocks.JWTValidator) {
				mockJWTVal.On("Validate", testToken).
					Return(jwt.MapClaims{"sub": testUserID}, nil).
					Once()
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newAuthJSONRequest(t, defaultInput)
			},
			expectedStatus: http.StatusInternalServerError,
			expectedErrMsg: constants.MsgInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			_, mockRedisClient := redisPkg.InitMockRedis(t)
			defer mockRedisClient.Close()

			testDB := dbPkg.CreateTestDB(t)
			err := testDB.AutoMigrate(&model.User{}, &model.Bookmark{})
			require.NoError(t, err)
			tc.setupDB(ctx, t, testDB)

			mockJWTGenerator := jwtutils_mocks.NewJWTGenerator(t)
			mockJWTValidator := jwtutils_mocks.NewJWTValidator(t)
			tc.setupMocks(mockJWTValidator)

			testAPIEngine := api.NewEngine(cfg, mockRedisClient, testDB, mockJWTGenerator, mockJWTValidator)

			rec := httptest.NewRecorder()
			req := tc.setupTestRequest(t)
			testAPIEngine.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			switch tc.expectedStatus {
			case http.StatusCreated:
				var resp dto.AddBookmarkResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)
				require.NotNil(t, resp.Data)
				assert.Equal(t, testURL, resp.Data.URL)
				assert.Equal(t, testDescription, resp.Data.Description)
				assert.Equal(t, testUserID, resp.Data.UserID)
			default:
				var resp dto.ErrorResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, tc.expectedErrMsg, resp.Message)
			}

			mockJWTGenerator.AssertExpectations(t)
			mockJWTValidator.AssertExpectations(t)
		})
	}
}

func TestBookmark_GetBookmarks(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	cfg := &config.Config{}

	const (
		correctMethod   = http.MethodGet
		correctEndpoint = "/v1/bookmarks"

		testUserID  = "<user_id>"
		otherUserID = "<other_user_id>"
		testToken   = "<valid_jwt>"
	)

	newAuthGetRequest := func(query string) *http.Request {
		req := httptest.NewRequest(correctMethod, correctEndpoint+query, nil)
		req.Header.Set("Authorization", "Bearer "+testToken)
		return req
	}

	testCases := []struct {
		name             string
		setupDB          func(ctx context.Context, t *testing.T, db *gorm.DB)
		setupMocks       func(mockJWTVal *jwtutils_mocks.JWTValidator)
		setupTestRequest func(t *testing.T) *http.Request
		expectedStatus   int
		expectedErrMsg   string

		expectedDataLen int
		expectedTotal   int
		expectedPage    int
		expectedLimit   int
	}{
		{
			name: "success",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {
				bookmarks := []*model.Bookmark{
					{URL: "https://example.com/1", Description: "One", UserID: testUserID},
					{URL: "https://example.com/2", Description: "Two", UserID: testUserID},
					{URL: "https://example.com/3", Description: "Three", UserID: testUserID},
					{URL: "https://other.com/1", Description: "Other", UserID: otherUserID},
				}
				require.NoError(t, db.WithContext(ctx).Create(&bookmarks).Error)
			},
			setupMocks: func(mockJWTVal *jwtutils_mocks.JWTValidator) {
				mockJWTVal.On("Validate", testToken).
					Return(jwt.MapClaims{"sub": testUserID}, nil).
					Once()
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newAuthGetRequest("?page=1&limit=2")
			},
			expectedStatus:  http.StatusOK,
			expectedDataLen: 2,
			expectedPage:    1,
			expectedLimit:   2,
			expectedTotal:   3,
		},
		{
			name:       "fail: missing token",
			setupDB:    func(ctx context.Context, t *testing.T, db *gorm.DB) {},
			setupMocks: func(mockJWTVal *jwtutils_mocks.JWTValidator) {},
			setupTestRequest: func(t *testing.T) *http.Request {
				return httptest.NewRequest(correctMethod, correctEndpoint+"?page=1&limit=10", nil)
			},
			expectedStatus: http.StatusUnauthorized,
			expectedErrMsg: constants.MsgLackAuthHeader,
		},
		{
			name:    "fail: invalid query params (page < 1)",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {},
			setupMocks: func(mockJWTVal *jwtutils_mocks.JWTValidator) {
				mockJWTVal.On("Validate", testToken).
					Return(jwt.MapClaims{"sub": testUserID}, nil).
					Once()
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newAuthGetRequest("?page=0&limit=10")
			},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name: "fail: internal server error",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {
				err := db.WithContext(ctx).Migrator().DropTable(&model.Bookmark{})
				require.NoError(t, err)
			},
			setupMocks: func(mockJWTVal *jwtutils_mocks.JWTValidator) {
				mockJWTVal.On("Validate", testToken).
					Return(jwt.MapClaims{"sub": testUserID}, nil).
					Once()
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newAuthGetRequest("?page=1&limit=10")
			},
			expectedStatus: http.StatusInternalServerError,
			expectedErrMsg: constants.MsgInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, mockRedisClient := redisPkg.InitMockRedis(t)
			defer mockRedisClient.Close()

			testDB := dbPkg.CreateTestDB(t)
			err := testDB.AutoMigrate(&model.User{}, &model.Bookmark{})
			require.NoError(t, err)

			ctx := t.Context()
			tc.setupDB(ctx, t, testDB)

			mockJWTGenerator := jwtutils_mocks.NewJWTGenerator(t)
			mockJWTValidator := jwtutils_mocks.NewJWTValidator(t)
			tc.setupMocks(mockJWTValidator)

			testAPIEngine := api.NewEngine(cfg, mockRedisClient, testDB, mockJWTGenerator, mockJWTValidator)

			rec := httptest.NewRecorder()
			req := tc.setupTestRequest(t)
			testAPIEngine.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			switch tc.expectedStatus {
			case http.StatusOK:
				var resp dto.GetBookmarksResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)

				assert.Len(t, resp.Data, tc.expectedDataLen)
				assert.Equal(t, tc.expectedTotal, resp.Pagination.Total)
				assert.Equal(t, tc.expectedPage, resp.Pagination.Page)
				assert.Equal(t, tc.expectedLimit, resp.Pagination.Limit)
			default:
				var resp dto.ErrorResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, tc.expectedErrMsg, resp.Message)
			}

			mockJWTGenerator.AssertExpectations(t)
			mockJWTValidator.AssertExpectations(t)
		})
	}
}

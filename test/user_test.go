package test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/SonDo580/bookmark-manager/internal/api"
	"github.com/SonDo580/bookmark-manager/internal/config"
	"github.com/SonDo580/bookmark-manager/internal/constants"
	"github.com/SonDo580/bookmark-manager/internal/dto"
	"github.com/SonDo580/bookmark-manager/internal/model"
	dbPkg "github.com/SonDo580/bookmark-manager/pkg/db"
	jwtutils_mocks "github.com/SonDo580/bookmark-manager/pkg/jwtutils/mocks"
	redisPkg "github.com/SonDo580/bookmark-manager/pkg/redis"
	"github.com/SonDo580/bookmark-manager/pkg/utils"
)

func TestUser_Register(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	cfg := &config.Config{}

	const (
		correctMethod   = http.MethodPost
		correctEndpoint = "/v1/users/register"

		testUsername    = "shadow"
		testEmail       = "shadow@x.com"
		testPassword    = "examplePass"
		testDisplayName = "Shadow"

		otherUsername       = "sonic"
		otherEmail          = "sonic@x.com"
		otherHashedPassword = "$2a$10$<hashed-password>"
	)

	newInput := func(username, email string) dto.RegisterRequest {
		return dto.RegisterRequest{
			Username:    username,
			Email:       email,
			Password:    testPassword,
			DisplayName: testDisplayName,
		}
	}
	newDefaultInput := func() dto.RegisterRequest {
		return newInput(testUsername, testEmail)
	}

	testCases := []struct {
		name             string
		setupDB          func(ctx context.Context, t *testing.T, db *gorm.DB)
		setupTestRequest func(t *testing.T) *http.Request
		expectedStatus   int
		expectedErrMsg   string
	}{
		{
			name:    "success",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newJSONRequest(t, correctMethod, correctEndpoint, newDefaultInput())
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:    "fail: invalid request body (lack required fields)",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newJSONRequest(t, correctMethod, correctEndpoint, dto.RegisterRequest{})
			},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name: "fail: duplicate username",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {
				err := db.WithContext(ctx).Create(&model.User{
					Username:    testUsername, // same as default input
					Email:       otherEmail,
					Password:    otherHashedPassword,
					DisplayName: testDisplayName,
				}).Error
				require.NoError(t, err)
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newJSONRequest(t, correctMethod, correctEndpoint, newDefaultInput())
			},
			expectedStatus: http.StatusConflict,
			expectedErrMsg: constants.MsgUsernameAlreadyExists,
		},
		{
			name: "fail: duplicate email",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {
				err := db.WithContext(ctx).Create(&model.User{
					Username:    otherUsername,
					Email:       testEmail, // same as default input
					Password:    otherHashedPassword,
					DisplayName: testDisplayName,
				}).Error
				require.NoError(t, err)
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newJSONRequest(t, correctMethod, correctEndpoint, newDefaultInput())
			},
			expectedStatus: http.StatusConflict,
			expectedErrMsg: constants.MsgEmailAlreadyExists,
		},
		{
			name: "fail: internal server error",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {
				// Drop the "users" table
				err := db.WithContext(ctx).Migrator().DropTable(&model.User{})
				require.NoError(t, err)
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newJSONRequest(t, correctMethod, correctEndpoint, newDefaultInput())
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
			err := testDB.AutoMigrate(&model.User{})
			require.NoError(t, err)

			ctx := t.Context()
			tc.setupDB(ctx, t, testDB)

			mockJWTGenerator := jwtutils_mocks.NewJWTGenerator(t)
			mockJWTValidator := jwtutils_mocks.NewJWTValidator(t)

			testAPIEngine := api.NewEngine(cfg, mockRedisClient, testDB, mockJWTGenerator, mockJWTValidator)

			rec := httptest.NewRecorder()
			req := tc.setupTestRequest(t)
			testAPIEngine.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			switch tc.expectedStatus {
			case http.StatusCreated:
				var resp dto.RegisterResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)

				assert.NotEmpty(t, resp.Message)
				assert.NotEmpty(t, resp.Data.ID)
				assert.Empty(t, resp.Data.Password)
				assert.Equal(t, testUsername, resp.Data.Username)
				assert.Equal(t, testEmail, resp.Data.Email)
				assert.Equal(t, testDisplayName, resp.Data.DisplayName)
			default:
				var resp dto.ErrorResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)

				assert.Equal(t, tc.expectedErrMsg, resp.Message)
			}
		})
	}
}

func TestUser_Login(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		TokenExp: 24 * time.Hour,
	}

	const (
		correctMethod   = http.MethodPost
		correctEndpoint = "/v1/users/login"

		testUserID      = "<user_id>"
		testUsername    = "shadow"
		testPassword    = "examplePass"
		testDisplayName = "Shadow"
		testEmail       = "shadow@x.com"
		testToken       = "<generated_jwt>"
	)

	hashedPassword, err := utils.HashPassword(testPassword)
	require.NoError(t, err)

	newDefaultInput := func() dto.LoginRequest {
		return dto.LoginRequest{
			Username: testUsername,
			Password: testPassword,
		}
	}

	testCases := []struct {
		name             string
		setupDB          func(ctx context.Context, t *testing.T, db *gorm.DB)
		setupMocks       func(mockJWTGen *jwtutils_mocks.JWTGenerator)
		setupTestRequest func(t *testing.T) *http.Request
		expectedStatus   int
		expectedErrMsg   string
	}{
		{
			name: "success",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {
				err := db.WithContext(ctx).Create(&model.User{
					ID:          testUserID,
					Username:    testUsername,
					Password:    hashedPassword,
					DisplayName: testDisplayName,
					Email:       testEmail,
				}).Error
				require.NoError(t, err)
			},
			setupMocks: func(mockJWTGen *jwtutils_mocks.JWTGenerator) {
				mockJWTGen.On("Generate", mock.AnythingOfType("jwt.MapClaims")).
					Return(testToken, nil).
					Once()
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				return newJSONRequest(t, correctMethod, correctEndpoint, newDefaultInput())
			},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, mockRedisClient := redisPkg.InitMockRedis(t)
			defer mockRedisClient.Close()

			testDB := dbPkg.CreateTestDB(t)
			err := testDB.AutoMigrate(&model.User{})
			require.NoError(t, err)

			ctx := t.Context()
			tc.setupDB(ctx, t, testDB)

			mockJWTGenerator := jwtutils_mocks.NewJWTGenerator(t)
			mockJWTValidator := jwtutils_mocks.NewJWTValidator(t)
			tc.setupMocks(mockJWTGenerator)

			testAPIEngine := api.NewEngine(cfg, mockRedisClient, testDB, mockJWTGenerator, mockJWTValidator)

			rec := httptest.NewRecorder()
			req := tc.setupTestRequest(t)
			testAPIEngine.ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			switch tc.expectedStatus {
			case http.StatusOK:
				var resp dto.LoginResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.NotEmpty(t, resp.Message)
				assert.Equal(t, testToken, resp.Data)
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

func TestUser_GetSelfInfo(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	cfg := &config.Config{}

	const (
		correctMethod   = http.MethodGet
		correctEndpoint = "/v1/self/info"

		testUserID         = "<user_id>"
		testUsername       = "shadow"
		testDisplayName    = "Shadow"
		testEmail          = "shadow@x.com"
		testHashedPassword = "<hashed_password>"
		testToken          = "<valid_jwt>"
	)

	testCases := []struct {
		name             string
		setupDB          func(ctx context.Context, t *testing.T, db *gorm.DB)
		setupMocks       func(mockJWTVal *jwtutils_mocks.JWTValidator)
		setupTestRequest func(t *testing.T) *http.Request
		expectedStatus   int
		expectedErrMsg   string
	}{
		{
			name: "success",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {
				err := db.WithContext(ctx).Create(&model.User{
					ID:          testUserID,
					Username:    testUsername,
					DisplayName: testDisplayName,
					Email:       testEmail,
					Password:    testHashedPassword,
				}).Error
				require.NoError(t, err)
			},
			setupMocks: func(mockJWTVal *jwtutils_mocks.JWTValidator) {
				mockJWTVal.On("Validate", testToken).
					Return(jwt.MapClaims{"sub": testUserID}, nil).
					Once()
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				req := httptest.NewRequest(correctMethod, correctEndpoint, nil)
				req.Header.Set("Authorization", "Bearer "+testToken)
				return req
			},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, mockRedisClient := redisPkg.InitMockRedis(t)
			defer mockRedisClient.Close()

			testDB := dbPkg.CreateTestDB(t)
			err := testDB.AutoMigrate(&model.User{})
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
				var resp dto.GetSelfInfoResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)
				require.NotNil(t, resp.Data)

				assert.Equal(t, testUserID, resp.Data.ID)
				assert.Equal(t, testUsername, resp.Data.Username)
				assert.Equal(t, testEmail, resp.Data.Email)
				assert.Equal(t, testDisplayName, resp.Data.DisplayName)
				assert.Empty(t, resp.Data.Password)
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

func TestUser_EditSelfInfo(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	cfg := &config.Config{}

	const (
		correctMethod   = http.MethodPut
		correctEndpoint = "/v1/self/info"

		testUserID         = "<user_id>"
		testUsername       = "shadow"
		testHashedPassword = "<hashed_password>"
		currentDisplayName = "Shadow"
		currentEmail       = "shadow@x.com"
		newDisplayName     = "Shadow v1"
		newEmail           = "shadow.v1@x.com"
		testToken          = "<valid_jwt>"
	)

	testCases := []struct {
		name             string
		setupDB          func(ctx context.Context, t *testing.T, db *gorm.DB)
		setupMocks       func(mockJWTVal *jwtutils_mocks.JWTValidator)
		setupTestRequest func(t *testing.T) *http.Request
		expectedStatus   int
		expectedErrMsg   string
	}{
		{
			name: "success",
			setupDB: func(ctx context.Context, t *testing.T, db *gorm.DB) {
				err := db.WithContext(ctx).Create(&model.User{
					ID:          testUserID,
					Username:    testUsername,
					DisplayName: currentDisplayName,
					Email:       currentEmail,
					Password:    testHashedPassword,
				}).Error
				require.NoError(t, err)
			},
			setupMocks: func(mockJWTVal *jwtutils_mocks.JWTValidator) {
				mockJWTVal.On("Validate", testToken).
					Return(jwt.MapClaims{"sub": testUserID}, nil).
					Once()
			},
			setupTestRequest: func(t *testing.T) *http.Request {
				payload := dto.EditSelfInfoRequest{
					DisplayName: newDisplayName,
					Email:       newEmail,
				}
				req := newJSONRequest(t, correctMethod, correctEndpoint, payload)
				req.Header.Set("Authorization", "Bearer "+testToken)
				return req
			},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, mockRedisClient := redisPkg.InitMockRedis(t)
			defer mockRedisClient.Close()

			testDB := dbPkg.CreateTestDB(t)
			err := testDB.AutoMigrate(&model.User{})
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
				var resp dto.EditSelfInfoResponse
				err := json.Unmarshal(rec.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.NotEmpty(t, resp.Message)

				var updatedUser model.User
				err = testDB.WithContext(ctx).First(&updatedUser, "id = ?", testUserID).Error
				require.NoError(t, err)
				assert.Equal(t, newDisplayName, updatedUser.DisplayName)
				assert.Equal(t, newEmail, updatedUser.Email)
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

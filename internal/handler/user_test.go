package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestUserHandler_Register(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	const (
		testUsername    = "shadow"
		testEmail       = "shadow@x.com"
		testDisplayName = "Shadow"
		testPassword    = "examplePass"
	)

	validReqBody := dto.RegisterRequest{
		Username:    testUsername,
		Email:       testEmail,
		DisplayName: testDisplayName,
		Password:    testPassword,
	}

	expectedUser := &model.User{
		Username:    testUsername,
		Email:       testEmail,
		DisplayName: testDisplayName,
	}

	testCases := []struct {
		name            string
		input           any
		setupMocks      func(ctx context.Context, mockSvc *service_mocks.UserService)
		expectedStatus  int
		successResponse *dto.RegisterResponse
		expectedErrMsg  string
	}{
		{
			name:  "success",
			input: validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("Register", ctx, validReqBody).
					Return(expectedUser, nil).
					Once()
			},
			expectedStatus: http.StatusCreated,
			successResponse: &dto.RegisterResponse{
				Message: "Register user successfully!",
				Data:    expectedUser,
			},
		},
		{
			name:           "fail: missing required fields",
			input:          dto.RegisterRequest{},
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.UserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name: "fail: password length < 8",
			input: dto.RegisterRequest{
				Username:    testUsername,
				Email:       testEmail,
				DisplayName: testDisplayName,
				Password:    strings.Repeat("a", 7),
			},
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.UserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name: "fail: invalid email",
			input: dto.RegisterRequest{
				Username:    testUsername,
				Email:       "not-an-email",
				DisplayName: testDisplayName,
				Password:    testPassword,
			},
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.UserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		// More invalid input:
		// - invalid JSON.
		// - wrong field types.
		// - other constraint violations.

		{
			name:  "fail: duplicate username",
			input: validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("Register", ctx, validReqBody).
					Return(nil, service.ErrDuplicateUsername).
					Once()
			},
			expectedStatus: http.StatusConflict,
			expectedErrMsg: constants.MsgUsernameAlreadyExists,
		},
		{
			name:  "fail: duplicate email",
			input: validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("Register", ctx, validReqBody).
					Return(nil, service.ErrDuplicateEmail).
					Once()
			},
			expectedStatus: http.StatusConflict,
			expectedErrMsg: constants.MsgEmailAlreadyExists,
		},
		{
			name:  "fail: service error",
			input: validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("Register", ctx, validReqBody).
					Return(nil, errors.New("any")).
					Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedErrMsg: constants.MsgInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var inputBytes []byte
			var err error
			switch input := tc.input.(type) {
			case string:
				inputBytes = []byte(input)
			default:
				inputBytes, err = json.Marshal(input)
				require.NoError(t, err)
			}

			req := httptest.NewRequest(http.MethodPost, "/v1/users/register", bytes.NewBuffer(inputBytes))
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			ginCtx, _ := gin.CreateTestContext(rec)
			ginCtx.Request = req

			mockSvc := service_mocks.NewUserService(t)
			tc.setupMocks(ginCtx, mockSvc)

			handler := NewUserHandler(mockSvc)

			handler.Register(ginCtx)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			if tc.successResponse != nil {
				assert.Equal(t, tc.expectedErrMsg, "")
				var resp dto.RegisterResponse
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

func TestUserHandler_Login(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	const (
		testUsername = "shadow"
		testPassword = "examplePass"
		testToken    = "<generated_jwt>"
	)

	validReqBody := dto.LoginRequest{
		Username: testUsername,
		Password: testPassword,
	}

	errLogin := errors.New("fail to login")

	testCases := []struct {
		name            string
		input           any
		setupMocks      func(ctx context.Context, mockSvc *service_mocks.UserService)
		expectedStatus  int
		successResponse *dto.LoginResponse
		expectedErrMsg  string
	}{
		{
			name:  "success",
			input: validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("Login", ctx, testUsername, testPassword).
					Return(testToken, nil).
					Once()
			},
			expectedStatus: http.StatusOK,
			successResponse: &dto.LoginResponse{
				Message: "Logged in successfully!",
				Data:    testToken,
			},
		},
		{
			name:           "fail: missing required fields",
			input:          dto.LoginRequest{},
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.UserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name: "fail: password length < 8",
			input: dto.LoginRequest{
				Username: testUsername,
				Password: strings.Repeat("a", 7),
			},
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.UserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name:  "fail: wrong credentials",
			input: validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("Login", ctx, testUsername, testPassword).
					Return("", service.ErrWrongCredentials).
					Once()
			},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgWrongCredentials,
		},
		{
			name:  "fail: service error",
			input: validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("Login", ctx, testUsername, testPassword).
					Return("", errLogin).
					Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedErrMsg: constants.MsgInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var inputBytes []byte
			var err error
			switch input := tc.input.(type) {
			case string:
				inputBytes = []byte(input)
			default:
				inputBytes, err = json.Marshal(input)
				require.NoError(t, err)
			}

			req := httptest.NewRequest(http.MethodPost, "/v1/users/login", bytes.NewBuffer(inputBytes))
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			ginCtx, _ := gin.CreateTestContext(rec)
			ginCtx.Request = req

			mockSvc := service_mocks.NewUserService(t)
			tc.setupMocks(ginCtx, mockSvc)

			handler := NewUserHandler(mockSvc)

			handler.Login(ginCtx)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			if tc.successResponse != nil {
				assert.Empty(t, tc.expectedErrMsg)
				var resp dto.LoginResponse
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

func TestUserHandler_GetSelfInfo(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	const testUserID = "<user_id>"

	expectedUser := &model.User{
		ID: testUserID,
	}

	errGetSelfInfo := errors.New("fail to get self info")

	testCases := []struct {
		name            string
		setupCtx        func(c *gin.Context)
		setupMocks      func(ctx context.Context, mockSvc *service_mocks.UserService)
		expectedStatus  int
		successResponse *dto.GetSelfInfoResponse
		expectedErrMsg  string
	}{
		{
			name: "success",
			setupCtx: func(c *gin.Context) {
				request.SetClaimsInCtx(c, jwt.MapClaims{
					"sub": testUserID,
				})
			},
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("GetSelfInfoByID", ctx, testUserID).
					Return(expectedUser, nil).
					Once()
			},
			expectedStatus: http.StatusOK,
			successResponse: &dto.GetSelfInfoResponse{
				Data: expectedUser,
			},
		},
		{
			name:           "fail: missing claims in context",
			setupCtx:       func(c *gin.Context) {},
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.UserService) {},
			expectedStatus: http.StatusUnauthorized,
			expectedErrMsg: constants.MsgInvalidToken,
		},
		{
			name: "fail: missing sub in claims",
			setupCtx: func(c *gin.Context) {
				request.SetClaimsInCtx(c, jwt.MapClaims{})
			},
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.UserService) {},
			expectedStatus: http.StatusUnauthorized,
			expectedErrMsg: constants.MsgInvalidToken,
		},
		{
			name: "fail: user not found",
			setupCtx: func(c *gin.Context) {
				request.SetClaimsInCtx(c, jwt.MapClaims{
					"sub": testUserID,
				})
			},
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("GetSelfInfoByID", ctx, testUserID).
					Return(nil, service.ErrUserNotFound).
					Once()
			},
			expectedStatus: http.StatusUnauthorized,
			expectedErrMsg: constants.MsgUserNotFound,
		},
		{
			name: "fail: service error",
			setupCtx: func(c *gin.Context) {
				request.SetClaimsInCtx(c, jwt.MapClaims{
					"sub": testUserID,
				})
			},
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("GetSelfInfoByID", ctx, testUserID).
					Return(nil, errGetSelfInfo).
					Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedErrMsg: constants.MsgInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, "/v1/self/info", nil)

			rec := httptest.NewRecorder()
			ginCtx, _ := gin.CreateTestContext(rec)
			ginCtx.Request = req

			tc.setupCtx(ginCtx)

			mockSvc := service_mocks.NewUserService(t)
			tc.setupMocks(ginCtx, mockSvc)

			handler := NewUserHandler(mockSvc)

			handler.GetSelfInfo(ginCtx)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			if tc.successResponse != nil {
				assert.Empty(t, tc.expectedErrMsg)
				var resp dto.GetSelfInfoResponse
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

func TestUserHandler_EditSelfInfo(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	const (
		testUserID     = "<user_id>"
		newDisplayName = "Shadow"
		newEmail       = "shadow@x.com"
	)

	validReqBody := dto.EditSelfInfoRequest{
		DisplayName: newDisplayName,
		Email:       newEmail,
	}

	errEditSelfInfo := errors.New("fail to edit self info")

	testCases := []struct {
		name            string
		setupCtx        func(c *gin.Context)
		input           any
		setupMocks      func(ctx context.Context, mockSvc *service_mocks.UserService)
		expectedStatus  int
		successResponse *dto.EditSelfInfoResponse
		expectedErrMsg  string
	}{
		{
			name: "success",
			setupCtx: func(c *gin.Context) {
				request.SetClaimsInCtx(c, jwt.MapClaims{
					"sub": testUserID,
				})
			},
			input: validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("EditSelfInfo", ctx, testUserID, validReqBody).
					Return(true, nil).
					Once()
			},
			expectedStatus: http.StatusOK,
			successResponse: &dto.EditSelfInfoResponse{
				Message: "Updated user information successfully!",
			},
		},
		{
			name:           "fail: missing claims in context",
			setupCtx:       func(c *gin.Context) {},
			input:          validReqBody,
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.UserService) {},
			expectedStatus: http.StatusUnauthorized,
			expectedErrMsg: constants.MsgInvalidToken,
		},
		{
			name: "fail: missing sub in claims",
			setupCtx: func(c *gin.Context) {
				request.SetClaimsInCtx(c, jwt.MapClaims{})
			},
			input:          validReqBody,
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.UserService) {},
			expectedStatus: http.StatusUnauthorized,
			expectedErrMsg: constants.MsgInvalidToken,
		},
		{
			name: "fail: missing required fields",
			setupCtx: func(c *gin.Context) {
				request.SetClaimsInCtx(c, jwt.MapClaims{
					"sub": testUserID,
				})
			},
			input:          dto.EditSelfInfoRequest{},
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.UserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name: "fail: invalid email",
			setupCtx: func(c *gin.Context) {
				request.SetClaimsInCtx(c, jwt.MapClaims{
					"sub": testUserID,
				})
			},
			input: dto.EditSelfInfoRequest{
				DisplayName: newDisplayName,
				Email:       "not-an-email",
			},
			setupMocks:     func(ctx context.Context, mockSvc *service_mocks.UserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedErrMsg: constants.MsgInvalidInput,
		},
		{
			name: "fail: user not found",
			setupCtx: func(c *gin.Context) {
				request.SetClaimsInCtx(c, jwt.MapClaims{
					"sub": testUserID,
				})
			},
			input: validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("EditSelfInfo", ctx, testUserID, validReqBody).
					Return(false, service.ErrUserNotFound).
					Once()
			},
			expectedStatus: http.StatusUnauthorized,
			expectedErrMsg: constants.MsgUserNotFound,
		},
		{
			name: "fail: duplicate email",
			setupCtx: func(c *gin.Context) {
				request.SetClaimsInCtx(c, jwt.MapClaims{
					"sub": testUserID,
				})
			},
			input: validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("EditSelfInfo", ctx, testUserID, validReqBody).
					Return(false, service.ErrDuplicateEmail).
					Once()
			},
			expectedStatus: http.StatusConflict,
			expectedErrMsg: constants.MsgEmailAlreadyExists,
		},
		{
			name: "fail: service error",
			setupCtx: func(c *gin.Context) {
				request.SetClaimsInCtx(c, jwt.MapClaims{
					"sub": testUserID,
				})
			},
			input: validReqBody,
			setupMocks: func(ctx context.Context, mockSvc *service_mocks.UserService) {
				mockSvc.On("EditSelfInfo", ctx, testUserID, validReqBody).
					Return(false, errEditSelfInfo).
					Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedErrMsg: constants.MsgInternalServerError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var inputBytes []byte
			var err error
			switch input := tc.input.(type) {
			case string:
				inputBytes = []byte(input)
			default:
				inputBytes, err = json.Marshal(input)
				require.NoError(t, err)
			}

			req := httptest.NewRequest(http.MethodPut, "/v1/self/info", bytes.NewBuffer(inputBytes))
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()
			ginCtx, _ := gin.CreateTestContext(rec)
			ginCtx.Request = req

			tc.setupCtx(ginCtx)

			mockSvc := service_mocks.NewUserService(t)
			tc.setupMocks(ginCtx, mockSvc)

			handler := NewUserHandler(mockSvc)

			handler.EditSelfInfo(ginCtx)

			assert.Equal(t, tc.expectedStatus, rec.Code)

			if tc.successResponse != nil {
				assert.Empty(t, tc.expectedErrMsg)
				var resp dto.EditSelfInfoResponse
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

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SonDo580/bookmark-manager/internal/config"
	"github.com/SonDo580/bookmark-manager/internal/dto"
	"github.com/SonDo580/bookmark-manager/internal/model"
	"github.com/SonDo580/bookmark-manager/internal/repository"
	repository_mocks "github.com/SonDo580/bookmark-manager/internal/repository/mocks"
	jwtutils_mocks "github.com/SonDo580/bookmark-manager/pkg/jwtutils/mocks"
	"github.com/SonDo580/bookmark-manager/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUserService_Register(t *testing.T) {
	t.Parallel()

	const (
		testUsername    = "shadow"
		testEmail       = "shadow@x.com"
		testDisplayName = "Shadow"
		testPassword    = "examplePass"
	)

	input := dto.RegisterRequest{
		Username:    testUsername,
		Email:       testEmail,
		DisplayName: testDisplayName,
		Password:    testPassword,
	}
	mockUser := mock.AnythingOfType("*model.User")
	errCreateUser := errors.New("fail to create user")

	testCases := []struct {
		name               string
		input              dto.RegisterRequest
		setupMocks         func(ctx context.Context, mockRepo *repository_mocks.UserRepository)
		shouldValidateUser bool
		expectedErr        error
	}{
		{
			name:  "success",
			input: input,
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("CreateUser", ctx, mockUser).
					Return(nil).
					Once()
			},
			shouldValidateUser: true,
			expectedErr:        nil,
		},
		{
			name:  "fail: duplicate username",
			input: input,
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("CreateUser", ctx, mockUser).
					Return(repository.ErrDuplicateUsername).
					Once()
			},
			expectedErr: ErrDuplicateUsername,
		},
		{
			name:  "fail: duplicate email",
			input: input,
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("CreateUser", ctx, mockUser).
					Return(repository.ErrDuplicateEmail).
					Once()
			},
			expectedErr: ErrDuplicateEmail,
		},
		{
			name:  "fail: repository error",
			input: input,
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("CreateUser", ctx, mockUser).
					Return(errCreateUser).
					Once()
			},
			expectedErr: errCreateUser,
		},
	}

	validateUser := func(t *testing.T, result *model.User, input dto.RegisterRequest) {
		t.Helper()

		require.NotNil(t, result)

		assert.Equal(t, input.Username, result.Username)
		assert.Equal(t, input.Email, result.Email)
		assert.Equal(t, input.DisplayName, result.DisplayName)

		assert.NotEmpty(t, result.Password)
		assert.NotEqual(t, input.Password, result.Password)
		ok, err := utils.CompareHashAndPassword(result.Password, input.Password)
		require.NoError(t, err)
		assert.True(t, ok)
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			mockRepo := repository_mocks.NewUserRepository(t)
			mockJWTGenerator := jwtutils_mocks.NewJWTGenerator(t)
			tc.setupMocks(ctx, mockRepo)

			svc := NewUserService(mockRepo, mockJWTGenerator, &config.Config{})

			result, err := svc.Register(ctx, tc.input)

			if tc.expectedErr != nil {
				assert.Nil(t, result)
				assert.ErrorIs(t, err, tc.expectedErr)
			} else {
				assert.NoError(t, err)
				if tc.shouldValidateUser {
					validateUser(t, result, tc.input)
				}
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestUserService_Login(t *testing.T) {
	t.Parallel()

	const (
		testUserID   = "<user_id>"
		testUsername = "shadow"
		testPassword = "<correct_pass>"
		testToken    = "<generated_jwt>"
		testTokenExp = 24 * time.Hour

		wrongPassword = "<wrong_pass>"

		malformedHashedPassword = "invalid-hash"
	)

	hashedPassword, err := utils.HashPassword(testPassword)
	require.NoError(t, err)

	errGetUser := errors.New("fail to get user")
	errGenerateToken := errors.New("fail to generate token")

	validUser := &model.User{
		ID:       testUserID,
		Username: testUsername,
		Password: hashedPassword,
	}

	corruptedUser := &model.User{
		ID:       testUserID,
		Username: testUsername,
		Password: malformedHashedPassword,
	}

	testCases := []struct {
		name       string
		username   string
		password   string
		setupMocks func(
			ctx context.Context,
			mockRepo *repository_mocks.UserRepository,
			mockJWTGen *jwtutils_mocks.JWTGenerator,
		)
		expectedToken     string
		expectedErr       error
		hasComparePassErr bool
	}{
		{
			name:     "success",
			username: testUsername,
			password: testPassword,
			setupMocks: func(
				ctx context.Context,
				mockRepo *repository_mocks.UserRepository,
				mockJWTGen *jwtutils_mocks.JWTGenerator,
			) {
				mockRepo.On("GetUserByUsername", ctx, testUsername).
					Return(validUser, nil).
					Once()

				mockJWTGen.On("Generate", mock.AnythingOfType("jwt.MapClaims")).
					Return(testToken, nil).
					Once()
			},
			expectedToken: testToken,
		},
		{
			name:     "fail: user not found",
			username: testUsername,
			password: testPassword,
			setupMocks: func(
				ctx context.Context,
				mockRepo *repository_mocks.UserRepository,
				_ *jwtutils_mocks.JWTGenerator,
			) {
				mockRepo.On("GetUserByUsername", ctx, testUsername).
					Return(nil, repository.ErrUserNotFound).
					Once()
			},
			expectedErr: ErrWrongCredentials,
		},
		{
			name:     "fail: repository error",
			username: testUsername,
			password: testPassword,
			setupMocks: func(
				ctx context.Context,
				mockRepo *repository_mocks.UserRepository,
				_ *jwtutils_mocks.JWTGenerator,
			) {
				mockRepo.On("GetUserByUsername", ctx, testUsername).
					Return(nil, errGetUser).
					Once()
			},
			expectedErr: errGetUser,
		},
		{
			name:     "fail: wrong password",
			username: testUsername,
			password: wrongPassword,
			setupMocks: func(
				ctx context.Context,
				mockRepo *repository_mocks.UserRepository,
				_ *jwtutils_mocks.JWTGenerator,
			) {
				mockRepo.On("GetUserByUsername", ctx, testUsername).
					Return(validUser, nil).
					Once()
			},
			expectedErr: ErrWrongCredentials,
		},
		{
			name:     "fail: password compare error (corrupted hash)",
			username: testUsername,
			password: testPassword,
			setupMocks: func(
				ctx context.Context,
				mockRepo *repository_mocks.UserRepository,
				_ *jwtutils_mocks.JWTGenerator,
			) {
				mockRepo.On("GetUserByUsername", ctx, testUsername).
					Return(corruptedUser, nil).
					Once()
			},
			hasComparePassErr: true,
		},
		{
			name:     "fail: generate token error",
			username: testUsername,
			password: testPassword,
			setupMocks: func(
				ctx context.Context,
				mockRepo *repository_mocks.UserRepository,
				mockJWTGen *jwtutils_mocks.JWTGenerator,
			) {
				mockRepo.On("GetUserByUsername", ctx, testUsername).
					Return(validUser, nil).
					Once()

				mockJWTGen.On("Generate", mock.AnythingOfType("jwt.MapClaims")).
					Return("", errGenerateToken).
					Once()
			},
			expectedErr: errGenerateToken,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			mockRepo := repository_mocks.NewUserRepository(t)
			mockJWTGen := jwtutils_mocks.NewJWTGenerator(t)
			tc.setupMocks(ctx, mockRepo, mockJWTGen)

			svc := NewUserService(mockRepo, mockJWTGen, &config.Config{
				TokenExp: testTokenExp,
			})

			token, err := svc.Login(ctx, tc.username, tc.password)

			if tc.hasComparePassErr {
				assert.Error(t, err)
				assert.Empty(t, token)
			} else {
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Equal(t, tc.expectedToken, token)
			}

			mockRepo.AssertExpectations(t)
			mockJWTGen.AssertExpectations(t)
		})
	}
}

func TestUserService_GetSelfInfoByID(t *testing.T) {
	t.Parallel()

	const testUserID = "<user_id>"

	expectedUser := &model.User{
		ID: testUserID,
	}

	errGetUser := errors.New("fail to get user")

	testCases := []struct {
		name         string
		setupMocks   func(ctx context.Context, mockRepo *repository_mocks.UserRepository)
		expectedUser *model.User
		expectedErr  error
	}{
		{
			name: "success",
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("GetUserByID", ctx, testUserID).
					Return(expectedUser, nil).
					Once()
			},
			expectedUser: expectedUser,
		},
		{
			name: "fail: user not found",
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("GetUserByID", ctx, testUserID).
					Return(nil, repository.ErrUserNotFound).
					Once()
			},
			expectedErr: ErrUserNotFound,
		},
		{
			name: "fail: repository error",
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("GetUserByID", ctx, testUserID).
					Return(nil, errGetUser).
					Once()
			},
			expectedErr: errGetUser,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			mockRepo := repository_mocks.NewUserRepository(t)
			mockJWTGen := jwtutils_mocks.NewJWTGenerator(t)
			tc.setupMocks(ctx, mockRepo)

			svc := NewUserService(mockRepo, mockJWTGen, &config.Config{})

			actualUser, err := svc.GetSelfInfoByID(ctx, testUserID)

			assert.ErrorIs(t, err, tc.expectedErr)
			assert.Equal(t, tc.expectedUser, actualUser)

			mockRepo.AssertExpectations(t)
			mockJWTGen.AssertExpectations(t)
		})
	}
}

func TestUserService_EditSelfInfo(t *testing.T) {
	t.Parallel()

	const (
		testUserID         = "<user_id>"
		currentDisplayName = "Shadow"
		currentEmail       = "shadow@x.com"
		newDisplayName     = "Shadow v1"
		newEmail           = "shadow.v1@x.com"
	)

	existingUser := &model.User{
		ID:          testUserID,
		DisplayName: currentDisplayName,
		Email:       currentEmail,
	}

	errGetUser := errors.New("fail to get user")
	errUpdateUser := errors.New("fail to update user")

	testCases := []struct {
		name            string
		input           dto.EditSelfInfoRequest
		setupMocks      func(ctx context.Context, mockRepo *repository_mocks.UserRepository)
		expectedUpdated bool
		expectedErr     error
	}{
		{
			name: "success: updated",
			input: dto.EditSelfInfoRequest{
				DisplayName: newDisplayName,
				Email:       newEmail,
			},
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("GetUserByID", ctx, testUserID).
					Return(existingUser, nil).
					Once()
				mockRepo.On("UpdateUser", ctx, testUserID, newDisplayName, newEmail).
					Return(nil).
					Once()
			},
			expectedUpdated: true,
		},
		{
			name: "success: no changes",
			input: dto.EditSelfInfoRequest{
				DisplayName: currentDisplayName,
				Email:       currentEmail,
			},
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("GetUserByID", ctx, testUserID).
					Return(existingUser, nil).
					Once()
			},
			expectedUpdated: false,
		},
		{
			name: "fail: get user not found",
			input: dto.EditSelfInfoRequest{
				DisplayName: newDisplayName,
				Email:       newEmail,
			},
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("GetUserByID", ctx, testUserID).
					Return(nil, repository.ErrUserNotFound).
					Once()
			},
			expectedUpdated: false,
			expectedErr:     ErrUserNotFound,
		},
		{
			name: "fail: get user repository error",
			input: dto.EditSelfInfoRequest{
				DisplayName: newDisplayName,
				Email:       newEmail,
			},
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("GetUserByID", ctx, testUserID).
					Return(nil, errGetUser).
					Once()
			},
			expectedUpdated: false,
			expectedErr:     errGetUser,
		},
		{
			name: "fail: update user not found",
			input: dto.EditSelfInfoRequest{
				DisplayName: newDisplayName,
				Email:       newEmail,
			},
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("GetUserByID", ctx, testUserID).
					Return(existingUser, nil).
					Once()
				mockRepo.On("UpdateUser", ctx, testUserID, newDisplayName, newEmail).
					Return(repository.ErrUserNotFound).
					Once()
			},
			expectedUpdated: false,
			expectedErr:     ErrUserNotFound,
		},
		{
			name: "fail: duplicate email",
			input: dto.EditSelfInfoRequest{
				DisplayName: newDisplayName,
				Email:       newEmail,
			},
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("GetUserByID", ctx, testUserID).
					Return(existingUser, nil).
					Once()
				mockRepo.On("UpdateUser", ctx, testUserID, newDisplayName, newEmail).
					Return(repository.ErrDuplicateEmail).
					Once()
			},
			expectedUpdated: false,
			expectedErr:     ErrDuplicateEmail,
		},
		{
			name: "fail: update user repository error",
			input: dto.EditSelfInfoRequest{
				DisplayName: newDisplayName,
				Email:       newEmail,
			},
			setupMocks: func(ctx context.Context, mockRepo *repository_mocks.UserRepository) {
				mockRepo.On("GetUserByID", ctx, testUserID).
					Return(existingUser, nil).
					Once()
				mockRepo.On("UpdateUser", ctx, testUserID, newDisplayName, newEmail).
					Return(errUpdateUser).
					Once()
			},
			expectedUpdated: false,
			expectedErr:     errUpdateUser,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			mockRepo := repository_mocks.NewUserRepository(t)
			mockJWTGen := jwtutils_mocks.NewJWTGenerator(t)
			tc.setupMocks(ctx, mockRepo)

			svc := NewUserService(mockRepo, mockJWTGen, &config.Config{})

			updated, err := svc.EditSelfInfo(ctx, testUserID, tc.input)

			assert.Equal(t, tc.expectedUpdated, updated)
			assert.ErrorIs(t, err, tc.expectedErr)

			mockRepo.AssertExpectations(t)
			mockJWTGen.AssertExpectations(t)
		})
	}
}

package repository

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"uuid"

	"github.com/SonDo580/bookmark-manager/internal/model"
	dbPkg "github.com/SonDo580/bookmark-manager/pkg/db"
	"github.com/SonDo580/bookmark-manager/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupBookmarkTestDB(t *testing.T, ctx context.Context, users []*model.User, bookmarks []*model.Bookmark) *gorm.DB {
	t.Helper()

	testDB := dbPkg.CreateTestDB(t)
	err := testDB.AutoMigrate(&model.User{}, &model.Bookmark{})
	require.NoError(t, err)

	for _, u := range users {
		err = testDB.WithContext(ctx).Create(u).Error
		require.NoError(t, err)
	}

	for _, b := range bookmarks {
		err = testDB.WithContext(ctx).Create(b).Error
		require.NoError(t, err)
	}

	return testDB
}

func TestBookmarkRepository_CreateBookmark(t *testing.T) {
	t.Parallel()

	var (
		userID1 = uuid.New().String()
		userID2 = uuid.New().String()
	)

	const (
		testURL         = "https://go.dev"
		testDescription = "Go official site"
	)

	seedUsers := []*model.User{
		{ID: userID1, Username: "shadow", Email: "shadow@x.com", DisplayName: "Shadow", Password: "hashed-password"},
		{ID: userID2, Username: "sonic", Email: "sonic@x.com", DisplayName: "Sonic", Password: "hashed-password"},
	}

	var codeSeq atomic.Int64

	newBookmark := func(userID, url, desc string) *model.Bookmark {
		return &model.Bookmark{
			CodeInt:     codeSeq.Add(1),
			URL:         url,
			Description: desc,
			UserID:      userID,
		}
	}

	testCases := []struct {
		name        string
		setupDB     func(ctx context.Context, repo BookmarkRepository)
		bookmark    *model.Bookmark
		expectedErr error
	}{
		{
			name:        "success",
			setupDB:     func(ctx context.Context, repo BookmarkRepository) {},
			bookmark:    newBookmark(userID1, testURL, testDescription),
			expectedErr: nil,
		},
		{
			name: "fail: duplicate URL for same user",
			setupDB: func(ctx context.Context, repo BookmarkRepository) {
				err := repo.CreateBookmark(ctx, newBookmark(userID1, testURL, testDescription))
				require.NoError(t, err)
			},
			bookmark:    newBookmark(userID1, testURL, testDescription),
			expectedErr: ErrDuplicateBookmarkURLByUser,
		},
		{
			name: "success: different user can bookmark same URL",
			setupDB: func(ctx context.Context, repo BookmarkRepository) {
				err := repo.CreateBookmark(ctx, newBookmark(userID1, testURL, testDescription))
				require.NoError(t, err)
			},
			bookmark:    newBookmark(userID2, testURL, testDescription),
			expectedErr: nil,
		},
	}

	verifyCreatedBookmark := func(t *testing.T, ctx context.Context, db *gorm.DB, input *model.Bookmark) {
		t.Helper()

		var stored model.Bookmark
		err := db.WithContext(ctx).
			Where("user_id = ? AND url = ?", input.UserID, input.URL).
			First(&stored).Error
		require.NoError(t, err)

		expectedCode, err := utils.EncodeBase62(stored.CodeInt)
		require.NoError(t, err)

		assert.NotEmpty(t, stored.ID)
		require.NotNil(t, stored.Code)
		assert.Equal(t, expectedCode, *stored.Code)
		assert.Equal(t, input.URL, stored.URL)
		assert.Equal(t, input.Description, stored.Description)
		assert.Equal(t, input.UserID, stored.UserID)

		require.NotNil(t, input.Code)
		assert.Equal(t, expectedCode, *input.Code)
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			testDB := setupBookmarkTestDB(t, ctx, seedUsers, nil)
			repo := NewBookmarkRepository(testDB)
			tc.setupDB(ctx, repo)

			err := repo.CreateBookmark(ctx, tc.bookmark)

			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
			} else {
				require.NoError(t, err)
				verifyCreatedBookmark(t, ctx, testDB, tc.bookmark)
			}
		})
	}
}

func assertRetrievedBookmark(t *testing.T, retrieved *model.Bookmark, expected *model.Bookmark) {
	t.Helper()

	require.NotNil(t, retrieved)
	assert.NotEmpty(t, retrieved.ID)
	assert.Equal(t, expected.CodeInt, retrieved.CodeInt)
	require.NotNil(t, retrieved.Code)
	assert.NotEmpty(t, *retrieved.Code)
	assert.Equal(t, expected.URL, retrieved.URL)
	assert.Equal(t, expected.Description, retrieved.Description)
	assert.Equal(t, expected.UserID, retrieved.UserID)
}

func makeTestBookmark(t *testing.T, userID string, codeInt int64, url, desc string) *model.Bookmark {
	t.Helper()

	code, err := utils.EncodeBase62(codeInt)
	require.NoError(t, err)

	return &model.Bookmark{
		CodeInt:     codeInt,
		Code:        &code,
		URL:         url,
		Description: desc,
		UserID:      userID,
	}
}

func TestBookmarkRepository_GetBookmarkByCode(t *testing.T) {
	t.Parallel()

	userID := uuid.New().String()
	seedUsers := []*model.User{
		{ID: userID, Username: "shadow", Email: "shadow@x.com", DisplayName: "Shadow", Password: "hashed-password"},
	}

	testCases := []struct {
		name       string
		shouldSeed bool
	}{
		{
			name:       "success",
			shouldSeed: true,
		},
		{
			name:       "not found",
			shouldSeed: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			seedBookmark := makeTestBookmark(t, userID, 1, "https://go.dev", "Go docs")

			var seedBookmarks []*model.Bookmark
			if tc.shouldSeed {
				seedBookmarks = []*model.Bookmark{seedBookmark}
			}

			testDB := setupBookmarkTestDB(t, ctx, seedUsers, seedBookmarks)
			repo := NewBookmarkRepository(testDB)

			retrievedBookmark, err := repo.GetBookmarkByCode(ctx, *seedBookmark.Code)

			if !tc.shouldSeed {
				assert.ErrorIs(t, err, ErrBookmarkNotFound)
				assert.Nil(t, retrievedBookmark)
			} else {
				require.NoError(t, err)
				assertRetrievedBookmark(t, retrievedBookmark, seedBookmark)
			}
		})
	}
}

func generateBookmarks(t *testing.T, ctx context.Context, userID string, count int) []*model.Bookmark {
	t.Helper()

	var bookmarks []*model.Bookmark
	for i := 1; i <= count; i++ {
		bookmark := makeTestBookmark(
			t,
			userID,
			int64(i),
			fmt.Sprintf("https://example-%d.com", i),
			fmt.Sprintf("Bookmark %d", i),
		)
		bookmarks = append(bookmarks, bookmark)
	}

	return bookmarks
}

func TestBookmarkRepository_GetBookmarksCount(t *testing.T) {
	t.Parallel()

	seedUserID := uuid.New().String()
	unknownUserID := uuid.New().String()

	seedUsers := []*model.User{
		{ID: seedUserID, Username: "shadow", Email: "shadow@x.com", DisplayName: "Shadow", Password: "hashed-password"},
	}

	testCases := []struct {
		name               string
		seedBookmarksCount int
	}{
		{
			name:               "no bookmarks",
			seedBookmarksCount: 0,
		},
		{
			name:               "ten bookmarks for target user ignores other user",
			seedBookmarksCount: 100,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			seedBookmarks := generateBookmarks(t, ctx, seedUserID, tc.seedBookmarksCount)
			testDB := setupBookmarkTestDB(t, ctx, seedUsers, seedBookmarks)

			repo := NewBookmarkRepository(testDB)

			count, err := repo.GetBookmarksCount(ctx, seedUserID)
			require.NoError(t, err)
			assert.Equal(t, int64(tc.seedBookmarksCount), count)

			count, err = repo.GetBookmarksCount(ctx, unknownUserID)
			require.NoError(t, err)
			assert.Equal(t, int64(0), count)
		})
	}
}

func TestBookmarkRepository_GetBookmarks(t *testing.T) {
	t.Parallel()

	const totalBookmarks = 20

	seedUserID := uuid.New().String()
	unknownUserID := uuid.New().String()
	seedUsers := []*model.User{
		{ID: seedUserID, Username: "shadow", Email: "shadow@x.com", DisplayName: "Shadow", Password: "hashed-password"},
	}

	// startIdx is index in seedBookmarks
	expectedPageBounds := func(t *testing.T, total, offset, limit int) (startIdx, length int) {
		require.True(t, offset >= 0 && limit >= 0)
		if limit == 0 || offset >= total {
			return -1, 0
		}

		// result is sorted by 'created_at DESC'
		startIdx = (total - 1) - offset

		remaining := total - offset
		length = min(remaining, limit)

		return startIdx, length
	}

	testCases := []struct {
		name   string
		userID string
		offset int
		limit  int
	}{
		{
			name:   "first page",
			userID: seedUserID,
			offset: 0,
			limit:  totalBookmarks / 5,
		},
		{
			name:   "middle page",
			userID: seedUserID,
			offset: totalBookmarks / 5,
			limit:  totalBookmarks / 5,
		},
		{
			name:   "partial last page",
			userID: seedUserID,
			offset: totalBookmarks - totalBookmarks/10,
			limit:  totalBookmarks / 5,
		},
		{
			name:   "limit > total returns all",
			userID: seedUserID,
			offset: 0,
			limit:  totalBookmarks * 2,
		},
		{
			name:   "offset >= total returns empty",
			userID: seedUserID,
			offset: totalBookmarks,
			limit:  totalBookmarks / 5,
		},
		{
			name:   "unknown user returns empty",
			userID: unknownUserID,
			offset: 0,
			limit:  totalBookmarks / 5,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			seedBookmarks := generateBookmarks(t, ctx, seedUserID, totalBookmarks)
			// After insert, seedBookmarks is in 'CreatedAt ASC' order because setupBookmarkTestDB
			// inserts items sequentially.

			testDB := setupBookmarkTestDB(t, ctx, seedUsers, seedBookmarks)
			repo := NewBookmarkRepository(testDB)

			total := totalBookmarks
			if tc.userID != seedUserID {
				total = 0 // no inserted bookmarks
			}

			expectedStart, expectedLen := expectedPageBounds(t, total, tc.offset, tc.limit)

			retrievedBookmarks, err := repo.GetBookmarks(ctx, tc.userID, tc.offset, tc.limit)
			require.NoError(t, err)
			require.Len(t, retrievedBookmarks, expectedLen)

			if expectedLen == 0 {
				assert.Empty(t, retrievedBookmarks)
				return
			}

			for i, actual := range retrievedBookmarks {
				// retrievedBookmarks is sorted in 'created_at DESC'
				expected := seedBookmarks[expectedStart-i]
				assertRetrievedBookmark(t, actual, expected)
			}
		})
	}
}

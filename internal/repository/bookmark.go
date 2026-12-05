package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/SonDo580/bookmark-manager/internal/constants"
	"github.com/SonDo580/bookmark-manager/internal/model"
	dbPkg "github.com/SonDo580/bookmark-manager/pkg/db"
	"github.com/SonDo580/bookmark-manager/pkg/utils"
	"gorm.io/gorm"
)

//go:generate mockery --name=BookmarkRepository --filename bookmark.go --outpkg repository_mocks
type BookmarkRepository interface {
	CreateBookmark(ctx context.Context, bookmark *model.Bookmark) error
	GetBookmarks(ctx context.Context, userID string, offset, limit int) ([]*model.Bookmark, error)
	GetBookmarksCount(ctx context.Context, userID string) (int64, error)
	GetBookmarkByCode(ctx context.Context, code string) (*model.Bookmark, error)
}

type bookmarkRepository struct {
	db *gorm.DB
}

func NewBookmarkRepository(db *gorm.DB) BookmarkRepository {
	return &bookmarkRepository{db: db}
}

var (
	ErrDuplicateBookmarkURLByUser = errors.New(constants.MsgDuplicateBookmarkURLByUser)
	ErrBookmarkNotFound           = errors.New(constants.MsgBookmarkNotFound)
)

var (
	duplicateBookmarkURLByUserFilter = dbPkg.UniqueViolationFilter(
		"uq_bookmarks_user_id_url",
		"bookmarks.url, bookmarks.user_id",
		ErrDuplicateBookmarkURLByUser,
	)
	bookmarkNotFoundFilter = dbPkg.NoRecordFilter(ErrBookmarkNotFound)
)

func (r *bookmarkRepository) CreateBookmark(ctx context.Context, bookmark *model.Bookmark) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(bookmark).Error; err != nil {
			return dbPkg.CatchDBError(
				[]dbPkg.ErrorFilter{duplicateBookmarkURLByUserFilter},
				err,
			)
		}

		code, err := utils.EncodeBase62(bookmark.CodeInt)
		if err != nil {
			return err
		}

		if err := tx.Model(bookmark).Update("code", code).Error; err != nil {
			return err
		}
		bookmark.Code = &code

		return nil
	})
}

func (r *bookmarkRepository) GetBookmarks(
	ctx context.Context, userID string, offset, limit int,
) ([]*model.Bookmark, error) {
	// TODO: accept sortBy (must whitelist) and sortDirection as input
	sortColumn := "created_at"
	sortDirection := "DESC"
	orderClause := fmt.Sprintf("%s %s", sortColumn, sortDirection)

	bookmarks := []*model.Bookmark{}

	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order(orderClause).
		Offset(offset).
		Limit(limit).
		Find(&bookmarks).Error

	if err != nil {
		return nil, err
	}

	return bookmarks, nil
}

func (r *bookmarkRepository) GetBookmarksCount(ctx context.Context, userID string) (int64, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&model.Bookmark{}).
		Where("user_id = ?", userID).
		Count(&count).Error

	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *bookmarkRepository) GetBookmarkByCode(ctx context.Context, code string) (*model.Bookmark, error) {
	bookmark := &model.Bookmark{}

	err := r.db.WithContext(ctx).
		Where("code = ?", code).
		First(bookmark).Error

	if err != nil {
		return nil, dbPkg.CatchDBError(
			[]dbPkg.ErrorFilter{bookmarkNotFoundFilter},
			err,
		)
	}

	return bookmark, nil
}

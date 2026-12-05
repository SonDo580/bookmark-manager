package service

import (
	"context"
	"errors"

	"github.com/SonDo580/bookmark-manager/internal/constants"
	"github.com/SonDo580/bookmark-manager/internal/model"
	"github.com/SonDo580/bookmark-manager/internal/repository"
)

//go:generate mockery --name=BookmarkService --filename bookmark.go --outpkg service_mocks
type BookmarkService interface {
	AddBookmark(ctx context.Context, description, url, userID string) (*model.Bookmark, error)
	GetBookmarks(ctx context.Context, userID string, offset, limit int) ([]*model.Bookmark, int64, error)
}

type bookmarkService struct {
	repo repository.BookmarkRepository
}

func NewBookmarkService(repo repository.BookmarkRepository) BookmarkService {
	return &bookmarkService{repo: repo}
}

var ErrDuplicateBookmarkURLByUser = errors.New(constants.MsgDuplicateBookmarkURLByUser)

func (s *bookmarkService) AddBookmark(ctx context.Context, description, url, userID string) (*model.Bookmark, error) {
	bookmark := &model.Bookmark{
		Description: description,
		URL:         url,
		UserID:      userID,
	}

	if err := s.repo.CreateBookmark(ctx, bookmark); err != nil {
		switch {
		case errors.Is(err, repository.ErrDuplicateBookmarkURLByUser):
			return nil, ErrDuplicateBookmarkURLByUser
		default:
			return nil, err
		}
	}

	return bookmark, nil
}

func (s *bookmarkService) GetBookmarks(
	ctx context.Context, userID string, offset, limit int,
) ([]*model.Bookmark, int64, error) {
	total, err := s.repo.GetBookmarksCount(ctx, userID)
	if err != nil {
		return nil, 0, err
	}

	bookmarks, err := s.repo.GetBookmarks(ctx, userID, offset, limit)
	if err != nil {
		return nil, 0, err
	}

	return bookmarks, total, nil
}

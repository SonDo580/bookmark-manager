package service

import (
	"context"
	"errors"

	"github.com/SonDo580/bookmark-manager/internal/constants"
	"github.com/SonDo580/bookmark-manager/internal/model"
	"github.com/SonDo580/bookmark-manager/internal/repository"
)

type BookmarkService interface {
	AddBookmark(ctx context.Context, description, url, userID string) (*model.Bookmark, error)
	GetBookmarks(ctx context.Context, userID string, page, limit int) ([]*model.Bookmark, int64, error)
}

type bookmarkService struct {
	repo    repository.BookmarkRepository
	codeGen GenCode
}

func NewBookmarkService(repo repository.BookmarkRepository, codeGen GenCode) BookmarkService {
	return &bookmarkService{
		repo:    repo,
		codeGen: codeGen,
	}
}

const BookmarkCodeLength = 8

var ErrDuplicateCode = errors.New(constants.MsgCodeAlreadyExists)

func (s *bookmarkService) AddBookmark(ctx context.Context, description, url, userID string) (*model.Bookmark, error) {
	code, err := s.codeGen.GenerateCode(BookmarkCodeLength)
	if err != nil {
		return nil, err
	}

	bookmark := &model.Bookmark{
		Description: description,
		URL:         url,
		UserID:      userID,
		Code:        code,
	}

	err = s.repo.CreateBookmark(ctx, bookmark)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDuplicateCode):
			return nil, ErrDuplicateCode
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

package dto

import "github.com/SonDo580/bookmark-manager/internal/model"

type AddBookmarkRequestBody struct {
	URL         string `json:"url" example:"https://google.com" binding:"required,url"`
	Description string `json:"description" example:"Google" binding:"required,max=255"`
}

type AddBookmarkResponse = DataResponse[*model.Bookmark]

type GetBookmarksQueryParams struct {
	PaginationQueryParams
}

type GetBookmarksResponse = PaginationResponse[[]*model.Bookmark]

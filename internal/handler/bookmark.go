package handler

import (
	"errors"
	"net/http"

	"github.com/SonDo580/bookmark-manager/internal/constants"
	"github.com/SonDo580/bookmark-manager/internal/dto"
	"github.com/SonDo580/bookmark-manager/internal/service"
	"github.com/SonDo580/bookmark-manager/pkg/request"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type BookmarkHandler interface {
	AddBookmark(c *gin.Context)
	GetBookmarks(c *gin.Context)
}

type bookmarkHandler struct {
	svc service.BookmarkService
}

func NewBookmarkHandler(svc service.BookmarkService) BookmarkHandler {
	return &bookmarkHandler{svc: svc}
}

// AddBookmark godoc
// @Summary      Add a bookmark
// @Description  Create a new bookmark.
// @Tags         bookmark
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.AddBookmarkRequestBody  true  "Input required"
// @Success      201      {object}  dto.AddBookmarkResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      401      {object}  dto.ErrorResponse
// @Failure      409      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /v1/bookmarks [post]
func (h *bookmarkHandler) AddBookmark(c *gin.Context) {
	userID, err := request.ExtractUserIDFromCtxWithAbort(c)
	if err != nil {
		return
	}

	input, err := request.BindJSONWithAbort[dto.AddBookmarkRequestBody](c)
	if err != nil {
		return
	}

	bookmark, err := h.svc.AddBookmark(c, input.Description, input.URL, userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrDuplicateBookmarkURLByUser):
			c.AbortWithStatusJSON(
				http.StatusConflict,
				dto.ErrorResponse{Message: constants.MsgDuplicateBookmarkURLByUser},
			)
		default:
			log.Error().Err(err).Msg("AddBookmark failed")
			c.AbortWithStatusJSON(
				http.StatusInternalServerError,
				dto.ErrorResponse{Message: constants.MsgInternalServerError},
			)
		}
		return
	}

	c.JSON(
		http.StatusCreated,
		dto.AddBookmarkResponse{
			Message: "Create a bookmark successfully!",
			Data:    bookmark,
		},
	)
}

// GetBookmarks godoc
// @Summary      Get all bookmarks
// @Description  Get all bookmarks of current user.
// @Tags         bookmark
// @Security     BearerAuth
// @Produce      json
// @Param        request  query     dto.GetBookmarksQueryParams  true  "Input required"
// @Success      200      {object}  dto.GetBookmarksResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      401      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Router       /v1/bookmarks [get]
func (h *bookmarkHandler) GetBookmarks(c *gin.Context) {
	userID, err := request.ExtractUserIDFromCtxWithAbort(c)
	if err != nil {
		return
	}

	input, err := request.BindQueryWithAbort[dto.GetBookmarksQueryParams](c)
	if err != nil {
		return
	}

	bookmarks, total, err := h.svc.GetBookmarks(c, userID, input.Offset(), input.Limit)
	if err != nil {
		log.Error().Err(err).Msg("GetBookmarks failed")
		c.AbortWithStatusJSON(
			http.StatusInternalServerError,
			dto.ErrorResponse{Message: constants.MsgInternalServerError},
		)
		return
	}

	c.JSON(
		http.StatusOK,
		dto.GetBookmarksResponse{
			Data: bookmarks,
			Pagination: dto.Pagination{
				Page:  input.Page,
				Limit: input.Limit,
				Total: int(total),
			},
		},
	)
}

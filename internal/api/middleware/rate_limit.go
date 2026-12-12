package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/SonDo580/bookmark-manager/internal/constants"
	"github.com/SonDo580/bookmark-manager/internal/dto"
	"github.com/SonDo580/bookmark-manager/internal/repository/ratelimit"
	"github.com/SonDo580/bookmark-manager/pkg/request"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type RateLimitMiddleware interface {
	Limit(limit int, window time.Duration) gin.HandlerFunc
}

type rateLimitMiddleware struct {
	limiter ratelimit.RateLimiter
}

func NewRateLimitMiddleware(limiter ratelimit.RateLimiter) RateLimitMiddleware {
	return &rateLimitMiddleware{limiter: limiter}
}

// TODO: set rate limit headers
func (m *rateLimitMiddleware) Limit(limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key, err := buildRateLimitKey(c)
		if err != nil {
			log.Warn().Err(err).Msg("Rate limit error: build key")
			c.Next()
			return
		}

		decision, err := m.limiter.Allow(c, key, limit, window)
		if err != nil {
			log.Warn().Err(err).Msg("Rate limit error: check allow")
			c.Next()
			return
		}

		if !decision.Allowed {
			c.AbortWithStatusJSON(
				http.StatusTooManyRequests,
				dto.ErrorResponse{Message: constants.MsgTooManyRequests},
			)
			return
		}

		c.Next()
	}
}

func buildRateLimitKey(c *gin.Context) (string, error) {
	userID, err := request.ExtractUserIDFromCtx(c)
	if err != nil {
		return "", err
	}

	method := c.Request.Method
	route := c.FullPath()
	return fmt.Sprintf("user:%v:%s:%s", userID, method, route), nil
}

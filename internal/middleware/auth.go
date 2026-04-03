package middleware

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	jwtpkg "moodie-backend/pkg/jwt"
	"moodie-backend/pkg/response"
)

func Auth(jwtService *jwtpkg.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearerToken(c)
		if token == "" {
			response.Error(c, 401, "TOKEN_INVALID", "인증 토큰이 필요합니다.")
			c.Abort()
			return
		}

		claims, err := jwtService.ValidateAccessToken(token)
		if err != nil {
			if errors.Is(err, jwtpkg.ErrTokenExpired) {
				response.Error(c, 401, "TOKEN_EXPIRED", "토큰이 만료되었습니다.")
			} else {
				response.Error(c, 401, "TOKEN_INVALID", "유효하지 않은 토큰입니다.")
			}
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Next()
	}
}

func extractBearerToken(c *gin.Context) string {
	auth := c.GetHeader("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(auth, "Bearer ")
}

package router

import (
	"github.com/gin-gonic/gin"

	"moodie-backend/internal/handler"
	"moodie-backend/internal/middleware"
	jwtpkg "moodie-backend/pkg/jwt"
)

func Setup(r *gin.Engine, jwtService *jwtpkg.Service, h *handler.Handlers) {
	auth := r.Group("/auth")
	{
		auth.POST("/apple", h.Auth.AppleSignIn)
		auth.POST("/refresh", h.Auth.RefreshToken)
	}

	authed := r.Group("")
	authed.Use(middleware.Auth(jwtService))
	{
		users := authed.Group("/users")
		{
			users.GET("/nickname/check", h.User.CheckNickname)
			users.GET("/nickname/random", h.User.RandomNickname)
			users.PATCH("/me", h.User.UpdateProfile)
			users.PUT("/notification-settings", h.User.UpdateNotificationSettings)
		}

		records := authed.Group("/records")
		{
			records.POST("", h.Record.Create)
			records.GET("", h.Record.List)
			records.PATCH("/:id", h.Record.Update)
			records.DELETE("/:id", h.Record.Delete)
			records.GET("/calendar", h.Record.Calendar)
			records.GET("/report", h.Record.Report)
		}

		tags := authed.Group("/tags")
		{
			tags.GET("", h.Tag.List)
			tags.POST("", h.Tag.Create)
		}
	}
}

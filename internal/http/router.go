package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(jwtSecret string) *gin.Engine {
	r := gin.Default()

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	// auth routes
	RegisterAuthRoutes(r, jwtSecret)

	// protected routes
	r.GET("/me", AuthMiddleware(jwtSecret), MeHandler)

	return r
}


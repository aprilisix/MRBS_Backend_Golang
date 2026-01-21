package middlewares

import (
	"go_demo/repositories"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(repo *repositories.SessionRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(auth, "Bearer ")
		_, err := repo.FindByToken(token)
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		c.Next()
	}
}

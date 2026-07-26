package httpapi

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"hospital-middleware-service/internal/utils/auth"
)

const hospitalContextKey = "hospital"

func AuthMiddleware(tokens auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token := strings.TrimPrefix(header, "Bearer ")
		if token == "" || token == header {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}
		claims, err := tokens.Verify(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid bearer token"})
			return
		}
		c.Set(hospitalContextKey, claims.Hospital)
		c.Next()
	}
}

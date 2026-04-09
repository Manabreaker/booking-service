package middleware

import (
	"booking-service/internal/api"
	"net/http"
	"strings"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	dummyLoginURL = "/dummyLogin"
	infoURL       = "/_info"
	swaggerURL    = "/swagger"
)

func AuthMiddleware(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		// log.Printf("Request path: %s", c.Request.URL.Path)
		if c.Request.URL.Path == dummyLoginURL ||
			c.Request.URL.Path == infoURL ||
			strings.HasPrefix(c.Request.URL.Path, swaggerURL) {
			c.Next()
			return
		}

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(api.UNAUTHORIZED, "missing authorization header"))
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(api.UNAUTHORIZED, "invalid authorization header format"))
			c.Abort()
			return
		}
		tokenString := parts[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
			return secret, nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(api.UNAUTHORIZED, "invalid token"))
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(api.UNAUTHORIZED, "invalid token claims"))
			c.Abort()
			return
		}

		userIDStr, ok := claims["user_id"].(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(api.UNAUTHORIZED, "missing user_id in token"))
			c.Abort()
			return
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(api.UNAUTHORIZED, "invalid user_id in token"))
			c.Abort()
			return
		}

		role, ok := claims["role"].(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(api.UNAUTHORIZED, "missing role in token"))
			c.Abort()
			return
		}

		c.Set("userID", userID)
		c.Set("role", role)
		// log.Printf("AuthMiddleware: extracted role = %s", role)

		c.Next()
	}
}

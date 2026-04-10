package middleware

import (
	"net/http"
	"strings"

	"booking-service/internal/api"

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
		// ?

		// Я вообще не уверен насколько безопасно отдавать такие ответы
		// лучше просто залогировать
		if c.Request.URL.Path == dummyLoginURL ||
			c.Request.URL.Path == infoURL ||
			strings.HasPrefix(c.Request.URL.Path, swaggerURL) {
			c.Next()
			return
		}

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			respond(c, http.StatusUnauthorized, "missing authorization header")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			respond(c, http.StatusUnauthorized, "invalid authorization header format")
			return
		}
		tokenString := parts[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
			return secret, nil
		})
		if err != nil || !token.Valid {
			respond(c, http.StatusUnauthorized, "invalid token")
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			respond(c, http.StatusUnauthorized, "invalid token claims")
			return
		}

		userIDStr, ok := claims["user_id"].(string)
		if !ok {
			respond(c, http.StatusUnauthorized, "missing user_id in token")
			return
		}
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			respond(c, http.StatusUnauthorized, "invalid user_id in token")
			return
		}

		role, ok := claims["role"].(string)
		if !ok {
			respond(c, http.StatusUnauthorized, "missing role in token")
			return
		}

		c.Set("userID", userID)
		c.Set("role", role)
		// log.Printf("AuthMiddleware: extracted role = %s", role)
		// ?

		c.Next()
	}
}

func respond(c *gin.Context, code int, msg string) {
	c.JSON(code, api.NewErrorResponse(api.UNAUTHORIZED, msg))
	c.Abort()
}

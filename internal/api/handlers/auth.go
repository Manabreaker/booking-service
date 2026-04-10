package handlers

import (
	"booking-service/internal/api"
	"booking-service/internal/config"
	"net/http"
	"time"

	"github.com/dgrijalva/jwt-go" // какая-то странная либа
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PostDummyLogin Получение тестового JWT
// @Summary Тестовый JWT
// @Description Выдаёт тестовый JWT для указанной роли (admin / user). Доступно без авторизации.
// @Tags Auth
// @Accept json
// @Produce json
// @Param role body api.PostDummyLoginJSONBody true "Роль (admin/user)"
// @Success 200 {object} api.Token "JWT токен"
// @Failure 400 {object} api.ErrorResponse "Неверный запрос"
// @Failure 500 {object} api.ErrorResponse "Внутренняя ошибка"
// @Router /dummyLogin [post]
func NewPostDummyLogin(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req api.PostDummyLoginJSONRequestBody
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, api.NewErrorResponse(api.INVALIDREQUEST, "invalid request body"))
			return
		}

		if req.Role != api.PostDummyLoginJSONBodyRoleAdmin && req.Role != api.PostDummyLoginJSONBodyRoleUser {
			c.JSON(http.StatusBadRequest, api.NewErrorResponse(api.INVALIDREQUEST, "role must be admin or user"))
			return
		}

		var userID uuid.UUID
		switch req.Role {
		case api.PostDummyLoginJSONBodyRoleUser:
			userID = uuid.MustParse(cfg.UserMockID)
		case api.PostDummyLoginJSONBodyRoleAdmin:
			userID = uuid.MustParse(cfg.AdminMockID)
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": userID.String(),
			"role":    req.Role,
			"exp":     time.Now().Add(24 * time.Hour).Unix(),
		})
		tokenString, err := token.SignedString([]byte(cfg.JWTSecret))
		if err != nil {
			c.JSON(http.StatusInternalServerError, api.NewErrorResponse(api.INTERNALERROR, "failed to generate token"))
			return
		}

		c.JSON(http.StatusOK, api.Token{Token: tokenString})
	}
}

func checkRole(c *gin.Context, expected api.UserRole) bool {
	role, exists := c.Get("role")
	// log.Printf("role type: %T, expected type: %T", role, expected)
	if !exists || role != expected {
		c.JSON(http.StatusForbidden, api.NewErrorResponse(api.FORBIDDEN, "insufficient permissions"))
		return false
	}
	return true
}

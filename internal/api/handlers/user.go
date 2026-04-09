package handlers

import (
	"booking-service/internal/api"
	"booking-service/internal/service"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService service.UserServiceInterface
}

func NewUserHandler(userService service.UserServiceInterface) *UserHandler {
	return &UserHandler{userService: userService}
}

// PostRegister Регистрация пользователя
// @Summary Регистрация
// @Description Создаёт нового пользователя. Доступно без авторизации.
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body api.PostRegisterJSONBody true "Данные пользователя"
// @Success 201 {object} map[string]api.User "Зарегистрированный пользователь"
// @Failure 400 {object} api.ErrorResponse "Неверный запрос"
// @Failure 500 {object} api.ErrorResponse "Внутренняя ошибка"
// @Router /register [post]
func (h *UserHandler) PostRegister(c *gin.Context) {
	var req api.PostRegisterJSONBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(api.INVALIDREQUEST, "invalid request body"))
		return
	}

	if req.Role != api.PostRegisterJSONBodyRole(api.UserRoleAdmin) &&
		req.Role != api.PostRegisterJSONBodyRole(api.UserRoleUser) {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(api.INVALIDREQUEST, "role must be admin or user"))
		return
	}

	user, err := h.userService.Register(c.Request.Context(), string(req.Email), req.Password, string(req.Role))
	if err != nil {
		if errors.Is(err, service.ErrEmailExists) {
			c.JSON(http.StatusBadRequest, api.NewErrorResponse(api.INVALIDREQUEST, "email already taken"))
			return
		}
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(api.INTERNALERROR, "failed to register"))
		return
	}

	apiUser := api.User{
		Id:        user.ID,
		Email:     api.Email(user.Email),
		Role:      api.UserRole(user.Role),
		CreatedAt: &user.CreatedAt,
	}
	c.JSON(http.StatusCreated, gin.H{"user": apiUser})
}

// PostLogin Авторизация
// @Summary Авторизация
// @Description Авторизует пользователя по email и паролю, возвращает JWT.
// @Tags Auth
// @Accept json
// @Produce json
// @Param credentials body api.PostLoginJSONBody true "Учётные данные"
// @Success 200 {object} api.Token "JWT токен"
// @Failure 400 {object} api.ErrorResponse "Неверный запрос"
// @Failure 401 {object} api.ErrorResponse "Неверные учётные данные"
// @Failure 500 {object} api.ErrorResponse "Внутренняя ошибка"
// @Router /login [post]
func (h *UserHandler) PostLogin(c *gin.Context) {
	var req api.PostLoginJSONRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(api.INVALIDREQUEST, "invalid request body"))
		return
	}

	token, err := h.userService.Login(c.Request.Context(), string(req.Email), req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, api.NewErrorResponse(api.UNAUTHORIZED, "invalid email or password"))
			return
		}
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(api.INTERNALERROR, "failed to login"))
		return
	}

	c.JSON(http.StatusOK, api.Token{Token: token})
}

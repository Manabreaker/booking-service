package handlers

import (
	"booking-service/internal/api"
	"booking-service/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RoomHandler struct {
	roomService service.RoomServiceInterface
}

func NewRoomHandler(roomService service.RoomServiceInterface) *RoomHandler {
	return &RoomHandler{roomService: roomService}
}

// GetRoomsList Получение списка переговорок
// @Summary Список переговорок
// @Description Возвращает список всех переговорок. Доступно всем авторизованным пользователям.
// @Tags Rooms
// @Produce json
// @Success 200 {object} map[string][]api.Room "Список переговорок"
// @Failure 401 {object} api.ErrorResponse "Не авторизован"
// @Failure 500 {object} api.ErrorResponse "Внутренняя ошибка"
// @Security BearerAuth
// @Router /rooms/list [get]
func (h *RoomHandler) GetRoomsList(c *gin.Context) {
	ctx := c.Request.Context()
	rooms, err := h.roomService.GetAll(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(api.INTERNALERROR, "failed to fetch rooms"))
		return
	}

	apiRooms := make([]api.Room, len(rooms))
	for i, r := range rooms {
		apiRooms[i] = api.Room{
			Id:          r.ID,
			Name:        r.Name,
			Description: r.Description,
			Capacity:    r.Capacity,
			CreatedAt:   r.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{"rooms": apiRooms})
}

// PostRoomsCreate Создание переговорки
// @Summary Создать переговорку
// @Description Создаёт новую переговорку. Доступно только администратору.
// @Tags Rooms
// @Accept json
// @Produce json
// @Param room body api.PostRoomsCreateJSONRequestBody true "Данные переговорки"
// @Success 201 {object} map[string]api.Room "Созданная комната"
// @Failure 400 {object} api.ErrorResponse "Неверный запрос"
// @Failure 401 {object} api.ErrorResponse "Не авторизован"
// @Failure 403 {object} api.ErrorResponse "Доступ запрещён"
// @Failure 500 {object} api.ErrorResponse "Внутренняя ошибка"
// @Security BearerAuth
// @Router /rooms/create [post]
func (h *RoomHandler) PostRoomsCreate(c *gin.Context) {
	if !checkRole(c, api.UserRoleAdmin) {
		return
	}

	var req api.PostRoomsCreateJSONRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(api.INVALIDREQUEST, "invalid request body"))
		return
	}

	ctx := c.Request.Context()
	room, err := h.roomService.Create(ctx, req.Name, req.Description, req.Capacity)
	if err != nil {
		// log.Printf("Room creation error: %v", err)
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(api.INTERNALERROR, "failed to create room"))
		return
	}

	apiRoom := api.Room{
		Id:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   room.CreatedAt,
	}

	c.JSON(http.StatusCreated, gin.H{"room": apiRoom})
}

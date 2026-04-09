package handlers

import (
	"booking-service/internal/api"
	"booking-service/internal/service"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type SlotHandler struct {
	slotService service.SlotServiceInterface
}

func NewSlotHandler(slotService service.SlotServiceInterface) *SlotHandler {
	return &SlotHandler{slotService: slotService}
}

// GetRoomsRoomIdSlotsList Получение доступных слотов
// @Summary Список доступных слотов
// @Description Возвращает список слотов для переговорки на указанную дату, которые не заняты активными бронями.
// @Tags Slots
// @Produce json
// @Param roomId path string true "ID переговорки" format(uuid)
// @Param date query string true "Дата в формате YYYY-MM-DD" format(date)
// @Success 200 {object} map[string][]api.Slot "Список доступных слотов"
// @Failure 400 {object} api.ErrorResponse "Неверный запрос"
// @Failure 401 {object} api.ErrorResponse "Не авторизован"
// @Failure 404 {object} api.ErrorResponse "Переговорка не найдена"
// @Failure 500 {object} api.ErrorResponse "Внутренняя ошибка"
// @Security BearerAuth
// @Router /rooms/{roomId}/slots/list [get]
func (h *SlotHandler) GetRoomsRoomIdSlotsList(c *gin.Context, roomId api.RoomIdPath, params api.GetRoomsRoomIdSlotsListParams) {
	date := params.Date.Time

	ctx := c.Request.Context()
	slots, err := h.slotService.GetAvailable(ctx, roomId, date)
	if err != nil {
		if errors.Is(err, service.ErrRoomNotFound) {
			c.JSON(http.StatusNotFound, api.NewErrorResponse(api.ROOMNOTFOUND, "room not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(api.INTERNALERROR, "failed to fetch slots"))
		return
	}

	apiSlots := make([]api.Slot, len(slots))
	for i, s := range slots {
		apiSlots[i] = api.Slot{
			Id:     s.ID,
			RoomId: s.RoomID,
			Start:  s.StartTime,
			End:    s.EndTime,
		}
	}

	c.JSON(http.StatusOK, gin.H{"slots": apiSlots})
}

package handlers

import (
	"booking-service/internal/api"
	"booking-service/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ScheduleHandler struct {
	scheduleService service.ScheduleServiceInterface
	daysAhead       int
}

func NewScheduleHandler(scheduleService service.ScheduleServiceInterface, daysAhead int) *ScheduleHandler {
	return &ScheduleHandler{
		scheduleService: scheduleService,
		daysAhead:       daysAhead,
	}
}

// PostRoomsRoomIdScheduleCreate Создание расписания
// @Summary Создать расписание для переговорки
// @Description Создаёт расписание доступности переговорки. Доступно только администратору.
// @Tags Schedules
// @Accept json
// @Produce json
// @Param roomId path string true "ID переговорки" format(uuid)
// @Param schedule body api.Schedule true "Расписание"
// @Success 201 {object} map[string]api.Schedule "Созданное расписание"
// @Failure 400 {object} api.ErrorResponse "Неверный запрос"
// @Failure 401 {object} api.ErrorResponse "Не авторизован"
// @Failure 403 {object} api.ErrorResponse "Доступ запрещён"
// @Failure 404 {object} api.ErrorResponse "Переговорка не найдена"
// @Failure 409 {object} api.ErrorResponse "Расписание уже существует"
// @Failure 500 {object} api.ErrorResponse "Внутренняя ошибка"
// @Security BearerAuth
// @Router /rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) PostRoomsRoomIdScheduleCreate(c *gin.Context, roomId api.RoomIdPath) {
	if !checkRole(c, api.UserRoleAdmin) {
		return
	}

	var req api.PostRoomsRoomIdScheduleCreateJSONRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(api.INVALIDREQUEST, "invalid request body"))
		return
	}

	ctx := c.Request.Context()
	schedule, err := h.scheduleService.CreateSchedule(ctx, roomId, req.DaysOfWeek, req.StartTime, req.EndTime, h.daysAhead)
	if err != nil {
		switch err {
		case service.ErrInvalidDaysOfWeek:
			c.JSON(http.StatusBadRequest, api.NewErrorResponse(api.INVALIDREQUEST, "daysOfWeek must be between 1 and 7"))
		case service.ErrRoomNotFound:
			c.JSON(http.StatusNotFound, api.NewErrorResponse(api.ROOMNOTFOUND, "room not found"))
		case service.ErrScheduleAlreadyExists:
			c.JSON(http.StatusConflict, api.NewErrorResponse(api.SCHEDULEEXISTS, "schedule for this room already exists and cannot be changed"))
		default:
			c.JSON(http.StatusInternalServerError, api.NewErrorResponse(api.INTERNALERROR, "failed to create schedule"))
		}
		return
	}

	apiSchedule := api.Schedule{
		Id:         &schedule.ID,
		RoomId:     schedule.RoomID,
		DaysOfWeek: schedule.DaysOfWeek,
		StartTime:  schedule.StartTime,
		EndTime:    schedule.EndTime,
	}
	c.JSON(http.StatusCreated, gin.H{"schedule": apiSchedule})
}

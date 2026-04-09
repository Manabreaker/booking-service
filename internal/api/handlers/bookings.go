package handlers

import (
	"booking-service/internal/api"
	"booking-service/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BookingHandler struct {
	bookingService service.BookingServiceInterface
}

func NewBookingHandler(bookingService service.BookingServiceInterface) *BookingHandler {
	return &BookingHandler{bookingService: bookingService}
}

// PostBookingsCreate Создание брони
// @Summary Создать бронь
// @Description Создаёт бронь на слот. Доступно только пользователям (роль user).
// @Tags Bookings
// @Accept json
// @Produce json
// @Param booking body api.PostBookingsCreateJSONBody true "Данные брони"
// @Success 201 {object} map[string]api.Booking "Созданная бронь"
// @Failure 400 {object} api.ErrorResponse "Неверный запрос"
// @Failure 401 {object} api.ErrorResponse "Не авторизован"
// @Failure 403 {object} api.ErrorResponse "Доступ запрещён"
// @Failure 404 {object} api.ErrorResponse "Слот не найден"
// @Failure 409 {object} api.ErrorResponse "Слот уже забронирован"
// @Failure 500 {object} api.ErrorResponse "Внутренняя ошибка"
// @Security BearerAuth
// @Router /bookings/create [post]
func (h *BookingHandler) PostBookingsCreate(c *gin.Context) {
	if !checkRole(c, api.UserRoleUser) {
		return
	}

	var req api.PostBookingsCreateJSONRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, api.NewErrorResponse(api.INVALIDREQUEST, "invalid request body"))
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, api.NewErrorResponse(api.UNAUTHORIZED, "unauthorized"))
		return
	}
	uid := userID.(uuid.UUID)

	createConferenceLink := false
	if req.CreateConferenceLink != nil {
		createConferenceLink = *req.CreateConferenceLink
	}

	ctx := c.Request.Context()
	booking, err := h.bookingService.CreateBooking(ctx, uid, req.SlotId, createConferenceLink)
	if err != nil {
		switch err {
		case service.ErrSlotNotFound:
			c.JSON(http.StatusNotFound, api.NewErrorResponse(api.SLOTNOTFOUND, "slot not found"))
		case service.ErrSlotAlreadyBooked:
			c.JSON(http.StatusConflict, api.NewErrorResponse(api.SLOTALREADYBOOKED, "slot already booked"))
		case service.ErrSlotInPast:
			c.JSON(http.StatusBadRequest, api.NewErrorResponse(api.INVALIDREQUEST, "slot is in the past"))
		default:
			c.JSON(http.StatusInternalServerError, api.NewErrorResponse(api.INTERNALERROR, "failed to create booking"))
		}
		return
	}

	apiBooking := api.Booking{
		Id:             booking.ID,
		SlotId:         booking.SlotID,
		UserId:         booking.UserID,
		Status:         api.BookingStatus(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      &booking.CreatedAt,
	}

	c.JSON(http.StatusCreated, gin.H{"booking": apiBooking})
}

// GetBookingsList Список всех броней (только admin)
// @Summary Все брони
// @Description Возвращает список всех броней с пагинацией. Доступно только администратору.
// @Tags Bookings
// @Produce json
// @Param page query int false "Номер страницы" default(1) minimum(1)
// @Param pageSize query int false "Количество записей на странице" default(20) maximum(100) minimum(1)
// @Success 200 {object} map[string]interface{} "bookings: []api.Booking, pagination: api.Pagination"
// @Failure 400 {object} api.ErrorResponse "Неверный запрос"
// @Failure 401 {object} api.ErrorResponse "Не авторизован"
// @Failure 403 {object} api.ErrorResponse "Доступ запрещён"
// @Failure 500 {object} api.ErrorResponse "Внутренняя ошибка"
// @Security BearerAuth
// @Router /bookings/list [get]
func (h *BookingHandler) GetBookingsList(c *gin.Context, params api.GetBookingsListParams) {
	if !checkRole(c, api.UserRoleAdmin) {
		return
	}

	page := 1
	if params.Page != nil {
		page = *params.Page
	}
	pageSize := 20
	if params.PageSize != nil {
		pageSize = *params.PageSize
	}

	ctx := c.Request.Context()
	bookings, total, err := h.bookingService.ListAllBookings(ctx, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(api.INTERNALERROR, "failed to fetch bookings"))
		return
	}

	apiBookings := make([]api.Booking, len(bookings))
	for i, b := range bookings {
		apiBookings[i] = api.Booking{
			Id:             b.ID,
			SlotId:         b.SlotID,
			UserId:         b.UserID,
			Status:         api.BookingStatus(b.Status),
			ConferenceLink: b.ConferenceLink,
			CreatedAt:      &b.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"bookings": apiBookings,
		"pagination": api.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	})
}

// PostBookingsBookingIdCancel Отмена брони
// @Summary Отменить бронь
// @Description Отменяет бронь по её ID. Доступно только владельцу брони.
// @Tags Bookings
// @Produce json
// @Param bookingId path string true "ID брони" format(uuid)
// @Success 200 {object} map[string]api.Booking "Обновлённая бронь (статус cancelled)"
// @Failure 401 {object} api.ErrorResponse "Не авторизован"
// @Failure 403 {object} api.ErrorResponse "Доступ запрещён"
// @Failure 404 {object} api.ErrorResponse "Бронь не найдена"
// @Failure 500 {object} api.ErrorResponse "Внутренняя ошибка"
// @Security BearerAuth
// @Router /bookings/{bookingId}/cancel [post]
func (h *BookingHandler) PostBookingsBookingIdCancel(c *gin.Context, bookingId api.BookingIdPath) {
	if !checkRole(c, api.UserRoleUser) {
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, api.NewErrorResponse(api.UNAUTHORIZED, "unauthorized"))
		return
	}
	uid := userID.(uuid.UUID)

	ctx := c.Request.Context()
	booking, err := h.bookingService.CancelBooking(ctx, uid, bookingId)
	if err != nil {
		switch err {
		case service.ErrBookingNotFound:
			c.JSON(http.StatusNotFound, api.NewErrorResponse(api.BOOKINGNOTFOUND, "booking not found"))
		case service.ErrForbidden:
			c.JSON(http.StatusForbidden, api.NewErrorResponse(api.FORBIDDEN, "cannot cancel another user's booking"))
		default:
			c.JSON(http.StatusInternalServerError, api.NewErrorResponse(api.INTERNALERROR, "failed to cancel booking"))
		}
		return
	}

	apiBooking := api.Booking{
		Id:             booking.ID,
		SlotId:         booking.SlotID,
		UserId:         booking.UserID,
		Status:         api.BookingStatus(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      &booking.CreatedAt,
	}

	c.JSON(http.StatusOK, gin.H{"booking": apiBooking})
}

// GetBookingsMy Список броней текущего пользователя
// @Summary Мои брони
// @Description Возвращает список будущих броней текущего пользователя.
// @Tags Bookings
// @Produce json
// @Success 200 {object} map[string][]api.Booking "Список броней"
// @Failure 401 {object} api.ErrorResponse "Не авторизован"
// @Failure 403 {object} api.ErrorResponse "Доступ запрещён"
// @Failure 500 {object} api.ErrorResponse "Внутренняя ошибка"
// @Security BearerAuth
// @Router /bookings/my [get]
func (h *BookingHandler) GetBookingsMy(c *gin.Context) {
	if !checkRole(c, api.UserRoleUser) {
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, api.NewErrorResponse(api.UNAUTHORIZED, "unauthorized"))
		return
	}
	uid := userID.(uuid.UUID)

	ctx := c.Request.Context()
	bookings, err := h.bookingService.ListUserBookings(ctx, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.NewErrorResponse(api.INTERNALERROR, "failed to fetch bookings"))
		return
	}

	apiBookings := make([]api.Booking, len(bookings))
	for i, b := range bookings {
		apiBookings[i] = api.Booking{
			Id:             b.ID,
			SlotId:         b.SlotID,
			UserId:         b.UserID,
			Status:         api.BookingStatus(b.Status),
			ConferenceLink: b.ConferenceLink,
			CreatedAt:      &b.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{"bookings": apiBookings})
}

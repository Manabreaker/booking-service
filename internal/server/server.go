package server

import (
	"booking-service/internal/api"
	"booking-service/internal/api/handlers"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Server struct {
	bookingHandler  *handlers.BookingHandler
	roomHandler     *handlers.RoomHandler
	scheduleHandler *handlers.ScheduleHandler
	slotHandler     *handlers.SlotHandler

	dummyLoginHandler gin.HandlerFunc
}

func NewServer(
	bookingHandler *handlers.BookingHandler,
	roomHandler *handlers.RoomHandler,
	scheduleHandler *handlers.ScheduleHandler,
	slotHandler *handlers.SlotHandler,
	dummyLoginHandler gin.HandlerFunc,
) *Server {
	return &Server{
		bookingHandler:    bookingHandler,
		roomHandler:       roomHandler,
		scheduleHandler:   scheduleHandler,
		slotHandler:       slotHandler,
		dummyLoginHandler: dummyLoginHandler,
	}
}

func (s *Server) PostBookingsCreate(c *gin.Context) {
	s.bookingHandler.PostBookingsCreate(c)
}
func (s *Server) GetBookingsList(c *gin.Context, params api.GetBookingsListParams) {
	s.bookingHandler.GetBookingsList(c, params)
}
func (s *Server) GetBookingsMy(c *gin.Context) {
	s.bookingHandler.GetBookingsMy(c)
}
func (s *Server) PostBookingsBookingIdCancel(c *gin.Context, bookingId api.BookingIdPath) {
	s.bookingHandler.PostBookingsBookingIdCancel(c, bookingId)
}
func (s *Server) PostDummyLogin(c *gin.Context) {
	s.dummyLoginHandler(c)
}

// Дополнительные методы (заглушки)
func (s *Server) PostLogin(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.NewErrorResponse(api.INTERNALERROR, "not implemented"))
}
func (s *Server) PostRegister(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.NewErrorResponse(api.INTERNALERROR, "not implemented"))
}

func (s *Server) PostRoomsCreate(c *gin.Context) {
	s.roomHandler.PostRoomsCreate(c)
}
func (s *Server) GetRoomsList(c *gin.Context) {
	s.roomHandler.GetRoomsList(c)
}
func (s *Server) PostRoomsRoomIdScheduleCreate(c *gin.Context, roomId api.RoomIdPath) {
	s.scheduleHandler.PostRoomsRoomIdScheduleCreate(c, roomId)
}
func (s *Server) GetRoomsRoomIdSlotsList(c *gin.Context, roomId api.RoomIdPath, params api.GetRoomsRoomIdSlotsListParams) {
	s.slotHandler.GetRoomsRoomIdSlotsList(c, roomId, params)
}

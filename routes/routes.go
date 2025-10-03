package routes

import (
	"eventBooking/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)
	server.GET("/event/:id", getEvent)

	server.PUT("/event/:id", middleware.Authenticate, updateEvent)
	server.POST("/add-event", middleware.Authenticate, createEvent)
	server.DELETE("/event/:id", middleware.Authenticate, deleteEvent)
	server.POST("/events/:id/register", middleware.Authenticate, registerForEvent)
	server.DELETE("/events/:id/register", middleware.Authenticate, cancelRegistration)

	server.POST("/signup", signup)
	server.POST("/login", login)
}

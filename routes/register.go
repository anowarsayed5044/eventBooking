package routes

import (
	"eventBooking/models"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func registerForEvent(c *gin.Context) {
	userID := c.GetInt("userId")
	eventId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fmt.Printf("%v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not process your request",
		})
		return
	}

	event, err := models.GetEventById(int(eventId))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Event not found",
		})
		return
	}

	err = event.Register(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not register the user to selected event",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "User registered successfully",
	})
}

func cancelRegistration(c *gin.Context) {
	userID := c.GetInt("userId")
	eventId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fmt.Printf("%v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not process your request",
		})
		return
	}
	var event models.Event
	event.ID = int(eventId)
	err = event.CancelRegistration(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not cancel registration",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Registration cancelled successfully",
	})
}

package routes

import (
	"eventBooking/models"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func getEvents(c *gin.Context) {
	events, err := models.GetAllEvents()
	if err != nil {
		fmt.Printf("%v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not get events",
		})
		return
	}
	c.JSON(200, events)
}

func getEvent(c *gin.Context) {
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fmt.Printf("%v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not process your request",
		})
		return
	}
	event, err := models.GetEventById(int(eventID))
	c.JSON(200, gin.H{
		"event":   event,
		"message": "Event Fetched Successfully",
	})
}

func createEvent(c *gin.Context) {
	var event models.Event
	err := c.ShouldBindJSON(&event)
	if err != nil {
		fmt.Printf("%v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not process your request",
		})
		return
	}
	userId := c.GetInt("userId")
	event.UserId = userId
	event.DateTime = time.Now()

	err = event.Save()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not create event",
		})
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Event created successfully",
		"event":   event,
	})
}

func updateEvent(c *gin.Context) {
	eventId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fmt.Printf("%v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not process your request",
		})
		return
	}

	userId := c.GetInt("userId")
	event, err := models.GetEventById(int(eventId))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not find event with the event id",
		})
		return
	}
	if userId != event.UserId {
		c.JSON(200, gin.H{
			"message": "You are not authorized to update the event",
		})
		return
	}

	var updatedEvent models.Event
	err = c.ShouldBindJSON(&updatedEvent)
	if err != nil {
		fmt.Printf("%v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not process your request",
		})
		return
	}
	updatedEvent.ID = int(eventId)
	err = updatedEvent.Update()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not update event",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Event updated successfully",
	})
}

func deleteEvent(c *gin.Context) {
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
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not find event with the event id",
		})
		return
	}
	userId := c.GetInt("userId")
	if userId != event.UserId {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "You are not authorized to delete the event",
		})
		return
	}
	err = event.Delete()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not delete event",
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Event deleted successfully",
	})
}

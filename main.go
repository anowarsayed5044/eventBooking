package main

import (
	"eventBooking/db"
	"eventBooking/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)

	err := server.Run(":3001")
	if err != nil {
		return
	}
}

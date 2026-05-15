package main

import (
	"backend-assignment/database"
	"backend-assignment/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	database.ConnectDB()

	routes.SetupRoutes(r)

	r.Run(":8080")
}

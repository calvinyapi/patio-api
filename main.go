package main

import (
	"github.com/calvinyapi/patio-api/database"
	"github.com/calvinyapi/patio-api/handlers"

	"github.com/gin-gonic/gin"
)

// EmailRequest représente le corps JSON attendu pour la recherche par email
type EmailRequest struct {
	Email string `json:"email" example:"user@example.com"`
}

func main() {
	database.ConnectionDB()
	defer database.Pool.Close()

	r := gin.Default()

	// Routes Users
	users := r.Group("/users")
	{
		users.GET("/get-user-info-by-email", handlers.GetUserByEmailHandler)
		users.GET("/get-location-by-userid", handlers.GetUserLocationsByUserIdHandler)
		users.GET("/get-user-info-by-cameraid", handlers.GetUserByCameraIDHandler)
		users.POST("/create-user", handlers.CreateUserHandler)
	}

	cameras := r.Group("/cameras")
	{
		cameras.POST("/create_camera", handlers.CreateCameraHandler)

	}

	r.Run() // listen and serve on 0.0.0.0:8080

}

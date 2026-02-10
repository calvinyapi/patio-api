package handlers

import (
	"fmt"
	"net/http"

	"github.com/calvinyapi/patio-api/database"

	"github.com/gin-gonic/gin"
)

func GetUserByEmailHandler(c *gin.Context) {
	user, err := database.GetUserInformationsByMail(c.Query("email"))
	locations, err := database.GetUserLocationsByMail(c.Query("email"))

	if err != nil {
		c.JSON(404, gin.H{
			"error": "User not found",
		})
		return
	}

	fmt.Println("Endpoint /get-user-info-by-email hit with email:", c.Query("email"))
	c.JSON(http.StatusOK, gin.H{
		"id":           user.ID,
		"username":     user.Username,
		"email":        user.Email,
		"passwordHash": user.PasswordHash,
		"createdAt":    user.CreatedAt,
		"locations":    locations,
	})

}

func CreateUserHandler(c *gin.Context) {
	user, err := database.CreateUser(c.PostForm("username"), c.PostForm("email"), c.PostForm("passwordHash"))
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":           user.ID,
		"username":     user.Username,
		"email":        user.Email,
		"passwordHash": user.PasswordHash,
	})
}

func GetUserLocationsByUserIdHandler(c *gin.Context) {
	locations, err := database.GetUserLocationsByMail(c.Query("email"))
	if err != nil {
		c.JSON(404, gin.H{
			"error": "Locations not found for user",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"locations": locations,
	})
}

func GetUserByCameraIDHandler(c *gin.Context) {
	user, err := database.GetOwnerByCameraID(c.Query("camera_id"))
	if err != nil {
		c.JSON(404, gin.H{
			"error": "User not found for camera",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":           user.ID,
		"username":     user.Username,
		"email":        user.Email,
		"passwordHash": user.PasswordHash,
		"locations":    user.Locations,
	})
}

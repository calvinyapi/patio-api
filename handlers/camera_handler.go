package handlers

import (
	"github.com/calvinyapi/patio-api/database"

	"github.com/gin-gonic/gin"
)

func CreateCameraHandler(c *gin.Context) {
	_, err := database.CreateCamera(
		c.PostForm("location_id"),
		c.PostForm("name"),
		c.PostForm("rtsp_url"),
		c.PostForm("is_active") == "true",
		c.PostForm("status"),
	)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "Camera created successfully"})
}

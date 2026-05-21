package controllers

import (
	"itips-go-demo/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAllScreens(c *gin.Context) {
	screen := &models.Screen{}

	screens, err := screen.GetAllScreens()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err})
	}

	allScreens := map[string][]models.Screen{
		"all_screens": screens,
	}

	c.JSON(http.StatusOK, allScreens)
}

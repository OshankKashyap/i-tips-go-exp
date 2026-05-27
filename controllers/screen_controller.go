package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"itips-go-demo/models"
)

// GetAllScreens retrieves all screens from the database and returns them as JSON.
func GetAllScreens(c *gin.Context) {
	screen := &models.Screen{}
	screens, err := screen.GetAllScreens()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err})
		return
	}

	allScreens := map[string][]models.Screen{
		"all_screens": screens,
	}

	c.JSON(http.StatusOK, allScreens)
}

// GetScreenByID retrieves a single screen by its ID and returns it as JSON.
func GetScreenByID(c *gin.Context) {
	screen := &models.Screen{}

	screenID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id should be an integer"})
		return
	}

	screen.ID = screenID
	if err = screen.GetScreenByID(); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "screen not found"})
		return
	}

	c.JSON(http.StatusOK, screen)
}

// CreateScreen binds JSON input to a Screen struct, creates it in the database,
// and returns a success message.
func CreateScreen(c *gin.Context) {
	screen := &models.Screen{}

	if err := c.ShouldBindJSON(screen); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := screen.CreateScreen(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error creating screen"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "screen created successfully"})
}

// DeleteScreen deletes a screen by its ID and returns a success message.
func DeleteScreen(c *gin.Context) {
	screen := &models.Screen{}

	screenID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id should be an integer"})
		return
	}

	screen.ID = screenID
	if err = screen.DeleteScreen(); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "screen not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "screen deleted successfully"})
}

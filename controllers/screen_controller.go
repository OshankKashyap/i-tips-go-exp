// Package controllers provides HTTP handler functions for the screen resource.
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

	screens, err := screen.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"all_screens": screens})
}

// GetScreenByID retrieves a single screen by its ID and returns it as JSON.
// Returns 400 if the ID is not a valid integer, or 404 if no screen is found.
func GetScreenByID(c *gin.Context) {
	screenID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id should be an integer"})
		return
	}

	screen := &models.Screen{ID: screenID}
	if err = screen.GetByID(); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "screen not found"})
		return
	}

	c.JSON(http.StatusOK, screen)
}

// CreateScreen binds JSON input to a Screen model, persists it to the database,
// and returns 201 Created on success.
func CreateScreen(c *gin.Context) {
	screen := &models.Screen{}

	if err := c.ShouldBindJSON(screen); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := screen.Create(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error creating screen"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "screen created successfully"})
}

// DeleteScreen removes a screen by its ID from the database.
// Returns 400 if the ID is not a valid integer, or 404 if no screen is found.
func DeleteScreen(c *gin.Context) {
	screenID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id should be an integer"})
		return
	}

	screen := &models.Screen{ID: screenID}
	if err = screen.Delete(); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "screen not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "screen deleted successfully"})
}

// Package controllers provides HTTP handler functions for the modules API.
package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"itips-go-demo/models"
)

// CreateModule handles POST requests to create a new module.
// It binds the request body to a Module model and persists it.
func CreateModule(c *gin.Context) {
	module := &models.Module{}

	if err := c.ShouldBindJSON(module); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if err := module.Create(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "module created successfully"})
}

// GetModuleByID handles GET requests to retrieve a single module by its ID.
// It expects an integer "id" path parameter.
func GetModuleByID(c *gin.Context) {
	moduleID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid module id"})
		return
	}

	module := &models.Module{ID: moduleID}
	if err := module.GetByID(); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "module not found"})
		return
	}

	c.JSON(http.StatusOK, module)
}

// GetAllModules handles GET requests to retrieve all modules.
func GetAllModules(c *gin.Context) {
	module := &models.Module{}

	modules, err := module.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch modules"})
		return
	}

	c.JSON(http.StatusOK, modules)
}

// DeleteModule handles DELETE requests to remove a module by its ID.
// It expects an integer "id" path parameter.
func DeleteModule(c *gin.Context) {
	moduleID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id should be an integer"})
		return
	}

	module := &models.Module{ID: moduleID}
	if err := module.Delete(); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "module not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "module deleted successfully"})
}

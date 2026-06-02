package controllers

import (
	"itips-go-demo/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateRelation(c *gin.Context) {
	moduleRelation := &models.ModuleRelation{}

	if err := c.ShouldBindJSON(moduleRelation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// Validate all fields
	if moduleRelation.Children == nil && moduleRelation.Parent == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if err := moduleRelation.CreateModuleRelation(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "module relation created successfully"})
}

package routes

import (
	"itips-go-demo/controllers"

	"github.com/gin-gonic/gin"
)

// ScreenRoutes registers all screen-related routes under the given router group.
func ScreenRoutes(rg *gin.RouterGroup) {
	screen := rg.Group("/screen")

	screen.GET("/all", controllers.GetAllScreens)
	screen.GET("/:id", controllers.GetScreenByID)
	screen.POST("/create", controllers.CreateScreen)
	screen.DELETE("/:id", controllers.DeleteScreen)
}

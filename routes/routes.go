package routes

import (
	"itips-go-demo/controllers"

	"github.com/gin-gonic/gin"
)

func ScreensRoutes(rg *gin.RouterGroup) {
	screen := rg.Group("/screen")

	screen.GET("/all", controllers.GetAllScreens)
}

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

func ModuleRoutes(rg *gin.RouterGroup) {
	module := rg.Group("/module")

	module.GET("/all", controllers.GetAllModules)
	module.GET("/:id", controllers.GetModuleByID)
	module.POST("/create", controllers.CreateModule)
	module.DELETE("/:id", controllers.DeleteModule)
}

func RelationsRoutes(rg *gin.RouterGroup) {
	relations := rg.Group("/relations")

	// relations.GET("/all", controllers.GetAllRelations)
	// relations.GET("/:id", controllers.GetRelationByID)
	relations.POST("/create", controllers.CreateRelation)
	// relations.DELETE("/:id", controllers.DeleteRelation)
}

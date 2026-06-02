package main

import (
	"itips-go-demo/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	v1 := router.Group("/api/v1")
	routes.ScreenRoutes(v1)
	routes.ModuleRoutes(v1)
	routes.RelationsRoutes(v1)

	router.Run(":8080")
}

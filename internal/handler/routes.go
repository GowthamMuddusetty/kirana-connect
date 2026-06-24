package handler

import "github.com/gin-gonic/gin"

func SetupRoutes(router *gin.Engine, groceryHandler *GroceryHandler) {
	g := router.Group("/grocery")
	{
		g.POST("/add", groceryHandler.AddGrocery)
		g.GET("/list", groceryHandler.GetGroceryList)
		g.GET("/:id", groceryHandler.GetGroceryByID)
		g.PATCH("/:id", groceryHandler.UpdateGrocery)
		g.DELETE("/:id", groceryHandler.DeleteGrocery)
	}
}

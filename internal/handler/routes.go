package handler

import "github.com/gin-gonic/gin"

func SetupRoutes(router *gin.Engine, groceryHandler *GroceryHandler, userHandler *UserHandler) {
	g := router.Group("/grocery")
	{
		g.POST("/add", groceryHandler.AddGrocery)
		g.GET("/list", groceryHandler.GetGroceryList)
		g.GET("/:id", groceryHandler.GetGroceryByID)
		g.PATCH("/:id", groceryHandler.UpdateGrocery)
		g.DELETE("/:id", groceryHandler.DeleteGrocery)
	}

	u := router.Group("/user")
	{
		u.POST("/add", userHandler.CreateUser)
		u.GET("/list", userHandler.GetAllUsers)
		u.GET("/:id", userHandler.GetUserByID)
		u.PATCH("/:id", userHandler.UpdateUser)
		u.DELETE("/:id", userHandler.DeleteUser)
	}
}

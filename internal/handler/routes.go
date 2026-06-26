package handler

import (
	"github.com/GowthamMuddusetty/grocery_shop/internal/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, groceryHandler *GroceryHandler, userHandler *UserHandler) {
	g := router.Group("/grocery")
	g.Use(middleware.AuthMiddleware())
	{
		g.POST("/add", groceryHandler.AddGrocery)
		g.GET("/list", groceryHandler.GetGroceryList)
		g.GET("/:id", groceryHandler.GetGroceryByID)
		g.PATCH("/:id", groceryHandler.UpdateGrocery)
		g.DELETE("/:id", groceryHandler.DeleteGrocery)
	}

	auth := router.Group("/auth")
	{
		auth.POST("/register", userHandler.CreateUser)
		auth.POST("/login", userHandler.Login)
	}

	u := router.Group("/user")
	u.Use(middleware.AuthMiddleware())
	{
		u.GET("/list", userHandler.GetAllUsers)
		u.GET("/me", userHandler.GetUserByID)
		u.PATCH("/me", userHandler.UpdateUser)
		u.DELETE("/me", userHandler.DeleteUser)
	}
}

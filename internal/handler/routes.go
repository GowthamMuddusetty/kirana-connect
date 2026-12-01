package handler

import (
	"github.com/GowthamMuddusetty/kirana-connect/internal/middleware"
	sessionrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/session"
	userrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/user"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	groceryHandler *GroceryHandler,
	userHandler *UserHandler,
	userRepo userrepo.RepositoryInterface,
	sessionRepo sessionrepo.SessionRepositoryInterface,
) {
	v1 := router.Group("/api/v1")

	// Public routes
	auth := v1.Group("/auth")
	{
		auth.POST("/register", userHandler.Register)
		auth.POST("/login", userHandler.Login)
		auth.POST("/refresh", userHandler.Refresh)
		auth.POST("/logout", userHandler.Logout)
	}

	// Protected routes
	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware(userRepo, sessionRepo))

	// User routes
	users := protected.Group("/users")
	{
		users.GET("/me", userHandler.GetUserByID)
		users.PATCH("/me", userHandler.UpdateUser)
		users.DELETE("/me", userHandler.DeleteUser)
	}

	// Grocery routes
	groceries := protected.Group("/groceries")
	{
		groceries.POST("", groceryHandler.AddGrocery)
		groceries.GET("", groceryHandler.GetGroceryList)
		groceries.GET("/:id", groceryHandler.GetGroceryByID)
		groceries.PATCH("/:id", groceryHandler.UpdateGrocery)
		groceries.DELETE("/:id", groceryHandler.DeleteGrocery)
	}
}

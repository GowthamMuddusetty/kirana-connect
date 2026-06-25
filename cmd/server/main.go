package main

import (
	"github.com/GowthamMuddusetty/grocery_shop/cors"
	"github.com/GowthamMuddusetty/grocery_shop/internal/config"
	"github.com/GowthamMuddusetty/grocery_shop/internal/database"
	"github.com/GowthamMuddusetty/grocery_shop/migrations"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/logger"

	// gqlserver "github.com/GowthamMuddusetty/grocery_shop/internal/gqlServer"

	"github.com/GowthamMuddusetty/grocery_shop/internal/handler"
	grocerylist "github.com/GowthamMuddusetty/grocery_shop/internal/repo/grocery_list"
	userrepo "github.com/GowthamMuddusetty/grocery_shop/internal/repo/user"
	grocery_service "github.com/GowthamMuddusetty/grocery_shop/internal/service/grocery_list"
	user_service "github.com/GowthamMuddusetty/grocery_shop/internal/service/user"

	"github.com/gin-gonic/gin"
)

func getGroceryService() *grocery_service.GroceryListService {
	groceryRepo := &grocerylist.GroceryRepository{DB: database.GetClient()}
	return &grocery_service.GroceryListService{GroceryRepo: groceryRepo}
}

func getUserService() *user_service.UserService {
	uRepo := &userrepo.UserRepository{DB: database.GetClient()}
	return &user_service.UserService{UserRepo: uRepo}
}

func main() {
	config.LoadConfig()

	err := database.Connect()
	if err != nil {
		logger.Logger.Error("Error while connecting to database")
		return
	}

	migrations.RunMigrations()

	// go gqlserver.StartServer()

	router := gin.Default()
	cors.ApplyCORS(router)

	groceryHandler := handler.NewGroceryHandler(getGroceryService())
	userHandler := handler.NewUserHandler(getUserService())
	handler.SetupRoutes(router, groceryHandler, userHandler)

	port := config.Config.AppPort
	logger.Logger.Info("Grocery API Server running on :8080")
	if err := router.Run(":" + port); err != nil {
		logger.Logger.Fatalf("Failed to start server: %v", err)
	}
}

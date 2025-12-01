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
	grocery_service "github.com/GowthamMuddusetty/grocery_shop/internal/service/grocery_list"

	"github.com/gin-gonic/gin"
)

func getService() *grocery_service.GroceryListService {
	groceryRepo := &grocerylist.GroceryRepository{DB: database.GetClient()}
	return &grocery_service.GroceryListService{GroceryRepo: groceryRepo}
}

func main() {
	config.LoadConfig()

	err := database.Connect()
	if err != nil {
		logger.Logger.Println("Error while connecting to database")
		return
	}

	migrations.RunMigrations()

	// Start gql server in a separate goroutine
	// go gqlserver.StartServer()

	router := gin.Default()
	cors.ApplyCORS(router)

	groceryHandler := handler.NewGroceryHandler(getService())
	handler.SetupRoutes(router, groceryHandler)

	// Start the server on port 8080
	port := config.Config.AppPort
	logger.Logger.Println("Grocery API Server running on :8080")
	if err := router.Run(":" + port); err != nil {
		logger.Logger.Fatal("Failed to start server:", err)
	}
}

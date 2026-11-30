package main

import (
	"github.com/GowthamMuddusetty/grocery_shop/cors"
	"github.com/GowthamMuddusetty/grocery_shop/internal/config"
	"github.com/GowthamMuddusetty/grocery_shop/internal/database"
	"github.com/GowthamMuddusetty/grocery_shop/internal/infra"
	refreshtokenrepo "github.com/GowthamMuddusetty/grocery_shop/internal/repo/refresh_token"
	sessionrepo "github.com/GowthamMuddusetty/grocery_shop/internal/repo/session"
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

	userRepo := &userrepo.UserRepository{DB: database.GetClient()}
	groceryRepo := &grocerylist.GroceryRepository{DB: database.GetClient()}
	refreshTokenRepo := refreshtokenrepo.NewRepository(database.GetClient())
	sessionRepo := sessionrepo.NewRepository(database.GetClient())
	txManager := infra.NewTransactionManager(database.GetClient())

	userService := user_service.NewUserService(
		userRepo,
		refreshTokenRepo,
		sessionRepo,
		txManager,
	)
	groceryService := grocery_service.NewGroceryListService(groceryRepo)

	groceryHandler := handler.NewGroceryHandler(groceryService)
	userHandler := handler.NewUserHandler(userService)

	handler.SetupRoutes(router, groceryHandler, userHandler, userRepo)

	port := config.Config.AppPort
	logger.Logger.Infof("KiranaConnect API Server running on :%s", port)
	if err := router.Run(":" + port); err != nil {
		logger.Logger.Fatalf("Failed to start server: %v", err)
	}
}

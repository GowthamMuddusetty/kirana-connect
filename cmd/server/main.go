package main

import (
	"github.com/GowthamMuddusetty/kirana-connect/cors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	"github.com/GowthamMuddusetty/kirana-connect/internal/database"
	"github.com/GowthamMuddusetty/kirana-connect/internal/infra"
	refreshtokenrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/refresh_token"
	sessionrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/session"
	"github.com/GowthamMuddusetty/kirana-connect/internal/swaggerui"
	"github.com/GowthamMuddusetty/kirana-connect/migrations"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"

	// gqlserver "github.com/GowthamMuddusetty/kirana-connect/internal/gqlServer"

	"github.com/GowthamMuddusetty/kirana-connect/internal/handler"
	grocerylist "github.com/GowthamMuddusetty/kirana-connect/internal/repo/grocery_list"
	userrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/user"
	grocery_service "github.com/GowthamMuddusetty/kirana-connect/internal/service/grocery_list"
	user_service "github.com/GowthamMuddusetty/kirana-connect/internal/service/user"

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
	swaggerui.Register(router, config.Config.SwaggerEnabled)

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
	groceryService := grocery_service.NewGroceryListService(groceryRepo, txManager)

	groceryHandler := handler.NewGroceryHandler(groceryService)
	userHandler := handler.NewUserHandler(userService)

	handler.SetupRoutes(router, groceryHandler, userHandler, userRepo, sessionRepo)

	port := config.Config.AppPort
	logger.Logger.Infof("KiranaConnect API Server running on :%s", port)
	if err := router.Run(":" + port); err != nil {
		logger.Logger.Fatalf("Failed to start server: %v", err)
	}
}

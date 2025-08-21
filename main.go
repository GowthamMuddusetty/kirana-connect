package main

import (
	"github.com/GowthamMuddusetty/grocery_shop/cors" 
	"github.com/GowthamMuddusetty/grocery_shop/database"
	// gqlserver "github.com/GowthamMuddusetty/grocery_shop/gqlServer"
	grocerylist "github.com/GowthamMuddusetty/grocery_shop/repo/grocery_list"
	"github.com/GowthamMuddusetty/grocery_shop/resource"
	grocery_service "github.com/GowthamMuddusetty/grocery_shop/service/grocery_list"
	"log"

	"github.com/gin-gonic/gin"
)

func getService() *grocery_service.GroceryListService {
	groceryRepo := &grocerylist.GroceryRepository{DB: database.GetClinet()}
	return &grocery_service.GroceryListService{GroceryRepo: groceryRepo}
}
func main() {
	err := database.Connect()
	if err != nil {
		log.Println("Error while connecting to database")
		return
	}

	// Start gql server in a separate goroutine
	// go gqlserver.StartServer()

	router := gin.Default()
	cors.ApplyCORS(router)
	tempResource := &resource.Resource{}
	tempResource.Inject(getService())
	tempResource.SetupRoutes(router)

	// Start the server on port 8080
	log.Println("Server running on :8080")
	if err := router.Run(":1305"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

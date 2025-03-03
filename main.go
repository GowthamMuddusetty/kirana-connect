package main

import (
	"grocery/cors" // Import your CORS package
	"grocery/database"
	grocerylist "grocery/repo/grocery_list"
	"grocery/resource"
	grocery_service "grocery/service/grocery_list"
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

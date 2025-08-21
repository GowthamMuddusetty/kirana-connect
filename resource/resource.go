package resource

import (
	"database/sql"
	"fmt"
	"github.com/GowthamMuddusetty/grocery_shop/common"
	"github.com/GowthamMuddusetty/grocery_shop/database"
	grocery_service "github.com/GowthamMuddusetty/grocery_shop/service/grocery_list"
	"github.com/GowthamMuddusetty/grocery_shop/types"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

type Resource struct {
	Grocery grocery_service.GroceryServiceInterface
}

func (r *Resource) Inject(Grocery grocery_service.GroceryServiceInterface) {
	r.Grocery = Grocery
}

func Recover(context *gin.Context, tx *sql.Tx) {
	if r := recover(); r != nil {
		fmt.Println("Recovered from panic:", r)
		common.Logger.Println("Stack Trace:\n", string(debug.Stack()))
		tx.Rollback()
		context.JSON(500, gin.H{"error": common.HTTPResponse{Msg: "Internal Server Error", Status: 500, Data: nil, TotalCount: 0}})
	}
}

func HandleTransaction(status, expectedStatus int, tx *sql.Tx) {
	if status == expectedStatus {
		tx.Commit()
	} else {
		tx.Rollback()
	}
}

func BeginTransaction(context *gin.Context) *sql.Tx {
	tx, err := database.GetClinet().BeginTx(context, nil)
	if err != nil {
		panic(err)
	}
	return tx
}

func (r *Resource) AddGrocery(c *gin.Context) {
	common.Logger.Println("Got Request For AddGrocery")
	tx := BeginTransaction(c)
	defer Recover(c, tx)
	var grocery_item types.GroceryItem
	if err := c.ShouldBindJSON(&grocery_item); err != nil {
		c.JSON(400, common.HTTPResponse{Msg: err.Error(), Status: 400, Data: nil, TotalCount: 0})
		return
	}
	response := r.Grocery.AddGrocery(grocery_item, tx)
	HandleTransaction(response.Status, 201, tx)
	c.JSON(response.Status, response)
}

func (r *Resource) GetGrocery(c *gin.Context) {
	common.Logger.Println("Got Request For GetGrocery")
	tx := BeginTransaction(c)
	defer Recover(c, tx)
	response := r.Grocery.GetGroceryList(tx)
	HandleTransaction(response.Status, 200, tx)
	c.JSON(response.Status, response)
}

func (r *Resource) GetGroceryById(c *gin.Context) {
	common.Logger.Println("Got Request For GetGroceryById")
	tx := BeginTransaction(c)
	defer Recover(c, tx)
	grocery_id := c.Param("id")
	response := r.Grocery.GetGroceryById(grocery_id, tx)
	c.JSON(response.Status, response)
}

func (r *Resource) UpdateGrocery(c *gin.Context) {
	common.Logger.Println("Got Request For UpdateGrocery")
	tx := BeginTransaction(c)
	defer Recover(c, tx)
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(400, common.HTTPResponse{Msg: err.Error(), Status: 400, Data: nil, TotalCount: 0})
		return
	}
	grocery_id := c.Param("id")
	response := r.Grocery.UpdateGrocery(grocery_id, payload, tx)
	HandleTransaction(response.Status, 200, tx)
	c.JSON(response.Status, response)
}

func (r *Resource) SetupRoutes(router *gin.Engine) {
	api := router.Group("/grocery")
	{
		api.POST("/add", r.AddGrocery)
		api.GET("/list", r.GetGrocery)
		api.GET("/:id", r.GetGroceryById)
		api.PATCH("/:id", r.UpdateGrocery)
	}
}

package resource

import (
	"grocery/common"
	"grocery/service"

	"github.com/gin-gonic/gin"
)

type Resource struct {
	Grocery service.GroceryServiceInterface
}

func (r *Resource) Inject(Grocery service.GroceryServiceInterface){
	r.Grocery = Grocery
}

func (r *Resource) AddGroceryHandler(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(400, common.HTTPResponse{Msg: err.Error(), Status: 400, Data: nil, TotalCount: 0})
		return
	}
	response := r.Grocery.AddGrocery(payload)
	c.JSON(response.Status, response)
}

func (r *Resource) GetGroceryListHandler(c *gin.Context) {
	response := r.Grocery.GetGroceryList()
	c.JSON(response.Status, response)
}

func (r *Resource) SetupRoutes(router *gin.Engine) {
	api := router.Group("/grocery")
	{
		api.POST("/add", r.AddGroceryHandler)
		api.GET("/list", r.GetGroceryListHandler)
	}
}

package graph

import (
	grocerylist "github.com/GowthamMuddusetty/kirana-connect/internal/repo/grocery_list"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	GroceryRepo grocerylist.RepositoryInterface
}

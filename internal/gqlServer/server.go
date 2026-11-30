package gqlserver

import (
	"net/http"
	"os"

	"github.com/GowthamMuddusetty/kirana-connect/api/graph"
	"github.com/GowthamMuddusetty/kirana-connect/internal/database"
	grocerylist "github.com/GowthamMuddusetty/kirana-connect/internal/repo/grocery_list"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/vektah/gqlparser/v2/ast"
)

const defaultPort = "8081"

func StartServer() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	groceryRepo := &grocerylist.GroceryRepository{DB: database.GetClient()}

	resolver := &graph.Resolver{GroceryRepo: groceryRepo}

	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: resolver}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	logger.Logger.Infof("connect to http://localhost:%s/ for GraphQL playground", port)
	logger.Logger.Fatal(http.ListenAndServe(":"+port, nil))
}

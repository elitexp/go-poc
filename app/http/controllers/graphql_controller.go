package controllers

import (
	"context"
	"fmt"
	"io"
	sthttp "net/http"
	"strconv"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	contracthttp "github.com/goravel/framework/contracts/http"
	"github.com/vektah/gqlparser/v2/ast"

	"go-directives/directives"

	"goravel/app/facades"
	"goravel/app/http/controllers/voyager"
	"goravel/graph"
)

type GraphQLController struct {
	srv *handler.Server
}

func NewGraphQLController() *GraphQLController {
	srv := handler.New(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{},
		Directives: graph.DirectiveRoot{
			HasMany:   newHasManyDirectiveResolver(),
			BelongsTo: graph.BelongsToDirective,
		},
	}))
	srv.AddTransport(transport.Websocket{
		KeepAlivePingInterval: 10 * time.Second,
	})
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})
	srv.AddTransport(transport.MultipartForm{})
	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	if isGraphQLDebug() {
		srv.Use(extension.Introspection{})
	}
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	return &GraphQLController{srv: srv}
}

func newHasManyDirectiveResolver() func(ctx context.Context, obj any, next graphql.Resolver, table string, foreignKey string, localKey string) (any, error) {
	registry := directives.NewRegistry()
	registry.Register("hasMany", func() directives.DirectiveResolver {
		return directives.NewHasManyDirective(facades.Orm())
	})
	return registry.ResolverHasMany("hasMany")
}

func (c *GraphQLController) Serve(ctx contracthttp.Context) contracthttp.Response {
	originReq := ctx.Request().Origin()
	body, _ := io.ReadAll(originReq.Body)
	originReq.Body.Close()

	req, err := sthttp.NewRequestWithContext(
		ctx,
		ctx.Request().Method(),
		ctx.Request().FullUrl(),
		io.NopCloser(strings.NewReader(string(body))),
	)
	if err != nil {
		return ctx.Response().Status(500).Json(contracthttp.Json{
			"error": err.Error(),
		})
	}

	for key, values := range ctx.Request().Headers() {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	w := ctx.Response().Writer()
	c.srv.ServeHTTP(w, req)

	return nil
}

func (c *GraphQLController) isDebug() bool {
	return isGraphQLDebug()
}

func isGraphQLDebug() bool {
	debug, err := strconv.ParseBool(fmt.Sprint(facades.Config().Env("GRAPHQL_DEBUG", "false")))
	return err == nil && debug
}

func (c *GraphQLController) Playground(ctx contracthttp.Context) contracthttp.Response {
	if !c.isDebug() {
		return ctx.Response().Status(404).Json(contracthttp.Json{
			"error": "not found",
		})
	}
	w := ctx.Response().Writer()
	req, err := sthttp.NewRequest("GET", ctx.Request().FullUrl(), nil)
	if err != nil {
		return ctx.Response().Status(500).Json(contracthttp.Json{
			"error": err.Error(),
		})
	}
	playground.Handler("GraphQL playground", "/graphql").ServeHTTP(w, req)
	return nil
}

func (c *GraphQLController) Voyager(ctx contracthttp.Context) contracthttp.Response {
	if !c.isDebug() {
		return ctx.Response().Status(404).Json(contracthttp.Json{
			"error": "not found",
		})
	}
	w := ctx.Response().Writer()
	req, err := sthttp.NewRequest("GET", ctx.Request().FullUrl(), nil)
	if err != nil {
		return ctx.Response().Status(500).Json(contracthttp.Json{
			"error": err.Error(),
		})
	}
	vh := voyager.NewVoyagerHandler("/graphql")
	vh.ServeHTTP(w, req)
	return nil
}

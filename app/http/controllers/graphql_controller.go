package controllers

import (
	"context"
	"fmt"
	"io"
	sthttp "net/http"
	"strconv"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	ormcontract "github.com/goravel/framework/contracts/database/orm"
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
	directiveRegistry := newDirectiveRegistry()
	srv := handler.New(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{},
		Directives: graph.DirectiveRoot{
			HasMany:   directiveRegistry.ResolverHasMany("hasMany"),
			BelongsTo: directiveRegistry.ResolverBelongsTo("belongsTo"),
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

func newDirectiveRegistry() *directives.Registry {
	registry := directives.NewRegistry()
	registry.Register("hasMany", func() directives.DirectiveResolver {
		return directives.NewHasManyDirective(facades.Orm(), directives.WithQueryModifier(officeUserRolesModifier))
	})
	registry.Register("belongsTo", func() directives.DirectiveResolver {
		return directives.NewBelongsToDirective(facades.Orm())
	})
	return registry
}

func officeUserRolesModifier(ctx context.Context, query ormcontract.Query, relation directives.Relation) ormcontract.Query {
	if relation.Table != "office_user_roles" {
		return query
	}

	query = query.
		Select("office_user_roles.*").
		Join("JOIN users ON users.id = office_user_roles.user_id").
		Join("JOIN office_roles ON office_roles.id = office_user_roles.role_id").
		WhereNotNull("users.email_verified_at")

	if !boolFieldArg(relation.FieldArgs, "includeDeactivated") {
		query = query.WhereNull("office_user_roles.deactivated_at")
	}

	roles := stringSliceFieldArg(relation.FieldArgs, "roles")
	if len(roles) > 0 {
		query = query.WhereIn("office_roles.name", stringSliceToAny(roles))
	}

	return query
}

func boolFieldArg(args map[string]any, name string) bool {
	switch value := args[name].(type) {
	case bool:
		return value
	case *bool:
		return value != nil && *value
	default:
		return false
	}
}

func stringSliceFieldArg(args map[string]any, name string) []string {
	switch value := args[name].(type) {
	case []string:
		return value
	case []any:
		items := make([]string, 0, len(value))
		for _, item := range value {
			if str, ok := item.(string); ok {
				items = append(items, str)
			}
		}
		return items
	default:
		return nil
	}
}

func stringSliceToAny(values []string) []any {
	items := make([]any, len(values))
	for i, value := range values {
		items[i] = value
	}
	return items
}

func (c *GraphQLController) Serve(ctx contracthttp.Context) contracthttp.Response {
	originReq := ctx.Request().Origin()
	body, _ := io.ReadAll(originReq.Body)
	originReq.Body.Close()

	requestContext := directives.WithBatchRegistry(ctx, directives.NewBatchRegistry())
	req, err := sthttp.NewRequestWithContext(
		requestContext,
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

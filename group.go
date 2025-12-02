package fiberrouter

import (
	"github.com/gofiber/fiber/v2"
)

type Group struct {
	router     *RouterCore
	prefix     string
	routes     []*RouteEntry
	middleware []fiber.Handler
}

type RouteEntry struct {
	Path  string
	Route *Route
}

func NewGroup(router *RouterCore, prefix string) *Group {
	return &Group{
		router:     router,
		prefix:     prefix,
		routes:     make([]*RouteEntry, 0),
		middleware: make([]fiber.Handler, 0),
	}
}

func (g *Group) Use(middleware ...fiber.Handler) *Group {
	g.middleware = append(g.middleware, middleware...)
	return g
}

func (g *Group) Add(path string, route *Route) *GroupRouteBuilder {
	return NewGroupRouteBuilder(g, path, route)
}

func (g *Group) AddDirect(path string, route *Route) *Group {
	g.routes = append(
		g.routes, &RouteEntry{
			Path:  path,
			Route: route,
		},
	)
	return g
}

func (g *Group) Build(app *fiber.App) {
	group := app.Group(g.prefix)

	for _, mw := range g.middleware {
		group.Use(mw)
	}

	for _, entry := range g.routes {
		routeCopy := g.mergeGroupMiddleware(entry.Route)
		handlers := g.router.BuildRoute(routeCopy)

		group.Add(string(entry.Route.Method), entry.Path, handlers...)
	}
}

func (g *Group) mergeGroupMiddleware(route *Route) *Route {
	mergedRoute := &Route{
		Handler:               route.Handler,
		Method:                route.Method,
		RequireAuthentication: route.RequireAuthentication,
		AccessLevel:           route.AccessLevel,
		RateLimit:             route.RateLimit,
		Middlewares:           make([]fiber.Handler, 0),
	}

	mergedRoute.Middlewares = append(mergedRoute.Middlewares, g.middleware...)

	mergedRoute.Middlewares = append(
		mergedRoute.Middlewares,
		route.Middlewares...,
	)

	return mergedRoute
}

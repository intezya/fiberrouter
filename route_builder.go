package fiberrouter

import (
	"github.com/gofiber/fiber/v2"
)

type RouteBuilder struct {
	router *RouterCore
	path   string
	route  *Route
}

func NewRouteBuilder(
	router *RouterCore,
	path string,
	route *Route,
) *RouteBuilder {
	return &RouteBuilder{
		router: router,
		path:   path,
		route:  route,
	}
}

func (rb *RouteBuilder) WithMiddleware(middleware ...fiber.Handler) *RouteBuilder {
	rb.route.Middlewares = append(rb.route.Middlewares, middleware...)
	return rb
}

func (rb *RouteBuilder) WithAccessLevel(level interface{}) *RouteBuilder {
	rb.route.AccessLevel = level
	return rb
}

func (rb *RouteBuilder) WithRateLimit(limit RateLimit) *RouteBuilder {
	rb.route.RateLimit = limit
	return rb
}

func (rb *RouteBuilder) WithoutAuth() *RouteBuilder {
	rb.route.RequireAuthentication = false
	return rb
}

func (rb *RouteBuilder) Register(app *fiber.App) {
	handlers := rb.router.BuildRoute(rb.route)
	app.Add(string(rb.route.Method), rb.path, handlers...)
}

func (rb *RouteBuilder) RegisterToGroup(group *Group) {
	group.routes = append(
		group.routes, &RouteEntry{
			Path:  rb.path,
			Route: rb.route,
		},
	)
}

package fiberrouter

import (
	"github.com/gofiber/fiber/v2"
)

// RouteBuilder построитель маршрутов для гибкого API
type RouteBuilder struct {
	router *RouterCore
	path   string
	route  *Route
}

// NewRouteBuilder создает новый RouteBuilder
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

// WithMiddleware добавляет middleware к маршруту
func (rb *RouteBuilder) WithMiddleware(middleware ...fiber.Handler) *RouteBuilder {
	rb.route.Middlewares = append(rb.route.Middlewares, middleware...)
	return rb
}

// WithAccessLevel устанавливает уровень доступа
func (rb *RouteBuilder) WithAccessLevel(level interface{}) *RouteBuilder {
	rb.route.AccessLevel = level
	return rb
}

// WithRateLimit устанавливает rate limit
func (rb *RouteBuilder) WithRateLimit(limit RateLimit) *RouteBuilder {
	rb.route.RateLimit = limit
	return rb
}

// WithoutAuth отключает аутентификацию
func (rb *RouteBuilder) WithoutAuth() *RouteBuilder {
	rb.route.RequireAuthentication = false
	return rb
}

// Register регистрирует маршрут в приложении
func (rb *RouteBuilder) Register(app *fiber.App) {
	handlers := rb.router.BuildRoute(rb.route)
	app.Add(string(rb.route.Method), rb.path, handlers...)
}

// RegisterToGroup регистрирует маршрут в группе
func (rb *RouteBuilder) RegisterToGroup(group *Group) {
	group.routes = append(
		group.routes, &RouteEntry{
			Path:  rb.path,
			Route: rb.route,
		},
	)
}

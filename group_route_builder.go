package fiberrouter

import (
	"github.com/gofiber/fiber/v2"
)

// GroupRouteBuilder построитель маршрутов в группе
type GroupRouteBuilder struct {
	group *Group
	path  string
	route *Route
}

// NewGroupRouteBuilder создает построитель маршрутов для группы
func NewGroupRouteBuilder(
	group *Group,
	path string,
	route *Route,
) *GroupRouteBuilder {
	return &GroupRouteBuilder{
		group: group,
		path:  path,
		route: route,
	}
}

// WithMiddleware добавляет middleware к маршруту в группе
func (grb *GroupRouteBuilder) WithMiddleware(middleware ...fiber.Handler) *GroupRouteBuilder {
	grb.route.Middlewares = append(grb.route.Middlewares, middleware...)
	return grb
}

// Register регистрирует маршрут в группе
func (grb *GroupRouteBuilder) Register(app *fiber.App) {
	// Добавляем маршрут в группу
	grb.group.routes = append(
		grb.group.routes, &RouteEntry{
			Path:  grb.path,
			Route: grb.route,
		},
	)
}

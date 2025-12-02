package fiberrouter

import (
	"github.com/gofiber/fiber/v2"
)

type GroupRouteBuilder struct {
	group *Group
	path  string
	route *Route
}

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

func (grb *GroupRouteBuilder) WithMiddleware(middleware ...fiber.Handler) *GroupRouteBuilder {
	grb.route.Middlewares = append(grb.route.Middlewares, middleware...)
	return grb
}

func (grb *GroupRouteBuilder) Register(app *fiber.App) {
	grb.group.routes = append(
		grb.group.routes, &RouteEntry{
			Path:  grb.path,
			Route: grb.route,
		},
	)
}

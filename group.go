package fiberrouter

import (
	"github.com/gofiber/fiber/v2"
)

// Group группа маршрутов
type Group struct {
	router     *RouterCore
	prefix     string
	routes     []*RouteEntry
	middleware []fiber.Handler
}

// RouteEntry запись маршрута в группе
type RouteEntry struct {
	Path  string
	Route *Route
}

// NewGroup создает новую группу
func NewGroup(router *RouterCore, prefix string) *Group {
	return &Group{
		router:     router,
		prefix:     prefix,
		routes:     make([]*RouteEntry, 0),
		middleware: make([]fiber.Handler, 0),
	}
}

// Use добавляет middleware к группе
func (g *Group) Use(middleware ...fiber.Handler) *Group {
	g.middleware = append(g.middleware, middleware...)
	return g
}

// Add добавляет маршрут в группу и возвращает GroupRouteBuilder
func (g *Group) Add(path string, route *Route) *GroupRouteBuilder {
	return NewGroupRouteBuilder(g, path, route)
}

// AddDirect добавляет маршрут напрямую без построителя
func (g *Group) AddDirect(path string, route *Route) *Group {
	g.routes = append(
		g.routes, &RouteEntry{
			Path:  path,
			Route: route,
		},
	)
	return g
}

// Build создает обработчики для всех маршрутов группы
func (g *Group) Build(app *fiber.App) {
	group := app.Group(g.prefix)

	// Применяем middleware группы
	for _, mw := range g.middleware {
		group.Use(mw)
	}

	// Регистрируем маршруты
	for _, entry := range g.routes {
		// Создаем обработчики с учетом middleware группы
		routeCopy := g.mergeGroupMiddleware(entry.Route)
		handlers := g.router.BuildRoute(routeCopy)

		// Регистрируем маршрут
		group.Add(string(entry.Route.Method), entry.Path, handlers...)
	}
}

// mergeGroupMiddleware объединяет middleware группы с middleware маршрута
func (g *Group) mergeGroupMiddleware(route *Route) *Route {
	// Создаем копию маршрута
	mergedRoute := &Route{
		Handler:               route.Handler,
		Method:                route.Method,
		RequireAuthentication: route.RequireAuthentication,
		AccessLevel:           route.AccessLevel,
		RateLimit:             route.RateLimit,
		Middlewares:           make([]fiber.Handler, 0),
	}

	// Добавляем middleware группы
	mergedRoute.Middlewares = append(mergedRoute.Middlewares, g.middleware...)

	// Добавляем middleware маршрута
	mergedRoute.Middlewares = append(
		mergedRoute.Middlewares,
		route.Middlewares...,
	)

	return mergedRoute
}

package fiberrouter

import "github.com/gofiber/fiber/v2"

// MatchRequirement требование к матчу
type MatchRequirement int

// RateLimit уровень rate limiting
type RateLimit int

// Method HTTP метод
type Method string

const (
	DisableRateLimit RateLimit = iota
	AuthRateLimit
	DefaultRateLimit
)

const (
	MethodGet    = fiber.MethodGet
	MethodPost   = fiber.MethodPost
	MethodPut    = fiber.MethodPut
	MethodPatch  = fiber.MethodPatch
	MethodDelete = fiber.MethodDelete
)

// Route маршрут
type Route struct {
	Handler               fiber.Handler
	Method                Method
	RequireAuthentication bool
	AccessLevel           interface{}
	RateLimit             RateLimit
	Middlewares           []fiber.Handler
}

// RouteOption опция маршрута
type RouteOption func(*Route)

// NewRoute создает новый маршрут
func NewRoute(handler fiber.Handler, method Method, opts ...RouteOption) *Route {
	route := &Route{
		Handler:               handler,
		Method:                method,
		RequireAuthentication: true,
		AccessLevel:           nil,
		RateLimit:             DefaultRateLimit,
		Middlewares:           make([]fiber.Handler, 0),
	}

	for _, opt := range opts {
		opt(route)
	}

	return route
}

// WithAccessLevel устанавливает уровень доступа
func WithAccessLevel(level interface{}) RouteOption {
	return func(r *Route) {
		r.AccessLevel = level
	}
}

// WithRateLimit устанавливает rate limit
func WithRateLimit(rate RateLimit) RouteOption {
	return func(r *Route) {
		r.RateLimit = rate
	}
}

// WithoutAuth отключает аутентификацию
func WithoutAuth() RouteOption {
	return func(r *Route) {
		r.RequireAuthentication = false
	}
}

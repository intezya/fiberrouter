package fiberrouter

import "github.com/gofiber/fiber/v2"

type RateLimit int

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

type Route struct {
	Handler               fiber.Handler
	Method                Method
	RequireAuthentication bool
	AccessLevel           interface{}
	RateLimit             RateLimit
	Middlewares           []fiber.Handler
}

type RouteOption func(*Route)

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

func WithAccessLevel(level interface{}) RouteOption {
	return func(r *Route) {
		r.AccessLevel = level
	}
}

func WithRateLimit(rate RateLimit) RouteOption {
	return func(r *Route) {
		r.RateLimit = rate
	}
}

func WithoutAuth() RouteOption {
	return func(r *Route) {
		r.RequireAuthentication = false
	}
}

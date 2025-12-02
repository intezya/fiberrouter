package fiberrouter

import (
	"github.com/gofiber/fiber/v2"
)

type RouterCore struct {
	config *RouterConfig
}

func NewRouterCore(config *RouterConfig, opts ...ConfigOption) *RouterCore {
	if config == nil {
		config = DefaultConfig()
	}

	for _, opt := range opts {
		opt(config)
	}

	return &RouterCore{
		config: config,
	}
}

func (rc *RouterCore) RegisterRoute(path string, route *Route) *RouteBuilder {
	return NewRouteBuilder(rc, path, route)
}

func (rc *RouterCore) BuildRoute(route *Route) []fiber.Handler {
	handlers := make([]fiber.Handler, 0)

	if route.RequireAuthentication && rc.config.AuthMiddleware == nil {
		panic("fiberrouter: AuthMiddleware must be set for authenticated routes")
	}

	if route.RequireAuthentication && route.AccessLevel != nil && rc.config.AccessLevelCheckerFactory == nil {
		panic("fiberrouter: AccessLevelCheckerFactory must be set when AccessLevel is configured")
	}

	for _, mw := range rc.config.GlobalMiddlewares {
		handlers = append(handlers, mw)
	}

	if rc.config.RateLimitFactory != nil {
		rl := rc.config.RateLimitFactory(route.RateLimit)
		if rl != nil {
			handlers = append(handlers, rl)
		}
	}

	if route.RequireAuthentication {
		if rc.config.AuthMiddleware != nil {
			handlers = append(handlers, rc.config.AuthMiddleware)
		}

		if route.AccessLevel != nil && rc.config.AccessLevelCheckerFactory != nil {
			check := rc.config.AccessLevelCheckerFactory(route.AccessLevel)
			if check != nil {
				handlers = append(handlers, check)
			}
		}
	}

	handlers = append(handlers, route.Middlewares...)

	handlers = append(handlers, route.Handler)

	return handlers
}

func (rc *RouterCore) GetConfig() *RouterConfig {
	return rc.config
}

func (rc *RouterCore) SetAuthMiddleware(middleware fiber.Handler) {
	rc.config.AuthMiddleware = middleware
}

func (rc *RouterCore) SetRateLimitFactory(factory func(limit RateLimit) fiber.Handler) {
	rc.config.RateLimitFactory = factory
}

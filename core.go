package fiberrouter

import (
	"github.com/gofiber/fiber/v2"
)

// RouterCore ядро роутера с конфигурацией
type RouterCore struct {
	config *RouterConfig
}

// NewRouterCore создает новое ядро роутера
func NewRouterCore(config *RouterConfig, opts ...ConfigOption) *RouterCore {
	if config == nil {
		config = DefaultConfig()
	}

	// Применяем опции конфигурации
	for _, opt := range opts {
		opt(config)
	}

	return &RouterCore{
		config: config,
	}
}

// RegisterRoute регистрирует маршрут
func (rc *RouterCore) RegisterRoute(path string, route *Route) *RouteBuilder {
	return NewRouteBuilder(rc, path, route)
}

// BuildRoute создает цепочку обработчиков для маршрута
func (rc *RouterCore) BuildRoute(route *Route) []fiber.Handler {
	handlers := make([]fiber.Handler, 0)

	if route.RequireAuthentication && rc.config.AuthMiddleware == nil {
		panic("fiberrouter: AuthMiddleware must be set for authenticated routes")
	}

	if route.RequireAuthentication && route.AccessLevel != nil && rc.config.AccessLevelCheckerFactory == nil {
		panic("fiberrouter: AccessLevelCheckerFactory must be set when AccessLevel is configured")
	}

	// Глобальные middleware
	for _, mw := range rc.config.GlobalMiddlewares {
		handlers = append(handlers, mw)
	}

	// Rate limiting
	if rc.config.RateLimitFactory != nil {
		if rl := rc.config.RateLimitFactory(route.RateLimit); rl != nil {
			handlers = append(handlers, rl)
		}
	}

	// Authentication
	if route.RequireAuthentication {
		if rc.config.AuthMiddleware != nil {
			handlers = append(handlers, rc.config.AuthMiddleware)
		}

		// Access level check
		if route.AccessLevel != nil && rc.config.AccessLevelCheckerFactory != nil {
			check := rc.config.AccessLevelCheckerFactory(route.AccessLevel)
			if check != nil {
				handlers = append(handlers, check)
			}
		}
	}

	// Пользовательские middleware маршрута
	handlers = append(handlers, route.Middlewares...)

	// Финальный обработчик
	handlers = append(handlers, route.Handler)

	return handlers
}

// GetConfig возвращает конфигурацию роутера
func (rc *RouterCore) GetConfig() *RouterConfig {
	return rc.config
}

// SetAuthMiddleware устанавливает middleware аутентификации
func (rc *RouterCore) SetAuthMiddleware(middleware fiber.Handler) {
	rc.config.AuthMiddleware = middleware
}

// SetRateLimitFactory устанавливает фабрику rate limiting
func (rc *RouterCore) SetRateLimitFactory(factory func(limit RateLimit) fiber.Handler) {
	rc.config.RateLimitFactory = factory
}

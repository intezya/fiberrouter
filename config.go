package fiberrouter

import (
	"github.com/gofiber/fiber/v2"
)

// RouterConfig конфигурация роутера
type RouterConfig struct {
	GlobalMiddlewares         []fiber.Handler
	AuthMiddleware            fiber.Handler
	AccessLevelCheckerFactory func(level interface{}) fiber.Handler
	RateLimitFactory          func(limit RateLimit) fiber.Handler
	ErrorHandler              fiber.ErrorHandler
	ContextKeyUser            string
	ContextKeyAccessLevel     string
}

// ConfigOption функция для настройки конфигурации
type ConfigOption func(*RouterConfig)

// DefaultConfig возвращает конфигурацию по умолчанию
func DefaultConfig() *RouterConfig {
	return &RouterConfig{
		GlobalMiddlewares:     make([]fiber.Handler, 0),
		ContextKeyUser:        "user",
		ContextKeyAccessLevel: "access_level",
	}
}

// WithGlobalMiddleware добавляет глобальные middleware
func WithGlobalMiddleware(middleware ...fiber.Handler) ConfigOption {
	return func(c *RouterConfig) {
		c.GlobalMiddlewares = append(c.GlobalMiddlewares, middleware...)
	}
}

// WithAuthMiddleware устанавливает middleware аутентификации
func WithAuthMiddleware(middleware fiber.Handler) ConfigOption {
	return func(c *RouterConfig) {
		c.AuthMiddleware = middleware
	}
}

// WithAccessLevelCheckerFactory устанавливает фабрику проверки уровня доступа
func WithAccessLevelCheckerFactory(factory func(level interface{}) fiber.Handler) ConfigOption {
	return func(c *RouterConfig) {
		c.AccessLevelCheckerFactory = factory
	}
}

// WithRateLimitFactory устанавливает фабрику rate limiting
func WithRateLimitFactory(factory func(limit RateLimit) fiber.Handler) ConfigOption {
	return func(c *RouterConfig) {
		c.RateLimitFactory = factory
	}
}

// WithErrorHandler устанавливает обработчик ошибок
func WithErrorHandler(handler fiber.ErrorHandler) ConfigOption {
	return func(c *RouterConfig) {
		c.ErrorHandler = handler
	}
}

// WithContextKeys устанавливает ключи контекста
func WithContextKeys(userKey, accessLevelKey string) ConfigOption {
	return func(c *RouterConfig) {
		c.ContextKeyUser = userKey
		c.ContextKeyAccessLevel = accessLevelKey
	}
}

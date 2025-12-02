package fiberrouter

import (
	"github.com/gofiber/fiber/v2"
)

type RouterConfig struct {
	GlobalMiddlewares         []fiber.Handler
	AuthMiddleware            fiber.Handler
	AccessLevelCheckerFactory func(level interface{}) fiber.Handler
	RateLimitFactory          func(limit RateLimit) fiber.Handler
	ErrorHandler              fiber.ErrorHandler
	ContextKeyUser            string
	ContextKeyAccessLevel     string
}

type ConfigOption func(*RouterConfig)

func DefaultConfig() *RouterConfig {
	return &RouterConfig{
		GlobalMiddlewares:     make([]fiber.Handler, 0),
		ContextKeyUser:        "user",
		ContextKeyAccessLevel: "access_level",
	}
}

func WithGlobalMiddleware(middleware ...fiber.Handler) ConfigOption {
	return func(c *RouterConfig) {
		c.GlobalMiddlewares = append(c.GlobalMiddlewares, middleware...)
	}
}

func WithAuthMiddleware(middleware fiber.Handler) ConfigOption {
	return func(c *RouterConfig) {
		c.AuthMiddleware = middleware
	}
}

func WithAccessLevelCheckerFactory(factory func(level interface{}) fiber.Handler) ConfigOption {
	return func(c *RouterConfig) {
		c.AccessLevelCheckerFactory = factory
	}
}

func WithRateLimitFactory(factory func(limit RateLimit) fiber.Handler) ConfigOption {
	return func(c *RouterConfig) {
		c.RateLimitFactory = factory
	}
}

func WithErrorHandler(handler fiber.ErrorHandler) ConfigOption {
	return func(c *RouterConfig) {
		c.ErrorHandler = handler
	}
}

func WithContextKeys(userKey, accessLevelKey string) ConfigOption {
	return func(c *RouterConfig) {
		c.ContextKeyUser = userKey
		c.ContextKeyAccessLevel = accessLevelKey
	}
}

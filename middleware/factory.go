package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/intezya/fiberrouter"
)

type MiddlewareFactory struct {
	config *fiberrouter.RouterConfig
}

func NewMiddlewareFactory(config *fiberrouter.RouterConfig) *MiddlewareFactory {
	return &MiddlewareFactory{config: config}
}

func (mf *MiddlewareFactory) CreateAccessLevelChecker(
	compareFunc func(userLevel, requiredLevel interface{}) bool,
	errorHandler fiber.Handler,
) func(level interface{}) fiber.Handler {
	return func(requiredLevel interface{}) fiber.Handler {
		return func(c *fiber.Ctx) error {
			user := c.Locals(mf.config.ContextKeyUser)
			if user == nil {
				return errorHandler(c)
			}

			userLevel := getAccessLevelFromUser(user)

			if !compareFunc(userLevel, requiredLevel) {
				return errorHandler(c)
			}

			return c.Next()
		}
	}
}

func getAccessLevelFromUser(user interface{}) interface{} {
	return nil
}

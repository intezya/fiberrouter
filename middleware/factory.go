package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/intezya/fiberrouter"
)

// MiddlewareFactory фабрика middleware
type MiddlewareFactory struct {
	config *fiberrouter.RouterConfig
}

// NewMiddlewareFactory создает фабрику middleware
func NewMiddlewareFactory(config *fiberrouter.RouterConfig) *MiddlewareFactory {
	return &MiddlewareFactory{config: config}
}

// CreateAccessLevelChecker создает проверку уровня доступа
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

			// Используем рефлексию или интерфейс для получения уровня доступа
			userLevel := getAccessLevelFromUser(user)

			if !compareFunc(userLevel, requiredLevel) {
				return errorHandler(c)
			}

			return c.Next()
		}
	}
}

// Helper функция (пользователь должен реализовать)
func getAccessLevelFromUser(user interface{}) interface{} {
	// Пользователь должен имплементировать эту функцию
	// Пример: return user.(*dto.UserDTO).AccessLevel
	return nil
}

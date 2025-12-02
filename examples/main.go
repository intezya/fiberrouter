package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	fiberrecover "github.com/gofiber/fiber/v2/middleware/recover"
	fr "github.com/intezya/fiberrouter"
)

// User структура для примера
type User struct {
	ID             int
	Name           string
	AccessLevel    int
	CurrentMatchID *int
}

// Конфигурация приложения
type AppConfig struct {
	AuthRequiredByDefault bool
}

// Пример обработчиков
func getUsersHandler(c *fiber.Ctx) error {
	return c.JSON(
		fiber.Map{
			"users": []fiber.Map{
				{"id": 1, "name": "John"},
				{"id": 2, "name": "Jane"},
			},
		},
	)
}

func getUserHandler(c *fiber.Ctx) error {
	return c.JSON(
		fiber.Map{
			"id":   c.Params("id"),
			"name": "John Doe",
		},
	)
}

func createUserHandler(c *fiber.Ctx) error {
	return c.Status(201).JSON(
		fiber.Map{
			"message": "User created",
		},
	)
}

func updateUserHandler(c *fiber.Ctx) error {
	return c.JSON(
		fiber.Map{
			"message": "User updated",
		},
	)
}

func loginHandler(c *fiber.Ctx) error {
	return c.JSON(
		fiber.Map{
			"token": "jwt-token-example",
		},
	)
}

// Пример middleware
func loggingMiddleware(c *fiber.Ctx) error {
	start := time.Now()

	err := c.Next()

	fmt.Printf(
		"[%s] %s %s - %v\n",
		c.Method(),
		c.Path(),
		time.Since(start),
		c.Response().StatusCode(),
	)

	return err
}

func recoveryMiddleware(c *fiber.Ctx) error {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered from panic: %v\n", r)
			c.Status(500).JSON(
				fiber.Map{
					"error": "Internal server error",
				},
			)
		}
	}()

	return c.Next()
}

func authMiddleware(c *fiber.Ctx) error {
	// В реальном приложении здесь была бы проверка JWT токена
	token := c.Get("Authorization")

	if token == "" {
		// Для публичных маршрутов пропускаем
		if c.Route().Path == "/api/login" || c.Route().Path == "/api/register" {
			return c.Next()
		}
		return c.Status(401).JSON(
			fiber.Map{
				"error": "Unauthorized",
			},
		)
	}

	// В реальном приложении здесь был бы парсинг токена
	// и получение пользователя из базы данных

	// Создаем тестового пользователя
	user := &User{
		ID:          1,
		Name:        "Test User",
		AccessLevel: 50,
	}

	// Сохраняем пользователя в контексте
	c.Locals("user", user)

	return c.Next()
}

// Централизованный обработчик ошибок
func errorHandler(c *fiber.Ctx, err error) error {
	var e *fiber.Error
	if errors.As(err, &e) {
		return c.Status(e.Code).JSON(fiber.Map{"error": e.Message})
	}

	return c.Status(fiber.StatusInternalServerError).JSON(
		fiber.Map{
			"error": err.Error(),
		},
	)
}

// Фабрика для проверки уровня доступа
func createAccessLevelChecker(requiredLevel interface{}) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := c.Locals("user").(*User)
		if !ok {
			return c.Status(401).JSON(
				fiber.Map{
					"error": "User not found",
				},
			)
		}

		// Приводим requiredLevel к int
		reqLevel, ok := requiredLevel.(int)
		if !ok {
			return c.Status(500).JSON(
				fiber.Map{
					"error": "Invalid access level configuration",
				},
			)
		}

		if user.AccessLevel < reqLevel {
			return c.Status(403).JSON(
				fiber.Map{
					"error": "Insufficient access level",
				},
			)
		}

		return c.Next()
	}
}

// Rate limiting middleware
func createRateLimitMiddleware(limit fr.RateLimit) fiber.Handler {
	switch limit {
	case fr.DefaultRateLimit:
		return limiter.New(
			limiter.Config{
				Max:        100,
				Expiration: 1 * time.Minute,
			},
		)
	case fr.AuthRateLimit:
		return limiter.New(
			limiter.Config{
				Max:        10,
				Expiration: 1 * time.Minute,
				KeyGenerator: func(c *fiber.Ctx) string {
					// Разные лимиты для разных пользователей
					if user, ok := c.Locals("user").(*User); ok {
						return fmt.Sprintf("user-%d", user.ID)
					}
					return c.IP()
				},
			},
		)
	case fr.DisableRateLimit:
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	default:
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	}
}

func main() {
	// Конфигурация роутера
	config := fr.DefaultConfig()

	// Создаем ядро роутера
	router := fr.NewRouterCore(
		config,
		// Глобальные middleware (применяются ко всем маршрутам)
		fr.WithGlobalMiddleware(
			logger.New(),       // Логирование
			fiberrecover.New(), // Восстановление после паники
		),

		// Middleware аутентификации
		fr.WithAuthMiddleware(authMiddleware),

		// Фабрика для проверки уровня доступа
		fr.WithAccessLevelCheckerFactory(createAccessLevelChecker),

		// Фабрика для rate limiting
		fr.WithRateLimitFactory(createRateLimitMiddleware),

		// Централизованный обработчик ошибок
		fr.WithErrorHandler(errorHandler),

		// Кастомные ключи контекста
		fr.WithContextKeys("user", "access_level"),
	)

	app := fiber.New(
		fiber.Config{
			AppName:      "FiberRouter Example",
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			ErrorHandler: config.ErrorHandler,
		},
	)

	// ========== Создание групп маршрутов ==========

	// Группа API (публичная и защищенная)
	apiGroup := fr.NewGroup(router, "/api")

	// Группа для административных маршрутов
	adminGroup := fr.NewGroup(router, "/api/admin").
		Use(
			func(c *fiber.Ctx) error {
				fmt.Println("Admin middleware executed")
				return c.Next()
			},
		)

	// ========== Регистрация маршрутов ==========

	// Публичные маршруты (без аутентификации)
	apiGroup.Add(
		"/login", fr.NewRoute(
			loginHandler,
			fr.MethodPost,
			fr.WithoutAuth(),
			fr.WithRateLimit(fr.DefaultRateLimit),
		),
	)

	apiGroup.Add(
		"/register", fr.NewRoute(
			createUserHandler,
			fr.MethodPost,
			fr.WithoutAuth(),
			fr.WithRateLimit(fr.DefaultRateLimit),
		),
	)

	// Защищенные маршруты (требуют аутентификации)
	apiGroup.Add(
		"/users", fr.NewRoute(
			getUsersHandler,
			fr.MethodGet,
			fr.WithAccessLevel(10), // Минимальный уровень доступа
			fr.WithRateLimit(fr.AuthRateLimit),
		),
	)

	apiGroup.Add(
		"/users/:id", fr.NewRoute(
			getUserHandler,
			fr.MethodGet,
			fr.WithAccessLevel(10),
			fr.WithRateLimit(fr.AuthRateLimit),
		),
	)

	// Административные маршруты (высокий уровень доступа)
	adminGroup.Add(
		"/users", fr.NewRoute(
			func(c *fiber.Ctx) error {
				return c.JSON(
					fiber.Map{
						"admin": true,
						"users": []string{"admin1", "admin2"},
					},
				)
			},
			fr.MethodGet,
			fr.WithAccessLevel(100), // Высокий уровень доступа
		),
	)

	// Использование RouteBuilder для гибкой настройки
	customRoute := fr.NewRoute(
		updateUserHandler,
		fr.MethodPut,
		fr.WithAccessLevel(50),
		fr.WithRateLimit(fr.AuthRateLimit),
	)

	routeBuilder := router.RegisterRoute("/api/users/:id", customRoute).
		WithMiddleware(
			func(c *fiber.Ctx) error {
				fmt.Println("Custom validation middleware")
				return c.Next()
			},
		)

	routeBuilder.RegisterToGroup(apiGroup)

	// ========== Регистрация всех маршрутов ==========

	apiGroup.Build(app)
	adminGroup.Build(app)

	// Добавляем CORS и Helmet middleware для всего приложения
	app.Use(
		cors.New(
			cors.Config{
				AllowOrigins: "*",
				AllowMethods: "GET,POST,PUT,DELETE,PATCH",
			},
		),
	)

	app.Use(helmet.New())

	// Тестовый маршрут для проверки работоспособности
	app.Get(
		"/health", func(c *fiber.Ctx) error {
			return c.JSON(
				fiber.Map{
					"status":  "ok",
					"service": "fiber-router-example",
					"time":    time.Now().UTC(),
				},
			)
		},
	)

	// Запуск сервера
	fmt.Println("Server starting on :3000")
	if err := app.Listen(":3000"); err != nil {
		panic(fmt.Sprintf("Failed to start server: %v", err))
	}
}

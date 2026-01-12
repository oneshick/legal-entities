package web

import (
	"log"
	"strings"

	"github.com/labstack/echo-contrib/echoprometheus"
	echo "github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
)

func initMetricsRoutes(a *Web, e *echo.Echo) {
	// Создаем и регистрируем кастомные метрики
	legalEntitiesCounter := prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "legal_entities_requests_total",
			Help: "Total number of requests to /legal-entities endpoints.",
		},
	)

	bankAccountsCounter := prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "bank_accounts_requests_total",
			Help: "Total number of requests to /bank-accounts endpoints.",
		},
	)

	// Регистрируем метрики
	prometheus.Register(legalEntitiesCounter)
	prometheus.Register(bankAccountsCounter)

	// Кастомный middleware для инкрементации счетчиков
	// Должен быть ДО стандартного prometheus middleware
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Выполняем хендлер
			err := next(c)

			// Собираем метрики
			path := c.Request().URL.Path

			if strings.Contains(strings.ToLower(path), "legal") {
				legalEntitiesCounter.Inc()
				log.Printf("[DEBUG] legal_entities++ : %s", path)
			}
			if strings.Contains(strings.ToLower(path), "bank") {
				bankAccountsCounter.Inc()
				log.Printf("[DEBUG] bank_accounts++ : %s", path)
			}

			return err
		}
	})

	// Стандартный prometheus middleware (после кастомного)
	e.Use(echoprometheus.NewMiddleware(a.Options.APP_NAME))

	// Эндпоинт /metrics
	e.GET("/metrics", echoprometheus.NewHandler())

	log.Println("Metrics routes initialized")
}

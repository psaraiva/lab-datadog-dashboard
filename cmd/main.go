package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	fibertrace "gopkg.in/DataDog/dd-trace-go.v1/contrib/gofiber/fiber.v2"
	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace/tracer"

	"lab-datadog-dashboard/internal/config"
	"lab-datadog-dashboard/internal/handlers"
	"lab-datadog-dashboard/internal/metrics"
	"lab-datadog-dashboard/internal/middleware"
	"lab-datadog-dashboard/internal/sabotage"
)

func main() {
	cfg := config.Load()

	tracer.Start(
		tracer.WithAgentAddr(cfg.APMAddr),
		tracer.WithServiceName("lab-datadog-dashboard"),
		tracer.WithEnv(cfg.AppEnv),
		tracer.WithServiceVersion("1.0.0"),
	)
	defer tracer.Stop()

	m, err := metrics.New(cfg.DatadogAddr, cfg.AppEnv)
	if err != nil {
		log.Fatalf("metrics: %v", err)
	}
	defer m.Close()

	app := fiber.New(fiber.Config{
		AppName: "lab-datadog-dashboard",
	})

	app.Use(fibertrace.Middleware())
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(middleware.DelayMiddleware())
	app.Use(middleware.MetricsMiddleware(m))

	sabotageState := sabotage.NewState()
	extHandler := handlers.NewExternalHandler(m, sabotageState)

	app.Get("/health", handlers.Health)
	app.Get("/api/external", extHandler.CallExternal)
	app.Post("/sabotage", extHandler.SetSabotage)

	log.Printf("server listening on :%s (env=%s, dd=%s, apm=%s)", cfg.Port, cfg.AppEnv, cfg.DatadogAddr, cfg.APMAddr)
	log.Fatal(app.Listen(":" + cfg.Port))
}

package handlers

import (
	"github.com/gofiber/fiber/v2"
	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace/ext"
	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace/tracer"
)

// Health returns a simple JSON health check response.
func Health(c *fiber.Ctx) error {
	parentSpan, _ := tracer.SpanFromContext(c.UserContext())

	span := tracer.StartSpan("health.check",
		tracer.ChildOf(parentSpan.Context()),
		tracer.Tag(ext.SpanType, ext.SpanTypeWeb),
	)
	defer span.Finish()

	span.SetTag("health.status", "ok")

	return c.JSON(fiber.Map{"status": "ok"})
}

package middleware

import (
	"encoding/json"
	"log"
	"time"

	"lab-datadog-dashboard/internal/metrics"

	"github.com/gofiber/fiber/v2"
	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace/tracer"
)

// MetricsMiddleware records request counter and latency for every route in the
// group where it is registered. The Recorder is captured via closure — no
// implicit context key required.
func MetricsMiddleware(r metrics.Recorder) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		status := c.Response().StatusCode()
		method := c.Method()
		path := c.Path()

		r.IncrHTTPRequest(status, method, path)
		r.RecordHTTPLatency(duration, status, method, path)

		// JSON log with trace correlation fields — collected by DD Agent
		if span, ok := tracer.SpanFromContext(c.UserContext()); ok {
			entry := map[string]any{
				"dd.trace_id": span.Context().TraceID(),
				"dd.span_id":  span.Context().SpanID(),
				"http.method": method,
				"http.path":   path,
				"http.status": status,
				"duration_ms": duration.Milliseconds(),
			}
			if b, jsonErr := json.Marshal(entry); jsonErr == nil {
				log.Println(string(b))
			}
		}

		return err
	}
}

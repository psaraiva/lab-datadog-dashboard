package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/gofiber/fiber/v2"
	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace"
	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace/ext"
	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace/tracer"

	"lab-datadog-dashboard/internal/metrics"
	"lab-datadog-dashboard/internal/sabotage"
)

type ExternalHandler struct {
	metrics  metrics.Recorder
	sabotage *sabotage.State
	sleepFn  func(time.Duration) // substituível em testes para eliminar delays reais
}

func NewExternalHandler(m metrics.Recorder, s *sabotage.State) *ExternalHandler {
	return &ExternalHandler{metrics: m, sabotage: s, sleepFn: time.Sleep}
}

// CallExternal simulates a call to an external API.
// Internally delegates to the Sabotage service to resolve the status code and delay.
// GET /api/external
func (h *ExternalHandler) CallExternal(c *fiber.Ctx) error {
	parentSpan, _ := tracer.SpanFromContext(c.UserContext())

	span := tracer.StartSpan("external.api.call",
		tracer.ChildOf(parentSpan.Context()),
		tracer.Tag(ext.SpanType, ext.SpanTypeHTTP),
		tracer.Tag(ext.ServiceName, "external-api"),
	)
	defer span.Finish()

	extCode, delay := h.callSabotageService(span)
	h.metrics.IncrExternalAPIRequest(extCode)

	span.SetTag("ext.http.status_code", extCode)
	span.SetTag("ext.sabotaged", h.sabotage.GetCode() != 0)
	span.SetTag("sabotage.delay_ms", delay.Milliseconds())

	extResponse := fiber.Map{
		"code":      extCode,
		"message":   statusMessage(extCode),
		"sabotaged": h.sabotage.GetCode() != 0,
	}

	switch {
	case extCode >= 500:
		span.SetTag(ext.Error, true)
		span.SetTag(ext.ErrorMsg, fmt.Sprintf("external API returned %d", extCode))
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error":             fmt.Sprintf("external API returned %d", extCode),
			"external_response": extResponse,
		})
	case extCode >= 400:
		span.SetTag(ext.Error, true)
		span.SetTag(ext.ErrorMsg, fmt.Sprintf("external API returned %d", extCode))
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error":             fmt.Sprintf("external API returned %d", extCode),
			"external_response": extResponse,
		})
	default:
		return c.JSON(fiber.Map{
			"data":              "success from external API",
			"external_response": extResponse,
		})
	}
}

// callSabotageService simulates Sabotage as an independent service call.
// Creates a child span with the sabotage service identity, applies the realistic
// delay, emits a structured log, and returns the resolved code and elapsed time.
func (h *ExternalHandler) callSabotageService(parent ddtrace.Span) (code int, delay time.Duration) {
	sabotageSpan := tracer.StartSpan("sabotage.call",
		tracer.ChildOf(parent.Context()),
		tracer.Tag(ext.SpanType, ext.SpanTypeHTTP),
		tracer.Tag(ext.ServiceName, "Sabotage"),
		tracer.Tag(ext.HTTPMethod, "GET"),
		tracer.Tag(ext.HTTPURL, "/sabotage"),
	)

	code = resolveExternalCode(h.sabotage)
	delay = externalDelay(code)

	sabotageSpan.SetTag("sabotage.http.status_code", code)
	sabotageSpan.SetTag("sabotage.delay_ms", delay.Milliseconds())

	if code >= 400 {
		sabotageSpan.SetTag(ext.Error, true)
		sabotageSpan.SetTag(ext.ErrorMsg, fmt.Sprintf("sabotage returned %d", code))
	}

	h.sleepFn(delay)
	sabotageSpan.Finish()

	entry := map[string]any{
		"app":         "Sabotage",
		"method":      "GET",
		"endpoint":    "/sabotage",
		"status_code": code,
		"delay_ms":    delay.Milliseconds(),
		"dd.trace_id": parent.Context().TraceID(),
		"dd.span_id":  sabotageSpan.Context().SpanID(),
	}
	if b, err := json.Marshal(entry); err == nil {
		log.Println(string(b))
	}

	return code, delay
}

// SetSabotage configures which HTTP status code the fake external API will return.
// POST /sabotage?code=500  — forces 500
// POST /sabotage?code=0    — resets to random behaviour
func (h *ExternalHandler) SetSabotage(c *fiber.Ctx) error {
	parentSpan, _ := tracer.SpanFromContext(c.UserContext())

	span := tracer.StartSpan("sabotage.set",
		tracer.ChildOf(parentSpan.Context()),
		tracer.Tag(ext.SpanType, ext.SpanTypeWeb),
	)
	defer span.Finish()

	code := c.QueryInt("code", -1)
	span.SetTag("sabotage.code", code)

	if code == -1 {
		span.SetTag(ext.Error, true)
		span.SetTag(ext.ErrorMsg, "query param 'code' is required")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "query param 'code' is required",
			"valid": []int{0, 200, 400, 500},
		})
	}

	valid := map[int]bool{0: true, 200: true, 400: true, 500: true}
	if !valid[code] {
		span.SetTag(ext.Error, true)
		span.SetTag(ext.ErrorMsg, fmt.Sprintf("invalid code: %d", code))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid code",
			"valid": []int{0, 200, 400, 500},
		})
	}

	h.sabotage.SetCode(code)
	span.SetTag("sabotage.active", code != 0)

	if code == 0 {
		return c.JSON(fiber.Map{
			"message":      "sabotage reset — external API will respond randomly",
			"forced_code":  nil,
			"distribution": "70% 200 | 20% 400 | 10% 500",
		})
	}
	return c.JSON(fiber.Map{
		"message":     fmt.Sprintf("external API sabotaged — every call will return %d", code),
		"forced_code": code,
	})
}

// resolveExternalCode returns the HTTP status code the fake external API will use.
// If a code is forced via State, it is returned directly; otherwise a random
// distribution is applied: 70% 200, 20% 400, 10% 500.
func resolveExternalCode(s *sabotage.State) int {
	if forced := s.GetCode(); forced != 0 {
		return forced
	}
	n := rand.Intn(100)
	switch {
	case n < 70:
		return 200
	case n < 90:
		return 400
	default:
		return 500
	}
}

// externalDelay simulates realistic latency based on the HTTP status code.
// 200 → 20ms–1499ms | 400 → 1000ms–2999ms | 500 → 3000ms–6999ms
func externalDelay(code int) time.Duration {
	switch {
	case code >= 500:
		return time.Duration(3000+rand.Intn(4000)) * time.Millisecond
	case code >= 400:
		return time.Duration(1000+rand.Intn(2000)) * time.Millisecond
	default:
		return time.Duration(20+rand.Intn(1480)) * time.Millisecond
	}
}

func statusMessage(code int) string {
	switch code {
	case 200:
		return "OK"
	case 400:
		return "Bad Request"
	case 500:
		return "Internal Server Error"
	default:
		return fmt.Sprintf("HTTP %d", code)
	}
}

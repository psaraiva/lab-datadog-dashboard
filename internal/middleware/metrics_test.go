package middleware

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lab-datadog-dashboard/internal/metrics"
)

// spyRecorder registra chamadas para verificação nos testes.
type spyRecorder struct {
	metrics.NopRecorder
	incrCalls    int
	latencyCalls int
	lastStatus   int
	lastDuration time.Duration
}

func (s *spyRecorder) IncrHTTPRequest(statusCode int, method, path string) {
	s.incrCalls++
	s.lastStatus = statusCode
}

func (s *spyRecorder) RecordHTTPLatency(d time.Duration, statusCode int, method, path string) {
	s.latencyCalls++
	s.lastDuration = d
}

func TestMetricsMiddleware(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		wantStatus   int
		wantIncrCall int
	}{
		{
			name:         "registra contador e latência para 200",
			path:         "/ok",
			wantStatus:   fiber.StatusOK,
			wantIncrCall: 1,
		},
		{
			name:         "registra status 500",
			path:         "/err",
			wantStatus:   fiber.StatusInternalServerError,
			wantIncrCall: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spy := &spyRecorder{}
			app := fiber.New()
			app.Use(MetricsMiddleware(spy))
			app.Get("/ok", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
			app.Get("/err", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusInternalServerError) })

			req := httptest.NewRequest("GET", tt.path, nil)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
			assert.Equal(t, tt.wantIncrCall, spy.incrCalls)
			assert.Equal(t, tt.wantIncrCall, spy.latencyCalls)
			assert.Equal(t, tt.wantStatus, spy.lastStatus)
			assert.Positive(t, spy.lastDuration)
		})
	}
}

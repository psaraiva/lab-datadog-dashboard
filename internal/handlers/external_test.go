package handlers

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	fibertrace "gopkg.in/DataDog/dd-trace-go.v1/contrib/gofiber/fiber.v2"

	"lab-datadog-dashboard/internal/metrics"
	"lab-datadog-dashboard/internal/sabotage"
)

// newTestApp cria um Fiber app com fibertrace (necessário para SpanFromContext)
// e um ExternalHandler sem sleepFn real, tornando os testes instantâneos.
func newTestApp(s *sabotage.State) *fiber.App {
	app := fiber.New()
	app.Use(fibertrace.Middleware())
	h := NewExternalHandler(metrics.NopRecorder{}, s)
	h.sleepFn = func(time.Duration) {}
	app.Get("/api/external", h.CallExternal)
	app.Post("/sabotage", h.SetSabotage)
	return app
}

// ---------------------------------------------------------------------------
// externalDelay
// ---------------------------------------------------------------------------

func TestExternalDelay_Faixas(t *testing.T) {
	tests := []struct {
		name  string
		code  int
		minMs int64
		maxMs int64
	}{
		{"2xx — 20ms a 1499ms", 200, 20, 1499},
		{"4xx — 1000ms a 2999ms", 400, 1000, 2999},
		{"5xx — 3000ms a 6999ms", 500, 3000, 6999},
	}

	const iterations = 200

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for range iterations {
				d := externalDelay(tt.code)
				ms := d.Milliseconds()
				assert.GreaterOrEqual(t, ms, tt.minMs,
					"delay %dms abaixo do mínimo para código %d", ms, tt.code)
				assert.LessOrEqual(t, ms, tt.maxMs,
					"delay %dms acima do máximo para código %d", ms, tt.code)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// resolveExternalCode
// ---------------------------------------------------------------------------

func TestResolveExternalCode_CodigoForcado(t *testing.T) {
	tests := []struct {
		name  string
		force int
	}{
		{"força 200", 200},
		{"força 400", 400},
		{"força 500", 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := sabotage.NewState()
			s.SetCode(tt.force)
			for range 50 {
				code := resolveExternalCode(s)
				assert.Equal(t, tt.force, code)
			}
		})
	}
}

func TestResolveExternalCode_SemSabotagem_RetornaCodigosValidos(t *testing.T) {
	s := sabotage.NewState()
	validCodes := map[int]bool{200: true, 400: true, 500: true}

	for range 500 {
		code := resolveExternalCode(s)
		assert.True(t, validCodes[code],
			"código %d não está na distribuição esperada {200, 400, 500}", code)
	}
}

func TestResolveExternalCode_DistribuicaoAproximada(t *testing.T) {
	s := sabotage.NewState()

	const total = 10_000
	counts := map[int]int{200: 0, 400: 0, 500: 0}

	for range total {
		counts[resolveExternalCode(s)]++
	}

	pct200 := float64(counts[200]) / total * 100
	pct400 := float64(counts[400]) / total * 100
	pct500 := float64(counts[500]) / total * 100

	// tolerância de ±5 pontos percentuais
	assert.InDelta(t, 70.0, pct200, 5.0, "200 esperado ~70%%, obtido %.1f%%", pct200)
	assert.InDelta(t, 20.0, pct400, 5.0, "400 esperado ~20%%, obtido %.1f%%", pct400)
	assert.InDelta(t, 10.0, pct500, 5.0, "500 esperado ~10%%, obtido %.1f%%", pct500)
}

func TestResolveExternalCode_ResetVoltaParaAleatorio(t *testing.T) {
	s := sabotage.NewState()
	s.SetCode(500)
	s.Reset()

	validCodes := map[int]bool{200: true, 400: true, 500: true}
	got200 := false

	for range 200 {
		code := resolveExternalCode(s)
		assert.True(t, validCodes[code])
		if code == 200 {
			got200 = true
		}
	}
	assert.True(t, got200, "após Reset, distribuição aleatória deve retornar 200")
}

// ---------------------------------------------------------------------------
// statusMessage
// ---------------------------------------------------------------------------

func TestStatusMessage(t *testing.T) {
	tests := []struct {
		code int
		want string
	}{
		{200, "OK"},
		{400, "Bad Request"},
		{500, "Internal Server Error"},
		{418, "HTTP 418"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("code=%d", tt.code), func(t *testing.T) {
			assert.Equal(t, tt.want, statusMessage(tt.code))
		})
	}
}

// ---------------------------------------------------------------------------
// SetSabotage handler
// ---------------------------------------------------------------------------

func TestSetSabotage(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantForced int // código esperado em State após request; -1 = não verificar
	}{
		{"sem query param", "", fiber.StatusBadRequest, -1},
		{"código inválido", "?code=999", fiber.StatusBadRequest, -1},
		{"força 200", "?code=200", fiber.StatusOK, 200},
		{"força 400", "?code=400", fiber.StatusOK, 400},
		{"força 500", "?code=500", fiber.StatusOK, 500},
		{"reset (code=0)", "?code=0", fiber.StatusOK, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := sabotage.NewState()
			app := newTestApp(s)

			req := httptest.NewRequest("POST", "/sabotage"+tt.query, nil)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, resp.StatusCode)

			if tt.wantForced >= 0 {
				assert.Equal(t, tt.wantForced, s.GetCode())
			}
		})
	}
}

// ---------------------------------------------------------------------------
// CallExternal handler
// ---------------------------------------------------------------------------

func TestCallExternal(t *testing.T) {
	tests := []struct {
		name        string
		forcedCode  int
		wantStatus  int
		wantBodyKey string
		wantBodyVal string
	}{
		{
			name:        "externo 200 → resposta 200 com data",
			forcedCode:  200,
			wantStatus:  fiber.StatusOK,
			wantBodyKey: "data",
			wantBodyVal: "success from external API",
		},
		{
			name:        "externo 400 → resposta 422 com error",
			forcedCode:  400,
			wantStatus:  fiber.StatusUnprocessableEntity,
			wantBodyKey: "error",
			wantBodyVal: "external API returned 400",
		},
		{
			name:        "externo 500 → resposta 502 com error",
			forcedCode:  500,
			wantStatus:  fiber.StatusBadGateway,
			wantBodyKey: "error",
			wantBodyVal: "external API returned 500",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := sabotage.NewState()
			s.SetCode(tt.forcedCode)
			app := newTestApp(s)

			req := httptest.NewRequest("GET", "/api/external", nil)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, resp.StatusCode)

			var body map[string]any
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
			assert.Equal(t, tt.wantBodyVal, body[tt.wantBodyKey])
		})
	}
}

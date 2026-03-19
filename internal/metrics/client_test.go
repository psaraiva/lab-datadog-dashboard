package metrics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// StatsD usa UDP — New() não valida conectividade, portanto funciona sem agente.
func TestNew_Sucesso(t *testing.T) {
	c, err := New("localhost:8125", "test")
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Close() })
}

func TestClient_ImplementsRecorder(t *testing.T) {
	c, err := New("localhost:8125", "test")
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Close() })

	var _ Recorder = c
}

func TestClient_Metodos(t *testing.T) {
	tests := []struct {
		name string
		fn   func(*Client)
	}{
		{"IncrHTTPRequest/200", func(c *Client) { c.IncrHTTPRequest(200, "GET", "/test") }},
		{"IncrHTTPRequest/500", func(c *Client) { c.IncrHTTPRequest(500, "POST", "/api") }},
		{"RecordHTTPLatency", func(c *Client) { c.RecordHTTPLatency(42*time.Millisecond, 200, "GET", "/test") }},
		{"IncrExternalAPIRequest/200", func(c *Client) { c.IncrExternalAPIRequest(200) }},
		{"IncrExternalAPIRequest/500", func(c *Client) { c.IncrExternalAPIRequest(500) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Sem agente real as chamadas falham silenciosamente (log interno),
			// mas todo o código é executado garantindo cobertura.
			c, err := New("localhost:8125", "test")
			require.NoError(t, err)
			t.Cleanup(func() { _ = c.Close() })

			tt.fn(c)
		})
	}
}

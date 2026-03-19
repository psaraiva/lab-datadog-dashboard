package metrics

import (
	"testing"
	"time"
)

// Verifica que NopRecorder implementa a interface Recorder e que todos os
// métodos podem ser chamados sem panicar.
func TestNopRecorder_ImplementsRecorder(t *testing.T) {
	var _ Recorder = NopRecorder{}
}

func TestNopRecorder_Metodos_NaoPanicam(t *testing.T) {
	r := NopRecorder{}
	r.IncrHTTPRequest(200, "GET", "/health")
	r.RecordHTTPLatency(10*time.Millisecond, 200, "GET", "/health")
	r.IncrExternalAPIRequest(200)
}

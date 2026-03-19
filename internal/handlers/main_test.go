package handlers

import (
	"os"
	"testing"

	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace/tracer"
)

// nopLogger suprime os logs de conexão do tracer durante os testes.
type nopLogger struct{}

func (nopLogger) Log(string) {}

// TestMain inicia um tracer com endereço inválido (noop) para que os handlers
// possam criar spans sem panicar em SpanFromContext, sem precisar de um agente real.
func TestMain(m *testing.M) {
	tracer.Start(
		tracer.WithAgentAddr("localhost:9999"),
		tracer.WithLogger(nopLogger{}),
	)
	code := m.Run()
	tracer.Stop()
	os.Exit(code)
}

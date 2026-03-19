package sabotage

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetCode_GetCode(t *testing.T) {
	tests := []struct {
		name string
		code int
	}{
		{"força 200", 200},
		{"força 400", 400},
		{"força 500", 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewState()
			s.SetCode(tt.code)
			assert.Equal(t, tt.code, s.GetCode())
		})
	}
}

func TestState_Transicoes(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(*State)
		wantCode int
	}{
		{
			name:     "estado inicial é zero",
			setup:    func(*State) {},
			wantCode: 0,
		},
		{
			name:     "Reset volta para zero após SetCode",
			setup:    func(s *State) { s.SetCode(500); s.Reset() },
			wantCode: 0,
		},
		{
			name:     "SetCode sobrescreve valor anterior",
			setup:    func(s *State) { s.SetCode(200); s.SetCode(500) },
			wantCode: 500,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewState()
			tt.setup(s)
			assert.Equal(t, tt.wantCode, s.GetCode())
		})
	}
}

func TestState_Concorrencia(t *testing.T) {
	s := NewState()
	var wg sync.WaitGroup
	const goroutines = 100

	// metade escreve 500, metade lê — nenhum race condition esperado
	for i := range goroutines {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%2 == 0 {
				s.SetCode(500)
			} else {
				_ = s.GetCode()
			}
		}(i)
	}

	wg.Wait()
}

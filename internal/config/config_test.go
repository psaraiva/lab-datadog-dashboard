package config

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		envVars map[string]string
		want    Config
	}{
		{
			name:    "valores padrão sem variáveis de ambiente",
			envVars: nil,
			want: Config{
				Port:        "3000",
				DatadogAddr: "localhost:8125",
				APMAddr:     "localhost:8126",
				AppEnv:      "development",
			},
		},
		{
			name: "variáveis de ambiente sobrescrevem os padrões",
			envVars: map[string]string{
				"SERVER_PORT":  "9090",
				"DD_AGENT_ADDR": "dd-agent:8125",
				"DD_APM_ADDR":  "dd-agent:8126",
				"APP_ENV":      "production",
			},
			want: Config{
				Port:        "9090",
				DatadogAddr: "dd-agent:8125",
				APMAddr:     "dd-agent:8126",
				AppEnv:      "production",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			viper.Reset()
			t.Cleanup(viper.Reset)

			for k, v := range tt.envVars {
				t.Setenv(k, v)
			}

			cfg := Load()

			assert.Equal(t, tt.want.Port, cfg.Port)
			assert.Equal(t, tt.want.DatadogAddr, cfg.DatadogAddr)
			assert.Equal(t, tt.want.APMAddr, cfg.APMAddr)
			assert.Equal(t, tt.want.AppEnv, cfg.AppEnv)
		})
	}
}

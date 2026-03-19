package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Port        string
	DatadogAddr string
	APMAddr     string
	AppEnv      string
}

func Load() *Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	// mapeia dd.apm.addr → DD_APM_ADDR, dd.agent.addr → DD_AGENT_ADDR, etc.
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	viper.SetDefault("server.port", "3000")
	viper.SetDefault("dd.agent.addr", "localhost:8125")
	viper.SetDefault("dd.apm.addr", "localhost:8126")
	viper.SetDefault("app.env", "development")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			panic(err)
		}
	}

	return &Config{
		Port:        viper.GetString("server.port"),
		DatadogAddr: viper.GetString("dd.agent.addr"),
		APMAddr:     viper.GetString("dd.apm.addr"),
		AppEnv:      viper.GetString("app.env"),
	}
}

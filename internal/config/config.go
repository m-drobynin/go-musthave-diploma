package config

import (
	"flag"

	"github.com/caarlos0/env/v6"
)

type AppConfig struct {
	RunAddress           string `env:"RUN_ADDRESS"`
	DatabaseURI          string `env:"DATABASE_URI"`
	AccuralSystemAddress string `env:"ACCRUAL_SYSTEM_ADDRESS"`
	JWTSecret            string `env:"JWT_SECRET"`
}

func GetAppConfig() (*AppConfig, error) {
	config := AppConfig{}

	flag.StringVar(&config.RunAddress, "a", config.RunAddress, "run address")
	flag.StringVar(&config.DatabaseURI, "d", config.DatabaseURI, "database connection string")
	flag.StringVar(&config.AccuralSystemAddress, "r", config.AccuralSystemAddress, "accural system address")
	flag.StringVar(&config.JWTSecret, "token", config.JWTSecret, "jwt secret string")
	flag.Parse()

	var envConfig AppConfig
	err := env.Parse(&envConfig)

	if err != nil {
		return nil, err
	}

	if envConfig.RunAddress != "" {
		config.RunAddress = envConfig.RunAddress
	}

	if envConfig.DatabaseURI != "" {
		config.DatabaseURI = envConfig.DatabaseURI
	}

	if envConfig.AccuralSystemAddress != "" {
		config.AccuralSystemAddress = envConfig.AccuralSystemAddress
	}

	if envConfig.JWTSecret != "" {
		config.JWTSecret = envConfig.JWTSecret
	}

	return &config, nil
}

package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Host   string        `mapstructure:"host"`
	Port   string        `mapstructure:"port"`
	Ticker time.Duration `mapstructure:"ticker"`
}

func NewConfig() *Config {
	_ = godotenv.Load(".env")
	cfg := &Config{}
	cfg.Host = os.Getenv("HOST")
	cfg.Port = os.Getenv("PORT")
	t := os.Getenv("TICKER")
	var err error
	cfg.Ticker, err = time.ParseDuration(t)
	if err != nil {
		panic(err)
	}
	return cfg
}

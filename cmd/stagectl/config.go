package main

import (
	"fmt"
	"os"
)

type Config struct {
	Addr    string
	DataDir string
}

func LoadConfig() (Config, error) {
	addr := envOr("STAGECTL_ADDR", ":8080")
	dataDir := envOr("STAGECTL_DATA", "data")
	cfg := Config{Addr: addr, DataDir: dataDir}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func (c Config) Validate() error {
	if c.Addr == "" {
		return fmt.Errorf("config: addr is empty")
	}
	if c.DataDir == "" {
		return fmt.Errorf("config: data dir is empty")
	}
	return nil
}

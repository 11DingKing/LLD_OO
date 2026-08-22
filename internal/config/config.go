package config

import "os"

type Config struct {
	DatabasePath      string
	HTTPAddress       string
	SessionTTLSeconds int
}

func Load() Config {
	db := os.Getenv("LLDOO_DB")
	if db == "" {
		db = "lldoo.db"
	}
	addr := os.Getenv("LLDOO_HTTP")
	if addr == "" {
		addr = ":8080"
	}
	return Config{DatabasePath: db, HTTPAddress: addr, SessionTTLSeconds: 3600}
}

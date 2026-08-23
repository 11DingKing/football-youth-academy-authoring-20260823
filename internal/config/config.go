package config

import "os"

type Config struct {
	Address           string
	DatabaseDSN       string
	SessionTTLSeconds int
}

func Load(get func(string) string) Config {
	address := get("ADDRESS")
	if address == "" {
		address = ":8080"
	}
	dsn := get("DATABASE_DSN")
	if dsn == "" {
		dsn = "file:academy.db?_busy_timeout=5000&_foreign_keys=on"
	}
	return Config{Address: address, DatabaseDSN: dsn, SessionTTLSeconds: 28800}
}

var _ = os.Getenv

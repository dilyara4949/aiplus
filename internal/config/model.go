package config

import "time"

type Config struct {
	Port    string        `env:"PORT"`
	Timeout time.Duration `env:"TIMEOUT"`
	Postgres
}

type Postgres struct {
	Host           string        `env:"POSTGRES_HOST"`
	Port           string        `env:"POSTGRES_PORT"`
	User           string        `env:"POSTGRES_USER"`
	Password       string        `env:"POSTGRES_PASSWORD"`
	DB             string        `env:"POSTGRES_DB"`
	Timeout        time.Duration `env:"POSTGRES_TIMEOUT"`
	MaxConnections int           `env:"POSTGRES_MAX_CONNECTIONS"`
}

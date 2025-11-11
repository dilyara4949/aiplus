package config

import (
	"fmt"
	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

func Parse() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		fmt.Println(".env file not found")
	}

	c := new(Config)

	err := env.Parse(c)

	return c, err
}

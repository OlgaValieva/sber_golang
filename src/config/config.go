package config

import (
 "fmt"
 "os"
 "strings"
)

type Config struct {
 Port string
 DatabaseURL string
}

func Load() (Config, error) {
 c := Config{Port: os.Getenv("PORT"), DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL"))}
 if c.Port == "" { c.Port = "8080" }
 if c.DatabaseURL == "" { return Config{}, fmt.Errorf("DATABASE_URL is required") }
 return c, nil
}

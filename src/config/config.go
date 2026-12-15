package config

import "os"

type EnvConfig struct {
	Port       string
	DbHost     string
	DbPort     string
	DbUser     string
	DbName     string
	DbPassword string
	DbSchema   string
}

func GetEnv() *EnvConfig {
	return &EnvConfig{
		Port:       os.Getenv("PORT"),
		DbHost:     os.Getenv("DB_HOST"),
		DbPort:     os.Getenv("DB_PORT"),
		DbUser:     os.Getenv("DB_USER"),
		DbName:     os.Getenv("DB_NAME"),
		DbPassword: os.Getenv("DB_PASSWORD"),
		DbSchema:   os.Getenv("DB_SCHEMA"),
	}
}

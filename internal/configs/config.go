package configs

import (
	"SOCIAL/internal/env"
	"time"
)

type Config struct {
	Addr   string
	Db     DbConfig
	Env    string
	ApiUrl string
	Mail   mailConfig
}

type mailConfig struct {
	Exp time.Duration
}

type DbConfig struct {
	Addr         string
	MaxOpenConns int
	MaxIdleConns int
	MaxIdleTime  string
}

func LoadConfig() (Config, error) {
	cfg := Config{
		Addr:   env.GetString("ADDR", ":3000"),
		ApiUrl: env.GetString("EXTERNAL_URL", "localhost:3000"),
		Db: DbConfig{
			Addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost/social?sslmode=disable"),
			MaxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			MaxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			MaxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		Env: env.GetString("env", "dev"),
		Mail: mailConfig{
			Exp: time.Hour * 24 * 3, //3 days
		},
	}
	return cfg, nil
}

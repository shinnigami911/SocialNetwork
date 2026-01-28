package configs

import (
	"SOCIAL/internal/env"
	"time"
)

type Config struct {
	Addr        string
	Db          DbConfig
	Env         string
	ApiUrl      string
	Mail        mailConfig
	FrontendURL string
	Auth        authConfig
	Rediscfg    redisConfig
}

type mailConfig struct {
	Exp       time.Duration
	SendGrid  sendGridConfig
	MailTrap  mailTrapConfig
	FromEmail string
}

type sendGridConfig struct {
	ApiKey string
}

type mailTrapConfig struct {
	ApiKey string
}

type authConfig struct {
	BasicAuthConfig basicAuthConfig
	TokenAuthConfig tokenAuthConfig
}

type basicAuthConfig struct {
	Username string
	Password string
}

type tokenAuthConfig struct {
	Secret string
	Expiry time.Duration
	Iss    string
}
type DbConfig struct {
	Addr         string
	MaxOpenConns int
	MaxIdleConns int
	MaxIdleTime  string
}

type redisConfig struct {
	Addr     string
	Password string
	Db       int
	Enabled  bool
}

func LoadConfig() (*Config, error) {
	cfg := Config{
		Addr:        env.GetString("ADDR", ":3000"),
		ApiUrl:      env.GetString("EXTERNAL_URL", "localhost:3000"),
		FrontendURL: env.GetString("FRONTEND_URL", "http://localhost:4000"),
		Db: DbConfig{
			Addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost/social?sslmode=disable"),
			MaxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			MaxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			MaxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		Env: env.GetString("ENV", "dev"),
		Mail: mailConfig{
			Exp: time.Hour * 24 * 3, //3 days
			SendGrid: sendGridConfig{
				ApiKey: env.GetString("SENDGRID_API_KEY", "API_KEY"),
			},
			MailTrap: mailTrapConfig{
				ApiKey: env.GetString("MAILTRAP_API_KEY", "API_KEY"),
			},
			FromEmail: env.GetString("FROM_EMAIL", "socialnetwork@gamil.com"),
		},
		Auth: authConfig{
			BasicAuthConfig: basicAuthConfig{
				Username: env.GetString("AUTH_BASIC_USER", "admin"),
				Password: env.GetString("AUTH_BASIC_PASS", "admin"),
			},
			TokenAuthConfig: tokenAuthConfig{
				Secret: env.GetString("AUTH_TOKEN_SECRET", "admin"),
				Expiry: time.Hour * 24 * 3,
				Iss:    env.GetString("TOKEN_HOST", "socialnetwork"),
			},
		},
		Rediscfg: redisConfig{
			Addr:     env.GetString("REDIS_ADDR", "localhost:6379"),
			Password: env.GetString("REDIS_PASSWORD", ""),
			Db:       env.GetInt("REDIS_DB", 0),
			Enabled:  env.GetBool("REDIS_ENABLED", true),
		},
	}
	return &cfg, nil
}

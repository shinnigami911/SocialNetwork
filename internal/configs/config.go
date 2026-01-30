package configs

import (
	"github.com/shinnigami911/SocialNetwork/internal/env"
	"time"
)

type Config struct {
	Addr              string
	Db                DbConfig
	Env               string
	ApiUrl            string
	Mail              MailConfig
	FrontendURL       string
	Auth              AuthConfig
	Rediscfg          RedisConfig
	RateLimiterConfig RateLimiterConfig
}

type MailConfig struct {
	Exp       time.Duration
	SendGrid  SendGridConfig
	MailTrap  MailTrapConfig
	FromEmail string
}

type SendGridConfig struct {
	ApiKey string
}

type MailTrapConfig struct {
	ApiKey string
}

type AuthConfig struct {
	BasicAuthConfig BasicAuthConfig
	TokenAuthConfig TokenAuthConfig
}

type BasicAuthConfig struct {
	Username string
	Password string
}

type TokenAuthConfig struct {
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

type RedisConfig struct {
	Addr     string
	Password string
	Db       int
	Enabled  bool
}

type RateLimiterConfig struct {
	RequestsPerTimeFrame int
	TimeFrame            time.Duration
	Enabled              bool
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
		Mail: MailConfig{
			Exp: time.Hour * 24 * 3, //3 days
			SendGrid: SendGridConfig{
				ApiKey: env.GetString("SENDGRID_API_KEY", "API_KEY"),
			},
			MailTrap: MailTrapConfig{
				ApiKey: env.GetString("MAILTRAP_API_KEY", "API_KEY"),
			},
			FromEmail: env.GetString("FROM_EMAIL", "socialnetwork@gamil.com"),
		},
		Auth: AuthConfig{
			BasicAuthConfig: BasicAuthConfig{
				Username: env.GetString("AUTH_BASIC_USER", "admin"),
				Password: env.GetString("AUTH_BASIC_PASS", "admin"),
			},
			TokenAuthConfig: TokenAuthConfig{
				Secret: env.GetString("AUTH_TOKEN_SECRET", "admin"),
				Expiry: time.Hour * 24 * 3,
				Iss:    env.GetString("TOKEN_HOST", "socialnetwork"),
			},
		},
		Rediscfg: RedisConfig{
			Addr:     env.GetString("REDIS_ADDR", "localhost:6379"),
			Password: env.GetString("REDIS_PASSWORD", ""),
			Db:       env.GetInt("REDIS_DB", 0),
			Enabled:  env.GetBool("REDIS_ENABLED", true),
		},
		RateLimiterConfig: RateLimiterConfig{
			RequestsPerTimeFrame: env.GetInt("RATELIMITER_REQUEST_COUNT", 20),
			TimeFrame:            time.Second * 5,
			Enabled:              env.GetBool("RATE_LIMITER_ENABLED", true),
		},
	}
	return &cfg, nil
}

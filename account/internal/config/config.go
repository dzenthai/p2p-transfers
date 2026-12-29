package config

import (
	"account/internal/env"
	"flag"
	"time"
)

type Config struct {
	AppPort int
	AppEnv  string
	DB
	Mailer
	JWT
	RefreshToken
}

type DB struct {
	DBDSN          string
	DBMaxOpenConns int
	DBMaxIdleConns int
	DBMaxIdleTime  time.Duration
}

type Mailer struct {
	MailerAPIKey string
	MailerSender string
}

type JWT struct {
	JWTSecret   string
	JWTLifetime time.Duration
}

type RefreshToken struct {
	RefreshLifetime time.Duration
}

func Load() Config {
	var cfg Config

	flag.IntVar(&cfg.AppPort, "port", env.GetInt("PORT", 4000), "server port")
	flag.StringVar(&cfg.AppEnv, "env", env.GetString("ENV", "dev"), "server environment dev|stage|prod")

	flag.StringVar(&cfg.DBDSN, "db-dsn", env.GetString("DB_DSN", "postgres://dzenthai:pa55word@localhost:5432/account"), "postgres data source name")
	flag.IntVar(&cfg.DBMaxOpenConns, "max-open-conns", env.GetInt("DB_MAX_OPEN_CONNS", 25), "postgres max open connections")
	flag.IntVar(&cfg.DBMaxIdleConns, "max-idle-conns", env.GetInt("DB_MAX_IDLE_CONNS", 25), "postgres max idle connections")
	flag.DurationVar(&cfg.DBMaxIdleTime, "max-idle-time", env.GetDuration("DB_MAX_IDLE_TIME", 15*time.Minute), "postgres max idle time")

	flag.StringVar(&cfg.MailerAPIKey, "mailer-api-key", env.GetString("MAILER_API_KEY", "-"), "mailer api key")
	flag.StringVar(&cfg.MailerSender, "mailer-sender", env.GetString("MAILER_SENDER", "-"), "mailer sender")

	flag.StringVar(&cfg.JWTSecret, "jwt-secret", env.GetString("JWT_SECRET", "-"), "jwt secret key")
	flag.DurationVar(&cfg.JWTLifetime, "jwt-lifetime", env.GetDuration("JWT_LIFETIME", 24*time.Hour), "jwt lifetime")

	flag.DurationVar(&cfg.RefreshLifetime, "refresh-lifetime", env.GetDuration("REFRESH_LIFETIME", 96*time.Hour), "refresh token lifetime")
	flag.Parse()

	return cfg
}

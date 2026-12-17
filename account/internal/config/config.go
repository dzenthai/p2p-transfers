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
	JWT
}

type DB struct {
	DBDSN          string
	DBMaxOpenConns int
	DBMaxIdleConns int
	DBMaxIdleTime  time.Duration
}

type JWT struct {
	JWTSecret string
}

func Load() Config {
	var cfg Config

	flag.IntVar(&cfg.AppPort, "port", env.GetInt("PORT", 4000), "server port")
	flag.StringVar(&cfg.AppEnv, "env", env.GetString("ENV", "dev"), "server environment dev|stage|prod")
	flag.StringVar(&cfg.DBDSN, "db-dsn", env.GetString("DB_DSN", "postgres://dzenthai:pa55word@localhost:5432/account"), "postgres data source name")
	flag.IntVar(&cfg.DBMaxOpenConns, "max-open-conns", env.GetInt("DB_MAX_OPEN_CONNS", 25), "postgres max open connections")
	flag.IntVar(&cfg.DBMaxIdleConns, "max-idle-conns", env.GetInt("DB_MAX_IDLE_CONNS", 25), "postgres max idle connections")
	flag.DurationVar(&cfg.DBMaxIdleTime, "max-idle-time", env.GetDuration("DB_MAX_IDLE_TIME", 15*time.Minute), "postgres max idle time")
	flag.StringVar(&cfg.JWTSecret, "jwt-secret", env.GetString("JWT_SECRET", "-"), "jwt secret key")
	flag.Parse()

	return cfg
}

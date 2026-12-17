package config

import (
	"account/internal/env"
	"flag"
)

type Config struct {
	Port int
	Env  string
	JWT
}

type JWT struct {
	secret string
}

func Load() Config {
	var cfg Config

	flag.IntVar(&cfg.Port, "port", env.GetInt("PORT", 4000), "server port")
	flag.StringVar(&cfg.Env, "env", env.GetString("ENV", "dev"), "server environment dev|stage|prod")
	flag.StringVar(&cfg.JWT.secret, "jwt-secret", env.GetString("JWT_SECRET", "-"), "jwt secret key")
	flag.Parse()

	return cfg
}

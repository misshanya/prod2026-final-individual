package config

import (
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	HttpSrv  httpServer
	Postgres postgres
	Valkey   valkey
	Admin    admin
	JWT      jwt
	Pollers  pollers
}

type httpServer struct {
	Addr string `env:"SERVER_ADDR" env-default:":8080"`
}

type postgres struct {
	URL      string `env:"POSTGRES_URL" env-required:"true"`
	MaxConns int32  `env:"POSTGRES_MAX_CONNS" env-default:"100"`
}

type valkey struct {
	Addr     string `env:"VALKEY_ADDR"`
	Password string `env:"VALKEY_PASSWORD"`
}

type admin struct {
	Email    string `env:"ADMIN_EMAIL" env-required:"true"`
	Password string `env:"ADMIN_PASSWORD" env-required:"true"`
}

type jwt struct {
	Secret string `env:"JWT_SECRET" env-default:"secret"`
}

type pollers struct {
	EnginePollerInterval        time.Duration `env:"ENGINE_POLLER_INTERVAL" env-default:"10s"`
	NotificationsPollerInterval time.Duration `env:"NOTIFICATIONS_POLLER_INTERVAL" env-default:"10s"`
	GuardrailWorkerInterval     time.Duration `env:"GUARDRAIL_WORKER_INTERVAL" env-default:"1m"`
}

func New() (*Config, error) {
	var cfg Config

	// Read .env file
	// If failed to read file, will try ReadEnv
	if err := cleanenv.ReadConfig(".env", &cfg); err == nil {
		return &cfg, nil
	}

	// Read env
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

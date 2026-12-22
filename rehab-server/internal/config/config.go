package config

import "os"

type Config struct {
	DatabaseURL, RedisURL, AgentURL, TokenSecret, ListenAddr string
	CORSOrigins                                              []string
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Load() Config {
	return Config{
		DatabaseURL: env("REHAB_DATABASE_URL", "postgresql://postgres:postgres@127.0.0.1:5432/rehab_platform"),
		RedisURL:    env("REHAB_REDIS_URL", "redis://127.0.0.1:6379"),
		AgentURL:    env("REHAB_AGENT_URL", "http://127.0.0.1:8101"),
		TokenSecret: env("REHAB_TOKEN_SECRET", "change-me-in-production"),
		ListenAddr:  env("REHAB_LISTEN_ADDR", "127.0.0.1:8100"),
		CORSOrigins: []string{"http://localhost:5500", "http://127.0.0.1:5500", "null"},
	}
}

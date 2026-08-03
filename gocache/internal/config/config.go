package config

import (
	"flag"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port            uint
	Verbose         bool
	CleanupInterval time.Duration
}

func Load() *Config {
	cfg := &Config{}

	flag.UintVar(&cfg.Port, "port", getEnvUint("GOCACHE_PORT", 6969), "server port")
	flag.BoolVar(&cfg.Verbose, "v", getEnvBool("GOCACHE_VERBOSE", false), "enable logging")
	flag.DurationVar(&cfg.CleanupInterval, "cleanup", getEnvDuration("GOCACHE_CLEANUP", 10*time.Second), "cleanup interval")
	flag.Parse()

	return cfg
}

func getEnvUint(key string, fallback uint) uint {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseUint(v, 10, 32); err == nil {
			return uint(n)
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

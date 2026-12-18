package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

type Config struct {
	Env     string
	Name    string
	Host    string
	Port    string
	BaseURL string
}

func Load() Config {
	return Config{
		Env:     getenv("APP_ENV", "development"),
		Name:    getenv("APP_NAME", "Portoku"),
		Host:    getenv("SERVER_HOST", "127.0.0.1"),
		Port:    getenv("SERVER_PORT", "3000"),
		BaseURL: getenv("SITE_BASE_URL", ""),
	}
}

func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, c.Port)
}

func (c Config) IsDevelopment() bool {
	return c.Env == "development"
}

func NormalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}

	u, err := url.Parse(raw)
	if err != nil ||
		(u.Scheme != "http" && u.Scheme != "https") ||
		u.Host == "" ||
		u.User != nil ||
		u.RawQuery != "" ||
		u.Fragment != "" {
		return "", fmt.Errorf("invalid SITE_BASE_URL %q", raw)
	}

	u.Path = strings.TrimRight(u.Path, "/")
	return u.String(), nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func (c Config) String() string {
	return fmt.Sprintf("%s (%s) on %s", c.Name, c.Env, c.Addr())
}

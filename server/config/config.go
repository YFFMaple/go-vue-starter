package config

import (
	_ "embed"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/goccy/go-yaml"
)

//go:embed application.yaml
var defaults []byte

type Config struct {
	Server struct {
		Address      string        `yaml:"address"`
		ReadTimeout  time.Duration `yaml:"readTimeout"`
		WriteTimeout time.Duration `yaml:"writeTimeout"`
		IdleTimeout  time.Duration `yaml:"idleTimeout"`
	} `yaml:"server"`
	Database struct {
		DSN                string        `yaml:"-"`
		MaxOpenConns       int           `yaml:"maxOpenConns"`
		ConnectionLifetime time.Duration `yaml:"connectionLifetime"`
		Migrations         string        `yaml:"migrations"`
	} `yaml:"database"`
	Security struct {
		SecureCookie  bool   `yaml:"secureCookie"`
		JWTSecret     string `yaml:"-"`
		AdminPassword string `yaml:"-"`
	} `yaml:"security"`
}

func Load(command string) (Config, error) {
	var cfg Config
	if err := yaml.UnmarshalWithOptions(defaults, &cfg, yaml.Strict()); err != nil {
		return cfg, err
	}
	if path := os.Getenv("APP_CONFIG"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return cfg, err
		}
		if err := yaml.UnmarshalWithOptions(raw, &cfg, yaml.Strict()); err != nil {
			return cfg, err
		}
	}
	cfg.Database.DSN = os.Getenv("MYSQL_DSN")
	if cfg.Database.DSN == "" {
		return cfg, errors.New("请设置 MYSQL_DSN")
	}
	switch command {
	case "seed":
		cfg.Security.AdminPassword = os.Getenv("ADMIN_PASSWORD")
		if n := len(cfg.Security.AdminPassword); n < 12 || n > 72 {
			return cfg, errors.New("ADMIN_PASSWORD 需要 12 到 72 字节")
		}
	case "serve":
		cfg.Security.JWTSecret = os.Getenv("JWT_SECRET")
		if len(cfg.Security.JWTSecret) < 32 {
			return cfg, errors.New("JWT_SECRET 至少 32 字节")
		}
		if addr := os.Getenv("HTTP_ADDR"); addr != "" {
			cfg.Server.Address = addr
		}
		if val := os.Getenv("COOKIE_SECURE"); val != "" {
			secure, err := strconv.ParseBool(val)
			if err != nil {
				return cfg, err
			}
			cfg.Security.SecureCookie = secure
		}
	}
	return cfg, nil
}

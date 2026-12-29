package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "override.yaml")
	if err := os.WriteFile(path, []byte("server:\n  address: localhost:8070\n  writeTimeout: 23s\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_CONFIG", path)
	t.Setenv("MYSQL_DSN", "test")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load("migrate"); err != nil {
		t.Fatal(err)
	}
	if _, err := Load("serve"); err == nil {
		t.Fatal("missing signing key accepted")
	}
	t.Setenv("JWT_SECRET", strings.Repeat("x", 32))
	t.Setenv("HTTP_ADDR", "localhost:8090")
	t.Setenv("COOKIE_SECURE", "false")
	c, err := Load("serve")
	if err != nil {
		t.Fatal(err)
	}
	if c.Server.Address != "localhost:8090" || c.Security.SecureCookie || c.Server.ReadTimeout != 10*time.Second || c.Server.WriteTimeout != 23*time.Second {
		t.Fatal("environment override or YAML duration failed")
	}
}

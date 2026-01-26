package application

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMustLoadWithConfigFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "cfg.yaml")
	content := `
env: local
postgres:
  host: localhost
  port: 5432
  user: user
  password: pass
  database: testdb
  maxConns: 2
  minConns: 1
  maxConnLifetime: 1m
  maxConnIdleTime: 1m
  healthCheckPeriod: 1m
server:
  host: 0.0.0.0
  port: 8081
  timeout: 1s
  idle_timeout: 1s
  shutdown_timeout: 1s
  delivery_check_interval: 0s
`
	if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	origArgs := os.Args
	defer func() { os.Args = origArgs }()
	os.Args = []string{"test-binary"}

	origCmd := flag.CommandLine
	flag.CommandLine = flag.NewFlagSet("test", flag.ExitOnError)
	defer func() { flag.CommandLine = origCmd }()

	_ = os.Setenv("CONFIG_PATH", configPath)
	defer func() { _ = os.Unsetenv("CONFIG_PATH") }()

	cfg := MustLoad()
	if cfg.Server.DeliveryCheck != 10*time.Second {
		t.Fatalf("expected default delivery check 10s, got %v", cfg.Server.DeliveryCheck)
	}
	if cfg.Server.Port != 8081 || cfg.Postgres.Host != "localhost" {
		t.Fatalf("unexpected config values: %+v", cfg)
	}
}

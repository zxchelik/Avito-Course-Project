package application

import "testing"

func TestPostgresDSN(t *testing.T) {
	t.Parallel()
	cfg := Postgres{
		Host:     "localhost",
		Port:     "5432",
		Username: "user",
		Password: "pass",
		Database: "db",
	}
	if cfg.DSN() != "postgres://user:pass@localhost:5432/db" {
		t.Fatalf("unexpected dsn: %s", cfg.DSN())
	}
}

func TestServerAddress(t *testing.T) {
	t.Parallel()
	s := Server{Host: "0.0.0.0", Port: 8080}
	if s.Address() != "0.0.0.0:8080" {
		t.Fatalf("unexpected address: %s", s.Address())
	}
}

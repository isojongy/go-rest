package config

import "testing"

func TestLoadDatabaseDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Postgres.DSN != "postgres://postgres:postgres@localhost:5432/go_rest?sslmode=disable" {
		t.Fatalf("unexpected postgres DSN: %q", cfg.Postgres.DSN)
	}

	if cfg.Postgres.MaxOpenConns != 25 {
		t.Fatalf("unexpected max open conns: %d", cfg.Postgres.MaxOpenConns)
	}

	if cfg.Mongo.URI != "mongodb://localhost:27017" {
		t.Fatalf("unexpected mongo URI: %q", cfg.Mongo.URI)
	}

	if cfg.Mongo.AuditTTLHours != 168 {
		t.Fatalf("unexpected audit TTL hours: %d", cfg.Mongo.AuditTTLHours)
	}
}

func TestLoadDatabaseOverrides(t *testing.T) {
	t.Setenv("POSTGRES_DSN", "postgres://app:secret@db:5432/app?sslmode=disable")
	t.Setenv("POSTGRES_MAX_IDLE_CONNS", "9")
	t.Setenv("MONGO_DATABASE", "auditdb")
	t.Setenv("MONGO_AUDIT_TTL_HOURS", "24")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Postgres.DSN != "postgres://app:secret@db:5432/app?sslmode=disable" {
		t.Fatalf("unexpected postgres DSN override: %q", cfg.Postgres.DSN)
	}

	if cfg.Postgres.MaxIdleConns != 9 {
		t.Fatalf("unexpected max idle conns override: %d", cfg.Postgres.MaxIdleConns)
	}

	if cfg.Mongo.Database != "auditdb" {
		t.Fatalf("unexpected mongo database override: %q", cfg.Mongo.Database)
	}

	if cfg.Mongo.AuditTTLHours != 24 {
		t.Fatalf("unexpected audit TTL override: %d", cfg.Mongo.AuditTTLHours)
	}
}

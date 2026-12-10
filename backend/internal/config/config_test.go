package config

import (
	"strings"
	"testing"
)

func TestLoadFromRequiresDatabaseAndJWTSettings(t *testing.T) {
	_, err := LoadFrom(func(string) string { return "" })
	if err == nil {
		t.Fatal("LoadFrom() expected an error for missing required variables")
	}
	for _, key := range []string{"DB_HOST", "DB_NAME", "DB_USER", "DB_PASS", "JWT_SECRET"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("LoadFrom() error does not mention %s: %v", key, err)
		}
	}
}

func TestLoadFromUsesDefaults(t *testing.T) {
	values := map[string]string{
		"DB_HOST":    "localhost",
		"DB_NAME":    "pengajuan_cuti",
		"DB_USER":    "root",
		"DB_PASS":    "not-stored",
		"JWT_SECRET": "test-secret",
	}
	cfg, err := LoadFrom(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}

	if cfg.ServerAddr != ":8080" || cfg.DBPort != "5432" || cfg.UploadDir != "./uploads" || cfg.CORSOrigin != "http://localhost:3000" || cfg.DBName != "pengajuan_cuti" {
		t.Errorf("LoadFrom() defaults not applied: %+v", cfg)
	}
}

package database

import (
	"context"
	"os"
	"testing"
	"time"

	"pengajuan-cuti/backend/internal/config"
)

func TestPostgresConnectionFromEnvironment(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION=1 to test a local PostgreSQL connection")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	db, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var version string
	if err := db.QueryRowContext(ctx, "SELECT current_setting('server_version')").Scan(&version); err != nil {
		t.Fatalf("read PostgreSQL version: %v", err)
	}
	t.Logf("connected to PostgreSQL %s", version)
}

func TestSeededReferenceAndEmployeeCounts(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION=1 to verify local PostgreSQL seed data")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	db, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var opdCount, leaveTypeCount, employeeCount int
	err = db.QueryRowContext(context.Background(), `
		SELECT
			(SELECT COUNT(*) FROM opd),
			(SELECT COUNT(*) FROM jenis_cuti),
			(SELECT COUNT(*) FROM pegawai)
	`).Scan(&opdCount, &leaveTypeCount, &employeeCount)
	if err != nil {
		t.Fatalf("count seeded data: %v", err)
	}
	if opdCount != 4 || leaveTypeCount != 5 || employeeCount != 13 {
		t.Fatalf("seed counts = (%d OPDs, %d leave types, %d employees), want (4, 5, 13)",
			opdCount, leaveTypeCount, employeeCount)
	}
}

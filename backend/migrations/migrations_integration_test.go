package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"pengajuan-cuti/backend/internal/config"
	"pengajuan-cuti/backend/internal/database"
	"pengajuan-cuti/backend/seed"
)

func TestMigrationsAndSeederFromEmptyDatabase(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION=1 to test migrations and seeder against PostgreSQL")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	adminConfig := cfg
	adminConfig.DBName = "postgres"
	adminDB, err := database.Open(adminConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer adminDB.Close()

	dbName := fmt.Sprintf("pengajuan_cuti_migration_test_%d", time.Now().UnixNano())
	if _, err := adminDB.ExecContext(context.Background(), "CREATE DATABASE "+dbName); err != nil {
		t.Fatalf("create empty integration database: %v", err)
	}
	var testDB *sql.DB
	defer func() {
		if testDB != nil {
			if err := testDB.Close(); err != nil {
				t.Errorf("close integration database: %v", err)
			}
		}
		if _, err := adminDB.ExecContext(context.Background(), "DROP DATABASE "+dbName); err != nil {
			t.Errorf("drop integration database: %v", err)
		}
	}()

	testConfig := cfg
	testConfig.DBName = dbName
	testDB, err = database.Open(testConfig)
	if err != nil {
		t.Fatalf("connect to empty integration database: %v", err)
	}
	ctx := context.Background()

	if err := Up(ctx, testDB); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := Up(ctx, testDB); err != nil {
		t.Fatalf("rerun migrations: %v", err)
	}
	if err := seed.Run(ctx, testDB); err != nil {
		t.Fatalf("run seeder: %v", err)
	}
	if err := seed.Run(ctx, testDB); err != nil {
		t.Fatalf("rerun seeder: %v", err)
	}

	for _, check := range []struct {
		table string
		want  int
	}{
		{table: "schema_migrations", want: 1},
		{table: "opd", want: 4},
		{table: "jenis_cuti", want: 5},
		{table: "pegawai", want: 13},
	} {
		var count int
		if err := testDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+check.table).Scan(&count); err != nil {
			t.Fatalf("count seeded rows in %s: %v", check.table, err)
		}
		if count != check.want {
			t.Errorf("%s count = %d, want %d", check.table, count, check.want)
		}
	}

	var passwordHash string
	if err := testDB.QueryRowContext(ctx, "SELECT password_hash FROM pegawai WHERE nip = $1", "199401302019021001").Scan(&passwordHash); err != nil {
		t.Fatalf("load seeded password hash: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte("199401302019021001")); err != nil {
		t.Errorf("seeded initial password does not match NIP: %v", err)
	}
}

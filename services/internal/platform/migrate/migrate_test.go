package migrate

import (
	"testing"
	"testing/fstest"
)

func TestLoadOrdersAndChecksums(t *testing.T) {
	fsys := fstest.MapFS{
		"0002_second.sql": &fstest.MapFile{Data: []byte("SELECT 2;")},
		"0001_first.sql":  &fstest.MapFile{Data: []byte("SELECT 1;")},
		"README.md":       &fstest.MapFile{Data: []byte("ignored")},
	}
	migrations, err := Load(fsys)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(migrations) != 2 {
		t.Fatalf("want 2 migrations, got %d", len(migrations))
	}
	if migrations[0].Version != "0001" || migrations[1].Version != "0002" {
		t.Fatalf("unexpected order: %+v", migrations)
	}
	if migrations[0].Checksum == "" || migrations[0].Checksum == migrations[1].Checksum {
		t.Fatalf("checksums not derived per file")
	}
}

func TestLoadRejectsBadNames(t *testing.T) {
	fsys := fstest.MapFS{"1_short.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}}
	if _, err := Load(fsys); err == nil {
		t.Fatal("expected naming error")
	}
}

func TestLoadRejectsDuplicateVersion(t *testing.T) {
	fsys := fstest.MapFS{
		"0001_a.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
		"0001_b.sql": &fstest.MapFile{Data: []byte("SELECT 2;")},
	}
	if _, err := Load(fsys); err == nil {
		t.Fatal("expected duplicate version error")
	}
}

func TestLoadRejectsEmpty(t *testing.T) {
	if _, err := Load(fstest.MapFS{}); err == nil {
		t.Fatal("expected empty directory error")
	}
}

func TestRunnerRejectsUnsafeTable(t *testing.T) {
	runner := NewRunner(nil)
	runner.Table = "public.schema_migration; DROP TABLE app.user_account"
	if _, err := runner.table(); err == nil {
		t.Fatal("expected table validation error")
	}
}

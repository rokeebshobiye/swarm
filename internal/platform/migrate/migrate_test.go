package migrate

import (
	"testing"
	"testing/fstest"
)

func TestLoadOrdersMigrationsAndCalculatesChecksums(t *testing.T) {
	files := fstest.MapFS{
		"000002_second.sql": {Data: []byte("SELECT 2;")},
		"000001_first.sql":  {Data: []byte("SELECT 1;")},
	}

	migrations, err := Load(files)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(migrations) != 2 || migrations[0].Version != 1 || migrations[1].Version != 2 {
		t.Fatalf("Load() returned unexpected order: %#v", migrations)
	}
	if migrations[0].Checksum == "" {
		t.Fatal("Load() returned an empty checksum")
	}
}

func TestLoadRejectsDuplicateVersions(t *testing.T) {
	files := fstest.MapFS{
		"000001_first.sql": {Data: []byte("SELECT 1;")},
		"000001_other.sql": {Data: []byte("SELECT 2;")},
	}

	if _, err := Load(files); err == nil {
		t.Fatal("Load() error = nil, want duplicate version error")
	}
}

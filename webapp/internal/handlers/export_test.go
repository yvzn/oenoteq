package handlers

import (
	"database/sql"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestExportDatabase(t *testing.T) {
	harness, _ := setupHandlerWithDB(t)
	createTestAppellation(t, harness, "Chablis")
	createTestAppellation(t, harness, "Sancerre")

	resp := harness.Do("GET", "/export", nil)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Type"); got != "application/vnd.sqlite3" {
		t.Errorf("Expected sqlite content type, got %q", got)
	}
	if got := resp.Header.Get("Content-Disposition"); !strings.HasPrefix(got, `attachment; filename="cellar-`) || !strings.HasSuffix(got, `.db"`) {
		t.Errorf("Expected attachment disposition, got %q", got)
	}

	file := filepath.Join(t.TempDir(), "export.db")
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Reading body: %v", err)
	}
	if err := os.WriteFile(file, data, 0o600); err != nil {
		t.Fatalf("Writing export: %v", err)
	}

	exported, err := sql.Open("sqlite", "file:"+file+"?mode=ro")
	if err != nil {
		t.Fatalf("Opening export: %v", err)
	}
	defer exported.Close()

	var integrity string
	if err := exported.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatalf("Expected integrity ok, got %q (err %v)", integrity, err)
	}

	var appellations int
	if err := exported.QueryRow("SELECT COUNT(*) FROM appellation").Scan(&appellations); err != nil {
		t.Fatalf("Counting appellations: %v", err)
	}
	if appellations != 2 {
		t.Errorf("Expected 2 appellations in export, got %d", appellations)
	}

	var migrations int
	if err := exported.QueryRow("SELECT COUNT(*) FROM schema_version").Scan(&migrations); err != nil || migrations == 0 {
		t.Errorf("Expected schema_version rows in export, got %d (err %v)", migrations, err)
	}
}

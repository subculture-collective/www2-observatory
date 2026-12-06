package ingest

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"

	"github.com/onnwee/www2-observatory/internal/config"
	"github.com/onnwee/www2-observatory/internal/db"
)

func TestRotatedArchiveIsReadOnce(t *testing.T) {
	dir := t.TempDir()
	active := filepath.Join(dir, "access.jsonl")
	archive := filepath.Join(dir, "access-2026-11-16T08-12-45.210-size.jsonl.gz")
	line := "{\"ts\":1000,\"request\":{\"host\":\"www2.onnwee.me\",\"remote_ip\":\"203.0.113.42\",\"uri\":\"/\",\"method\":\"GET\"},\"status\":200}\n"
	file, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(file)
	if _, err := gz.Write([]byte(line)); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(active, nil, 0600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{DBPath: filepath.Join(dir, "db.sqlite3"), CaddyLog: active, AllowedHosts: "www2.onnwee.me", SessionMinutes: 30}
	i := New(cfg, []byte("test-key"))
	counts, err := i.IngestOnce()
	if err != nil {
		t.Fatal(err)
	}
	if counts["access"] != 1 {
		t.Fatalf("first pass ingested %d archive rows, want 1", counts["access"])
	}

	conn, err := db.Connect(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	info, err := os.Stat(archive)
	if err != nil {
		t.Fatal(err)
	}
	var offset int64
	if err := conn.QueryRow("SELECT offset FROM ingest_state WHERE source LIKE 'access:%' AND offset > 0").Scan(&offset); err != nil {
		t.Fatal(err)
	}
	if offset != info.Size() {
		t.Fatalf("archive state offset %d, want compressed size %d", offset, info.Size())
	}

	// Replace the archive with unreadable bytes of the same size: a second
	// pass that opened it again would fail to decompress it.
	if err := os.WriteFile(archive, make([]byte, info.Size()), 0600); err != nil {
		t.Fatal(err)
	}
	counts, err = i.IngestOnce()
	if err != nil {
		t.Fatalf("second pass reopened the archive: %v", err)
	}
	if counts["access"] != 0 {
		t.Fatalf("second pass ingested %d rows, want 0", counts["access"])
	}
}

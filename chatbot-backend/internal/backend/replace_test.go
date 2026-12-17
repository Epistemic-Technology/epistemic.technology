package backend

import (
	"os"
	"testing"
)

func openTestDB(t *testing.T) *DB {
	t.Helper()
	file, err := os.CreateTemp("", "test-db-*.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
	t.Cleanup(func() { os.Remove(file.Name()) })

	db, err := GetDB(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { Close(db) })
	return db
}

func countRows(t *testing.T, db *DB, table string) int {
	t.Helper()
	var n int
	if err := db.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestReplaceDocumentSwapsOldChunksForNewInOneStep(t *testing.T) {
	db := openTestDB(t)
	embedder := &fakeEmbedder{}

	first := &Document{Title: "Page", Content: "One.\n\nTwo.", URL: "https://example.com/page/", Source: "site"}
	chunks := SplitDocument(first)
	if err := EmbedChunks(embedder, chunks, 1); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceDocument(db, first, chunks, 0); err != nil {
		t.Fatal(err)
	}
	if countRows(t, db, "documents") != 1 || countRows(t, db, "chunks") != 3 || countRows(t, db, "vec_chunks") != 3 {
		t.Fatalf("after insert: %d docs, %d chunks, %d vectors", countRows(t, db, "documents"), countRows(t, db, "chunks"), countRows(t, db, "vec_chunks"))
	}

	second := &Document{Title: "Page", Content: "Only one paragraph now.", URL: first.URL, Source: "site"}
	chunks = SplitDocument(second)
	if err := EmbedChunks(embedder, chunks, 1); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceDocument(db, second, chunks, first.ID); err != nil {
		t.Fatal(err)
	}
	if countRows(t, db, "documents") != 1 || countRows(t, db, "chunks") != 1 || countRows(t, db, "vec_chunks") != 1 {
		t.Fatalf("after replace: %d docs, %d chunks, %d vectors", countRows(t, db, "documents"), countRows(t, db, "chunks"), countRows(t, db, "vec_chunks"))
	}

	stored, err := GetDocumentByURL(db, first.URL)
	if err != nil {
		t.Fatal(err)
	}
	if stored.ID != second.ID || stored.Content != second.Content || stored.Source != "site" {
		t.Errorf("stored document not replaced: %+v", stored)
	}

	if err := DeleteDocument(db, second.ID); err != nil {
		t.Fatal(err)
	}
	if countRows(t, db, "documents") != 0 || countRows(t, db, "chunks") != 0 || countRows(t, db, "vec_chunks") != 0 {
		t.Error("delete left rows behind")
	}
}

func TestInitAddsTheSourceColumnToAnOlderDatabase(t *testing.T) {
	file, err := os.CreateTemp("", "old-db-*.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
	defer os.Remove(file.Name())

	db, err := GetDB(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec("ALTER TABLE documents DROP COLUMN source"); err != nil {
		t.Fatal(err)
	}
	Close(db)

	db, err = GetDB(file.Name())
	if err != nil {
		t.Fatalf("reopening an older database: %v", err)
	}
	defer Close(db)
	if _, err := GetAllDocuments(db); err != nil {
		t.Fatal(err)
	}
}

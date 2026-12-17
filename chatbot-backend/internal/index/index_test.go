package index

import (
	"errors"
	"os"
	"testing"

	"github.com/Epistemic-Technology/epistemic.technology/chatbot-backend/internal/backend"
)

type fakeEmbedder struct{ texts []string }

func (f *fakeEmbedder) Embed(texts []string, userID int) ([]backend.Embedding, error) {
	f.texts = append(f.texts, texts...)
	out := make([]backend.Embedding, len(texts))
	for i := range texts {
		out[i] = make(backend.Embedding, 1536)
		out[i][0] = 1
	}
	return out, nil
}

type listSource struct {
	name string
	docs []backend.Document
	err  error
}

func (s *listSource) Name() string                           { return s.name }
func (s *listSource) Documents() ([]backend.Document, error) { return s.docs, s.err }

func openDB(t *testing.T) *backend.DB {
	t.Helper()
	file, err := os.CreateTemp("", "index-*.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
	t.Cleanup(func() { os.Remove(file.Name()) })
	db, err := backend.GetDB(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { backend.Close(db) })
	return db
}

func urls(t *testing.T, db *backend.DB) map[string]backend.Document {
	t.Helper()
	docs, err := backend.GetAllDocuments(db)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]backend.Document{}
	for _, doc := range docs {
		out[doc.URL] = doc
	}
	return out
}

func TestSyncAddsUpdatesRemovesAndLeavesUnchangedAlone(t *testing.T) {
	db := openDB(t)
	embedder := &fakeEmbedder{}
	site := &listSource{name: "site", docs: []backend.Document{
		{Title: "About", Content: "We are a company.", URL: "https://e.t/about/"},
		{Title: "Mission", Content: "Our mission.", URL: "https://e.t/mission/"},
	}}
	mike := &listSource{name: "mikethicke", docs: []backend.Document{
		{Title: "Essay", Content: "An essay.", URL: "https://sub/essay"},
	}}
	ix := New(db, embedder, site, mike)

	report, err := ix.Sync()
	if err != nil {
		t.Fatal(err)
	}
	if report.Added != 3 || report.Updated+report.Removed+report.Unchanged != 0 {
		t.Fatalf("first sync: %s", report)
	}
	embedded := len(embedder.texts)

	report, err = ix.Sync()
	if err != nil {
		t.Fatal(err)
	}
	if report.Unchanged != 3 || report.Added+report.Updated+report.Removed != 0 || len(embedder.texts) != embedded {
		t.Fatalf("second sync should change nothing: %s", report)
	}

	site.docs = []backend.Document{
		{Title: "About", Content: "We are a company. Now with more detail.", URL: "https://e.t/about/"},
		{Title: "Philosophy", Content: "Our philosophy.", URL: "https://e.t/philosophy/"},
	}
	report, err = ix.Sync()
	if err != nil {
		t.Fatal(err)
	}
	if report.Added != 1 || report.Updated != 1 || report.Removed != 1 || report.Unchanged != 1 {
		t.Fatalf("third sync: %s", report)
	}

	stored := urls(t, db)
	if _, gone := stored["https://e.t/mission/"]; gone {
		t.Error("removed page still indexed")
	}
	if stored["https://e.t/about/"].Content != site.docs[0].Content {
		t.Error("changed page not re-indexed")
	}
	if stored["https://sub/essay"].Source != "mikethicke" || stored["https://e.t/about/"].Source != "site" {
		t.Errorf("sources not recorded: %+v", stored)
	}
	if len(stored) != 3 {
		t.Errorf("expected 3 documents, got %d", len(stored))
	}
}

func TestSyncKeepsASourcesDocumentsWhenItFails(t *testing.T) {
	db := openDB(t)
	mike := &listSource{name: "mikethicke", docs: []backend.Document{
		{Title: "Essay", Content: "An essay.", URL: "https://sub/essay"},
	}}
	ix := New(db, &fakeEmbedder{}, mike)
	if _, err := ix.Sync(); err != nil {
		t.Fatal(err)
	}

	mike.err = errors.New("502 Bad Gateway")
	report, err := ix.Sync()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Failed) != 1 || report.Failed[0] != "mikethicke" {
		t.Errorf("failure not reported: %s", report)
	}
	if _, kept := urls(t, db)["https://sub/essay"]; !kept {
		t.Error("a failed fetch emptied the source's documents")
	}
}

func TestSyncRejectsDocumentsWithoutURLs(t *testing.T) {
	ix := New(openDB(t), &fakeEmbedder{}, &listSource{name: "site", docs: []backend.Document{{Title: "x", Content: "y"}}})
	if _, err := ix.Sync(); err == nil {
		t.Error("expected an error for a document with no URL")
	}
}

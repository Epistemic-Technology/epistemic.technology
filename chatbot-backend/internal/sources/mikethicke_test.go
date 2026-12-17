package sources

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const sampleExport = `{
  "site": "https://mikethicke.com",
  "items": [
    {"source": "substack", "kind": "article", "url": "https://mikethicke.substack.com/p/essay", "title": "Essay", "summary": "Sum", "body": "Full body.", "published_at": "2026-11-20T21:00:12Z"},
    {"source": "academic", "kind": "article", "url": "https://doi.org/10.1/x", "title": "Paper", "summary": "", "body": "", "meta": "*Journal*, 2019", "published_at": "2019-01-01T00:00:00Z"},
    {"source": "bluesky", "kind": "post", "url": "https://bsky.app/x", "title": "", "body": "A short post.", "published_at": "2026-11-20T21:00:12Z"}
  ],
  "cv": {"url": "https://mikethicke.com/cv", "title": "Mike Thicke: CV", "text": "Mike Thicke\n\n## Education\n..."}
}`

func TestMikeThickeIndexesArticlesAndTheCVButNotShortPosts(t *testing.T) {
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Write([]byte(sampleExport))
	}))
	defer server.Close()

	docs, err := MikeThicke{URL: server.URL + "/export", Key: "k"}.Documents()
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer k" {
		t.Errorf("sent %q, want the bearer key", gotAuth)
	}
	if len(docs) != 3 {
		t.Fatalf("expected essay, paper, and CV, got %d", len(docs))
	}
	if docs[0].Content != "Full body." || docs[0].PublicationDate != "2026-11-20" || docs[0].Author != "Mike Thicke" {
		t.Errorf("essay mapped wrong: %+v", docs[0])
	}
	if docs[1].Content != "Paper\n\n*Journal*, 2019" {
		t.Errorf("bodiless paper should fall back to title and meta, got %q", docs[1].Content)
	}
	if docs[2].URL != "https://mikethicke.com/cv" || docs[2].Title != "Mike Thicke: CV" {
		t.Errorf("CV mapped wrong: %+v", docs[2])
	}
}

func TestMikeThickeReportsAnUnauthorizedExport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	if _, err := (MikeThicke{URL: server.URL, Key: "wrong"}).Documents(); err == nil {
		t.Error("expected an error on 401")
	}
}

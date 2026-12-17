package backend

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHugoURL(t *testing.T) {
	cases := map[string]string{
		"about.md":                "https://example.com/about/",
		"_index.md":               "https://example.com/",
		"blog/_index.md":          "https://example.com/blog/",
		"blog/2025-02-12-why.md":  "https://example.com/blog/2025-02-12-why/",
		"projects/thing/index.md": "https://example.com/projects/thing/",
	}
	for rel, want := range cases {
		got := HugoURL("https://example.com/", "/content", filepath.Join("/content", rel))
		if got != want {
			t.Errorf("%s: got %s, want %s", rel, got, want)
		}
	}
}

func TestHugoSiteDocumentsSkipsDraftsAndEmptyPagesAndHonoursFrontMatterURL(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		path := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("about.md", "---\ntitle: About\ndraft: false\n---\nWe are a company.\n")
	write("secret.md", "---\ntitle: Secret\ndraft: true\n---\nNot yet.\n")
	write("blog/_index.md", "---\ntitle: Blog\n---\n")
	write("blog/post.md", "---\ntitle: Post\nurl: /custom/\n---\nA post.\n")
	write("notes.txt", "ignored")

	docs, err := HugoSiteDocuments(root, "https://example.com")
	if err != nil {
		t.Fatal(err)
	}

	urls := map[string]Document{}
	for _, doc := range docs {
		urls[doc.URL] = doc
	}
	if len(docs) != 2 {
		t.Fatalf("expected about and post, got %d: %v", len(docs), urls)
	}
	if doc, ok := urls["https://example.com/about/"]; !ok || doc.Source != SiteSource || doc.Title != "About" {
		t.Errorf("about page missing or mislabelled: %+v", doc)
	}
	if _, ok := urls["https://example.com/custom/"]; !ok {
		t.Errorf("front matter url not honoured: %v", urls)
	}
}

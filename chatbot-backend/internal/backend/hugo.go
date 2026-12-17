package backend

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// SiteSource is the name stored with documents that come from the Hugo
// content directory.
const SiteSource = "site"

// HugoSiteDocuments reads every published Markdown page under contentRoot and
// gives each the URL Hugo publishes it at under baseURL (a `url:` in the
// front matter wins). Drafts and empty pages are skipped.
func HugoSiteDocuments(contentRoot, baseURL string) ([]Document, error) {
	var docs []Document
	err := filepath.WalkDir(contentRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			return nil
		}

		doc, err := HugoToDocument(path)
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}
		if strings.TrimSpace(doc.Content) == "" || isDraft(path) {
			return nil
		}

		doc.Source = SiteSource
		if doc.URL == "" {
			doc.URL = HugoURL(baseURL, contentRoot, path)
		} else if strings.HasPrefix(doc.URL, "/") {
			doc.URL = strings.TrimSuffix(baseURL, "/") + doc.URL
		}
		docs = append(docs, doc)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return docs, nil
}

// HugoURL maps a content file to the page Hugo generates for it:
// blog/post.md -> /blog/post/, blog/_index.md and blog/index.md -> /blog/.
func HugoURL(baseURL, contentRoot, filePath string) string {
	rel, err := filepath.Rel(contentRoot, filePath)
	if err != nil {
		rel = filePath
	}
	rel = filepath.ToSlash(rel)
	rel = strings.TrimSuffix(rel, ".md")

	base := rel
	dir := ""
	if i := strings.LastIndex(rel, "/"); i >= 0 {
		dir, base = rel[:i], rel[i+1:]
	}
	if base == "_index" || base == "index" {
		rel = dir
	}

	path := "/" + strings.Trim(rel, "/")
	if path != "/" {
		path += "/"
	}
	return strings.TrimSuffix(baseURL, "/") + path
}

func isDraft(path string) bool {
	content, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	lines := strings.Split(string(content), "\n")
	inFrontMatter := false
	for i, line := range lines {
		if strings.TrimSpace(line) == "---" {
			if i == 0 {
				inFrontMatter = true
				continue
			}
			return false
		}
		if inFrontMatter && strings.TrimSpace(line) == "draft: true" {
			return true
		}
	}
	return false
}

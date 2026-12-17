// Package index keeps the document store in step with its sources: pages are
// added when they appear, re-embedded when their text changes, and removed
// when they go away.
package index

import (
	"fmt"
	"log"
	"sync"

	"github.com/Epistemic-Technology/epistemic.technology/chatbot-backend/internal/backend"
)

// A Source lists the documents that should currently be indexed under its
// name. Every document it returns must carry a URL, which identifies it
// across syncs.
type Source interface {
	Name() string
	Documents() ([]backend.Document, error)
}

type Report struct {
	Added, Updated, Removed, Unchanged int
	Failed                             []string
}

func (r Report) String() string {
	return fmt.Sprintf("added %d, updated %d, removed %d, unchanged %d, failed sources %v",
		r.Added, r.Updated, r.Removed, r.Unchanged, r.Failed)
}

type Indexer struct {
	db       *backend.DB
	embedder backend.Embedder
	sources  []Source
	mu       sync.Mutex
}

func New(db *backend.DB, embedder backend.Embedder, sources ...Source) *Indexer {
	return &Indexer{db: db, embedder: embedder, sources: sources}
}

// Sync reconciles every source. A source that fails to list its documents is
// reported and its stored documents are kept, so a flaky fetch never empties
// the index. Only one sync runs at a time.
func (ix *Indexer) Sync() (Report, error) {
	ix.mu.Lock()
	defer ix.mu.Unlock()

	stored, err := backend.GetAllDocuments(ix.db)
	if err != nil {
		return Report{}, fmt.Errorf("listing stored documents: %w", err)
	}
	storedBySource := map[string]map[string]backend.Document{}
	for _, doc := range stored {
		name := doc.Source
		if name == "" {
			name = backend.SiteSource
		}
		if storedBySource[name] == nil {
			storedBySource[name] = map[string]backend.Document{}
		}
		storedBySource[name][doc.URL] = doc
	}

	var report Report
	for _, source := range ix.sources {
		wanted, err := source.Documents()
		if err != nil {
			log.Printf("index: source %s failed, keeping its documents: %v", source.Name(), err)
			report.Failed = append(report.Failed, source.Name())
			continue
		}
		if err := ix.reconcile(source.Name(), wanted, storedBySource[source.Name()], &report); err != nil {
			return report, fmt.Errorf("source %s: %w", source.Name(), err)
		}
	}
	return report, nil
}

func (ix *Indexer) reconcile(name string, wanted []backend.Document, stored map[string]backend.Document, report *Report) error {
	seen := map[string]bool{}
	for i := range wanted {
		doc := &wanted[i]
		doc.Source = name
		if doc.URL == "" {
			return fmt.Errorf("document %q has no URL", doc.Title)
		}
		if seen[doc.URL] {
			continue
		}
		seen[doc.URL] = true
		doc.Hash = backend.MakeHash(doc.Content)

		old, exists := stored[doc.URL]
		if exists && string(old.Hash) == string(doc.Hash) {
			report.Unchanged++
			continue
		}

		chunks := backend.SplitDocument(doc)
		if err := backend.EmbedChunks(ix.embedder, chunks, 1); err != nil {
			return fmt.Errorf("embedding %s: %w", doc.URL, err)
		}
		if err := backend.ReplaceDocument(ix.db, doc, chunks, old.ID); err != nil {
			return fmt.Errorf("storing %s: %w", doc.URL, err)
		}
		if exists {
			report.Updated++
			log.Printf("index: updated %s (%d chunks)", doc.URL, len(chunks))
		} else {
			report.Added++
			log.Printf("index: added %s (%d chunks)", doc.URL, len(chunks))
		}
	}

	for url, old := range stored {
		if seen[url] {
			continue
		}
		if err := backend.DeleteDocument(ix.db, old.ID); err != nil {
			return fmt.Errorf("removing %s: %w", url, err)
		}
		report.Removed++
		log.Printf("index: removed %s", url)
	}
	return nil
}

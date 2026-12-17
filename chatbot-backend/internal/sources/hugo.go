// Package sources lists the documents the chatbot indexes: the site's own Hugo
// content and the export from mikethicke.com.
package sources

import "github.com/Epistemic-Technology/epistemic.technology/chatbot-backend/internal/backend"

// Hugo lists the published pages of a Hugo content directory.
type Hugo struct {
	ContentPath string
	BaseURL     string
}

func (Hugo) Name() string { return backend.SiteSource }

func (h Hugo) Documents() ([]backend.Document, error) {
	return backend.HugoSiteDocuments(h.ContentPath, h.BaseURL)
}

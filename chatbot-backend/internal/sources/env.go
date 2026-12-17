package sources

import (
	"log"
	"os"

	"github.com/Epistemic-Technology/epistemic.technology/chatbot-backend/internal/index"
)

// FromEnv builds the sources the environment configures: the Hugo content at
// HUGO_CONTENT_PATH (published under SITE_BASE_URL), and mikethicke.com when
// MIKETHICKE_EXPORT_URL and MIKETHICKE_EXPORT_KEY are both set.
func FromEnv() []index.Source {
	baseURL := os.Getenv("SITE_BASE_URL")
	if baseURL == "" {
		baseURL = "https://epistemic.technology"
	}
	list := []index.Source{Hugo{ContentPath: os.Getenv("HUGO_CONTENT_PATH"), BaseURL: baseURL}}

	exportURL, key := os.Getenv("MIKETHICKE_EXPORT_URL"), os.Getenv("MIKETHICKE_EXPORT_KEY")
	switch {
	case exportURL != "" && key != "":
		list = append(list, MikeThicke{URL: exportURL, Key: key})
	case exportURL != "" || key != "":
		log.Println("Warning: MIKETHICKE_EXPORT_URL and MIKETHICKE_EXPORT_KEY must both be set; skipping mikethicke.com")
	}
	return list
}

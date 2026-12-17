package sources

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Epistemic-Technology/epistemic.technology/chatbot-backend/internal/backend"
)

// MikeThickeSource is the name stored with documents from mikethicke.com.
const MikeThickeSource = "mikethicke"

// MikeThicke reads mikethicke.com's /export: Mike's long-form writing across
// platforms, his publications, and his CV. Short posts (Bluesky, Substack
// Notes) are left out; they are ephemeral and too informal to speak for the
// company.
type MikeThicke struct {
	URL    string
	Key    string
	Client *http.Client
}

func (MikeThicke) Name() string { return MikeThickeSource }

type export struct {
	Site  string `json:"site"`
	Items []struct {
		Source      string    `json:"source"`
		Label       string    `json:"label"`
		Kind        string    `json:"kind"`
		URL         string    `json:"url"`
		Title       string    `json:"title"`
		Summary     string    `json:"summary"`
		Body        string    `json:"body"`
		Meta        string    `json:"meta"`
		PublishedAt time.Time `json:"published_at"`
	} `json:"items"`
	CV struct {
		URL   string `json:"url"`
		Title string `json:"title"`
		Text  string `json:"text"`
	} `json:"cv"`
}

func (m MikeThicke) Documents() ([]backend.Document, error) {
	req, err := http.NewRequest(http.MethodGet, m.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+m.Key)
	req.Header.Set("Accept", "application/json")

	client := m.Client
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", m.URL, resp.Status)
	}

	var data export
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(&data); err != nil {
		return nil, fmt.Errorf("decoding export: %w", err)
	}

	var docs []backend.Document
	for _, item := range data.Items {
		if item.Kind != "article" || item.URL == "" {
			continue
		}
		content := strings.TrimSpace(item.Body)
		if content == "" {
			content = strings.TrimSpace(strings.Join([]string{item.Title, item.Meta, item.Summary}, "\n\n"))
		}
		if content == "" {
			continue
		}
		docs = append(docs, backend.Document{
			Title:           item.Title,
			Content:         content,
			Author:          "Mike Thicke",
			PublicationDate: item.PublishedAt.Format("2006-01-02"),
			URL:             item.URL,
		})
	}

	if cv := strings.TrimSpace(data.CV.Text); cv != "" && data.CV.URL != "" {
		docs = append(docs, backend.Document{
			Title:   data.CV.Title,
			Content: cv,
			Author:  "Mike Thicke",
			URL:     data.CV.URL,
		})
	}
	return docs, nil
}

package chatbot

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Epistemic-Technology/epistemic.technology/chatbot-backend/internal/backend"
)

type ChatBot struct {
	db              *backend.DB
	embeddingClient *backend.EmbeddingClient
	llmClient       *backend.LLMClient
}

func NewChatBot(db *backend.DB, embeddingClient *backend.EmbeddingClient, llmClient *backend.LLMClient) *ChatBot {
	return &ChatBot{
		db:              db,
		embeddingClient: embeddingClient,
		llmClient:       llmClient,
	}
}

func Chat(c *ChatBot, userID int, query string, history string) (response string, references []backend.Chunk, sources []backend.Document, err error) {
	queryEmbedding, err := backend.CreateEmbedding(c.embeddingClient, query, userID)
	if err != nil {
		return "", nil, nil, fmt.Errorf("failed to create embedding: %w", err)
	}

	chunks, err := backend.SimilaritySearch(c.db, queryEmbedding, 5)
	if err != nil {
		return "", nil, nil, fmt.Errorf("failed to search for similar chunks: %w", err)
	}

	sources, err = backend.DocumentsFromChunks(chunks, c.db)
	if err != nil {
		return "", nil, nil, fmt.Errorf("failed to get source documents: %w", err)
	}

	finalQuery := buildUserQuery(query, history, chunks, sources)
	response, err = backend.Chat(c.llmClient, finalQuery)
	if err != nil {
		return "", nil, nil, fmt.Errorf("failed to get chat response: %w", err)
	}

	return response, chunks, sources, nil
}

// buildUserQuery lays out the prompt the system prompt describes: the
// history, the retrieved passages (each labelled with where it comes from),
// and the question.
func buildUserQuery(query string, history string, chunks []backend.Chunk, sources []backend.Document) string {
	byID := map[int]backend.Document{}
	for _, doc := range sources {
		byID[doc.ID] = doc
	}

	var b strings.Builder
	b.WriteString("This is our conversation history: " + history + "\n\n")
	b.WriteString("This is a list of documents that are relevant to the conversation: \n")
	for _, chunk := range chunks {
		b.WriteString("Document ID: " + strconv.Itoa(chunk.DocumentID) + "\n")
		if doc, ok := byID[chunk.DocumentID]; ok {
			b.WriteString("Document Title: " + doc.Title + "\n")
			b.WriteString("Document Source: " + describeSource(doc) + "\n")
			if doc.PublicationDate != "" {
				b.WriteString("Document Date: " + doc.PublicationDate + "\n")
			}
			if doc.URL != "" {
				b.WriteString("Document URL: " + doc.URL + "\n")
			}
		}
		b.WriteString("Document Content: " + chunk.Content + "\n\n")
	}
	b.WriteString("This is the user's query: " + query)
	return b.String()
}

func describeSource(doc backend.Document) string {
	switch doc.Source {
	case "mikethicke":
		return "Mike Thicke's personal site (his writing, publications, and CV)"
	default:
		return "the Epistemic Technology website"
	}
}

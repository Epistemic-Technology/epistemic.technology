package backend

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Embedder turns texts into vectors. EmbeddingClient is the real one; tests
// use a fake.
type Embedder interface {
	Embed(texts []string, userID int) ([]Embedding, error)
}

func (c *EmbeddingClient) Embed(texts []string, userID int) ([]Embedding, error) {
	return CreateEmbeddings(c, texts, userID)
}

// maxChunkChars keeps every chunk well inside the embedding model's input
// limit (8191 tokens): a paragraph longer than this is split on whitespace.
const maxChunkChars = 6000

// SplitDocument divides a document into the chunks that get embedded: each
// paragraph, plus the whole document when it is short enough to embed in one
// piece. Chunk order follows the document.
func SplitDocument(doc *Document) []Chunk {
	var chunks []Chunk
	for _, paragraph := range strings.Split(doc.Content, "\n\n") {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		for _, piece := range splitLong(paragraph, maxChunkChars) {
			chunks = append(chunks, Chunk{DocumentID: doc.ID, Content: piece, Hash: MakeHash(piece)})
		}
	}

	whole := strings.TrimSpace(doc.Content)
	if whole != "" && utf8.RuneCountInString(whole) <= maxChunkChars && len(chunks) > 1 {
		chunks = append(chunks, Chunk{DocumentID: doc.ID, Content: whole, Hash: MakeHash(whole)})
	}
	return chunks
}

// EmbedChunks fills in each chunk's embedding, in batches small enough for one
// request.
func EmbedChunks(embedder Embedder, chunks []Chunk, userID int) error {
	const batch = 100
	for start := 0; start < len(chunks); start += batch {
		end := min(start+batch, len(chunks))
		texts := make([]string, 0, end-start)
		for _, chunk := range chunks[start:end] {
			texts = append(texts, chunk.Content)
		}
		vectors, err := embedder.Embed(texts, userID)
		if err != nil {
			return err
		}
		if len(vectors) != len(texts) {
			return fmt.Errorf("embedded %d texts but got %d vectors", len(texts), len(vectors))
		}
		for i, vector := range vectors {
			chunks[start+i].Embedding = vector
		}
	}
	return nil
}

func splitLong(text string, limit int) []string {
	if utf8.RuneCountInString(text) <= limit {
		return []string{text}
	}

	var pieces []string
	var current strings.Builder
	currentLen := 0
	for _, word := range strings.Fields(text) {
		wordLen := utf8.RuneCountInString(word)
		if currentLen > 0 && currentLen+1+wordLen > limit {
			pieces = append(pieces, current.String())
			current.Reset()
			currentLen = 0
		}
		if currentLen > 0 {
			current.WriteByte(' ')
			currentLen++
		}
		current.WriteString(word)
		currentLen += wordLen
	}
	if currentLen > 0 {
		pieces = append(pieces, current.String())
	}
	return pieces
}

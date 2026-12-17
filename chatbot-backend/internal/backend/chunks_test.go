package backend

import (
	"strings"
	"testing"
)

func TestSplitDocumentUsesParagraphsAndTheWholeShortDocument(t *testing.T) {
	doc := &Document{Content: "First paragraph.\n\nSecond paragraph.\n\n\n\nThird."}
	chunks := SplitDocument(doc)

	if len(chunks) != 4 {
		t.Fatalf("expected 3 paragraphs + whole document, got %d", len(chunks))
	}
	if chunks[0].Content != "First paragraph." || chunks[2].Content != "Third." {
		t.Errorf("unexpected paragraph chunks: %q, %q", chunks[0].Content, chunks[2].Content)
	}
	if chunks[3].Content != strings.TrimSpace(doc.Content) {
		t.Errorf("expected the last chunk to be the whole document")
	}
}

func TestSplitDocumentSkipsTheWholeDocumentWhenLongAndSplitsLongParagraphs(t *testing.T) {
	long := strings.Repeat("word ", 3000) // 15000 chars, one paragraph
	doc := &Document{Content: long + "\n\nShort."}
	chunks := SplitDocument(doc)

	for _, chunk := range chunks {
		if len(chunk.Content) > maxChunkChars {
			t.Fatalf("chunk of %d chars exceeds the limit", len(chunk.Content))
		}
		if chunk.Content == strings.TrimSpace(doc.Content) {
			t.Fatal("the whole long document should not be a chunk")
		}
	}
	joined := strings.Join(func() []string {
		var out []string
		for _, c := range chunks[:len(chunks)-1] {
			out = append(out, c.Content)
		}
		return out
	}(), " ")
	if joined != strings.TrimSpace(long) {
		t.Error("splitting a long paragraph lost or reordered words")
	}
}

func TestSplitDocumentOfOneParagraphDoesNotDuplicateIt(t *testing.T) {
	chunks := SplitDocument(&Document{Content: "Only one paragraph."})
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
}

type fakeEmbedder struct{ calls int }

func (f *fakeEmbedder) Embed(texts []string, userID int) ([]Embedding, error) {
	f.calls++
	out := make([]Embedding, len(texts))
	for i, text := range texts {
		v := make(Embedding, 1536)
		for j := range v {
			v[j] = float64((len(text)+j)%7) / 7
		}
		out[i] = v
	}
	return out, nil
}

func TestEmbedChunksBatches(t *testing.T) {
	chunks := make([]Chunk, 250)
	for i := range chunks {
		chunks[i].Content = strings.Repeat("x", i+1)
	}
	embedder := &fakeEmbedder{}
	if err := EmbedChunks(embedder, chunks, 1); err != nil {
		t.Fatal(err)
	}
	if embedder.calls != 3 {
		t.Errorf("expected 3 batches, got %d", embedder.calls)
	}
	for i, chunk := range chunks {
		if len(chunk.Embedding) != 1536 {
			t.Fatalf("chunk %d has no embedding", i)
		}
	}
}

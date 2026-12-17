package backend

import (
	"database/sql"
	"fmt"

	sqlite_vec "github.com/asg017/sqlite-vec-go-bindings/cgo"
	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	db *sql.DB
}

func GetDB(path string) (*DB, error) {
	sqlite_vec.Auto()
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}

	sDB := &DB{db: db}

	err = Init(sDB)
	if err != nil {
		return nil, err
	}

	return sDB, nil
}

func Init(db *DB) error {
	_, err := db.db.Exec(`
		CREATE TABLE IF NOT EXISTS documents (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT,
			content TEXT NOT NULL,
			author TEXT,
			publication_date TEXT,
			url TEXT,
			file_path TEXT,
			hash BLOB,
			source TEXT
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create documents table: %w", err)
	}

	if err := addColumnIfMissing(db, "documents", "source", "TEXT"); err != nil {
		return err
	}

	_, err = db.db.Exec(`CREATE INDEX IF NOT EXISTS documents_url ON documents(url)`)
	if err != nil {
		return fmt.Errorf("failed to create documents url index: %w", err)
	}

	_, err = db.db.Exec(`
		CREATE TABLE IF NOT EXISTS chunks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			document_id INTEGER NOT NULL,
			content TEXT NOT NULL,
			hash BLOB NOT NULL,
			FOREIGN KEY (document_id) REFERENCES documents(id)
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create chunks table: %w", err)
	}

	_, err = db.db.Exec(`
		CREATE VIRTUAL TABLE IF NOT EXISTS vec_chunks
		USING vec0(
			id INTEGER PRIMARY KEY,
			embedding FLOAT[1536]
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create vec_chunks table: %w", err)
	}

	return nil
}

func InsertDocument(db *DB, doc *Document) error {
	// Calculate hash for the document if not already set
	if doc.Hash == nil {
		doc.Hash = MakeHash(doc.Content)
	}

	// Check if document already exists and has been processed
	processed, err := DocumentHasBeenProcessed(db, doc.Hash)
	if err != nil {
		return fmt.Errorf("failed to check if document has been processed: %w", err)
	}

	// If document has been processed, just get its ID
	if processed {
		existingDoc, err := GetDocumentByHash(db, doc.Hash)
		if err != nil {
			return fmt.Errorf("failed to get existing document: %w", err)
		}
		// Update document ID to match existing document
		doc.ID = existingDoc.ID
		return nil
	}

	// Check if document exists but hasn't been fully processed
	exists, err := DocumentHashExists(db, doc.Hash)
	if err != nil {
		return fmt.Errorf("failed to check document hash: %w", err)
	}

	if exists {
		// Document exists but might not have chunks, get its ID
		existingDoc, err := GetDocumentByHash(db, doc.Hash)
		if err != nil {
			return fmt.Errorf("failed to get existing document: %w", err)
		}
		doc.ID = existingDoc.ID
		return nil
	}

	// If document doesn't exist, insert it
	return insertDocumentWith(db.db, doc)
}

func insertDocumentWith(exec execer, doc *Document) error {
	result, err := exec.Exec(`
		INSERT INTO documents (title, content, author, publication_date, url, file_path, hash, source)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, doc.Title, doc.Content, doc.Author, doc.PublicationDate, doc.URL, doc.FilePath, doc.Hash, doc.Source)
	if err != nil {
		return fmt.Errorf("failed to insert document: %w", err)
	}
	lastInsertID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert ID: %w", err)
	}
	doc.ID = int(lastInsertID)
	return nil
}

// GetDocumentByURL returns the document stored for a URL, or a zero Document
// when there is none.
func GetDocumentByURL(db *DB, url string) (Document, error) {
	var doc Document
	row := db.db.QueryRow(`
		SELECT id, title, content, author, publication_date, url, file_path, hash, source
		FROM documents
		WHERE url = ?
	`, url)
	err := row.Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Author, &doc.PublicationDate, &doc.URL, &doc.FilePath, &doc.Hash, &doc.Source)
	if err != nil {
		if err == sql.ErrNoRows {
			return Document{}, nil
		}
		return Document{}, fmt.Errorf("failed to get document by url: %w", err)
	}
	return doc, nil
}

// DeleteDocument removes a document with its chunks and their embeddings.
func DeleteDocument(db *DB, id int) error {
	tx, err := db.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	if err := deleteDocumentWith(tx, id); err != nil {
		return err
	}
	return tx.Commit()
}

// ReplaceDocument stores a document and its already-embedded chunks in one
// transaction, removing the document previously stored under oldID (if any)
// so searches never see the document half-indexed.
func ReplaceDocument(db *DB, doc *Document, chunks []Chunk, oldID int) error {
	if doc.Hash == nil {
		doc.Hash = MakeHash(doc.Content)
	}

	tx, err := db.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	if oldID > 0 {
		if err := deleteDocumentWith(tx, oldID); err != nil {
			return err
		}
	}
	if err := insertDocumentWith(tx, doc); err != nil {
		return err
	}
	for i := range chunks {
		chunks[i].DocumentID = doc.ID
		if err := insertChunkWith(tx, &chunks[i]); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func deleteDocumentWith(exec execer, id int) error {
	if _, err := exec.Exec(`DELETE FROM vec_chunks WHERE id IN (SELECT id FROM chunks WHERE document_id = ?)`, id); err != nil {
		return fmt.Errorf("failed to delete embeddings: %w", err)
	}
	if _, err := exec.Exec(`DELETE FROM chunks WHERE document_id = ?`, id); err != nil {
		return fmt.Errorf("failed to delete chunks: %w", err)
	}
	if _, err := exec.Exec(`DELETE FROM documents WHERE id = ?`, id); err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}
	return nil
}

func addColumnIfMissing(db *DB, table, column, typ string) error {
	rows, err := db.db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return fmt.Errorf("failed to read %s columns: %w", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return fmt.Errorf("failed to scan %s columns: %w", table, err)
		}
		if name == column {
			return nil
		}
	}
	if _, err := db.db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, typ)); err != nil {
		return fmt.Errorf("failed to add %s.%s: %w", table, column, err)
	}
	return nil
}

func GetDocumentByID(db *DB, id int) (Document, error) {
	var doc Document
	row := db.db.QueryRow(`
		SELECT id, title, content, author, publication_date, url, file_path, hash, source
		FROM documents
		WHERE id = ?
	`, id)
	err := row.Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Author, &doc.PublicationDate, &doc.URL, &doc.FilePath, &doc.Hash, &doc.Source)
	if err != nil {
		return Document{}, fmt.Errorf("failed to get document: %w", err)
	}
	return doc, nil
}

func GetAllDocuments(db *DB) ([]Document, error) {
	docs := []Document{}
	rows, err := db.db.Query(`
		SELECT id, title, content, author, publication_date, url, file_path, hash, source
		FROM documents
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to get all documents: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var doc Document
		err = rows.Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Author, &doc.PublicationDate, &doc.URL, &doc.FilePath, &doc.Hash, &doc.Source)
		if err != nil {
			return nil, fmt.Errorf("failed to scan document: %w", err)
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func GetAllChunks(db *DB) ([]Chunk, error) {
	chunks := []Chunk{}
	rows, err := db.db.Query(`
		SELECT id, content, hash, document_id
		FROM chunks
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to get all chunks: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var chunk Chunk
		err = rows.Scan(&chunk.ID, &chunk.Content, &chunk.Hash, &chunk.DocumentID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan chunk: %w", err)
		}
		chunks = append(chunks, chunk)
	}
	return chunks, nil
}

func GetAllChunksWithDocumentID(db *DB, docID int) ([]Chunk, error) {
	chunks := []Chunk{}
	rows, err := db.db.Query(`
		SELECT id, content, hash, document_id
		FROM chunks
		WHERE document_id = ?
	`, docID)
	if err != nil {
		return nil, fmt.Errorf("failed to get all chunks with document ID: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var chunk Chunk
		err = rows.Scan(&chunk.ID, &chunk.Content, &chunk.Hash, &chunk.DocumentID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan chunk: %w", err)
		}
		chunks = append(chunks, chunk)
	}
	return chunks, nil
}

func GetDocumentChunks(db *DB, docID int) ([]Chunk, error) {
	chunks := []Chunk{}
	rows, err := db.db.Query(`
		SELECT id, content, hash, document_id
		FROM chunks
		WHERE document_id = ?
	`, docID)
	if err != nil {
		return nil, fmt.Errorf("failed to get document chunks: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var chunk Chunk
		err = rows.Scan(&chunk.ID, &chunk.Content, &chunk.Hash, &chunk.DocumentID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan chunk: %w", err)
		}
		chunks = append(chunks, chunk)
	}

	return chunks, nil
}

func InsertChunk(db *DB, chunk *Chunk) error {
	return insertChunkWith(db.db, chunk)
}

func insertChunkWith(exec execer, chunk *Chunk) error {
	result, err := exec.Exec(`
		INSERT INTO chunks (document_id, content, hash)
		VALUES (?, ?, ?)
	`, chunk.DocumentID, chunk.Content, chunk.Hash)
	if err != nil {
		return fmt.Errorf("failed to insert chunk: %w", err)
	}

	// Get the last inserted ID
	lastID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert ID: %w", err)
	}

	// Update the chunk ID with the database ID
	chunk.ID = int(lastID)

	// Insert the embedding if we have one
	if chunk.Embedding != nil {
		embeddingFloat := make([]float32, len(chunk.Embedding))
		for i, v := range chunk.Embedding {
			embeddingFloat[i] = float32(v)
		}
		serializedEmbedding, err := sqlite_vec.SerializeFloat32(embeddingFloat)
		if err != nil {
			return fmt.Errorf("failed to serialize embedding: %w", err)
		}

		_, err = exec.Exec(`
			INSERT INTO vec_chunks (id, embedding)
			VALUES (?, ?)
		`, lastID, serializedEmbedding)
		if err != nil {
			return fmt.Errorf("failed to insert vec_chunk: %w", err)
		}
	}

	return nil
}

func SimilaritySearch(db *DB, embedding Embedding, limit int) ([]Chunk, error) {
	embeddingFloat := make([]float32, len(embedding))
	for i, v := range embedding {
		embeddingFloat[i] = float32(v)
	}
	serializedEmbedding, err := sqlite_vec.SerializeFloat32(embeddingFloat)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize embedding: %w", err)
	}
	results, err := db.db.Query(`
		SELECT
			chunks.id,
			chunks.content,
			chunks.hash,
			chunks.document_id
		FROM chunks
		JOIN vec_chunks ON chunks.id = vec_chunks.id
		WHERE vec_chunks.embedding MATCH ?
		AND vec_chunks.k = ?
		ORDER BY vec_chunks.distance
	`, serializedEmbedding, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to perform similarity search: %w", err)
	}
	defer results.Close()

	chunks := []Chunk{}
	for results.Next() {
		var chunk Chunk
		err = results.Scan(&chunk.ID, &chunk.Content, &chunk.Hash, &chunk.DocumentID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan result: %w", err)
		}

		chunks = append(chunks, chunk)
	}

	return chunks, nil
}

func Close(db *DB) error {
	return db.db.Close()
}

// GetDocumentByHash retrieves a document by its content hash
func GetDocumentByHash(db *DB, hash []byte) (Document, error) {
	var doc Document
	row := db.db.QueryRow(`
		SELECT id, title, content, author, publication_date, url, file_path, hash, source
		FROM documents
		WHERE hash = ?
	`, hash)
	err := row.Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Author, &doc.PublicationDate, &doc.URL, &doc.FilePath, &doc.Hash, &doc.Source)
	if err != nil {
		if err == sql.ErrNoRows {
			return Document{}, nil
		}
		return Document{}, fmt.Errorf("failed to get document by hash: %w", err)
	}
	return doc, nil
}

// DocumentHashExists checks if a document with the given hash exists
func DocumentHashExists(db *DB, hash []byte) (bool, error) {
	var exists int
	row := db.db.QueryRow(`
		SELECT 1 FROM documents WHERE hash = ? LIMIT 1
	`, hash)
	err := row.Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, fmt.Errorf("failed to check if document hash exists: %w", err)
	}
	return true, nil
}

// DocumentHasBeenProcessed checks if a document has already been processed
// (has chunks and embeddings)
func DocumentHasBeenProcessed(db *DB, hash []byte) (bool, error) {
	// First check if document exists
	exists, err := DocumentHashExists(db, hash)
	if err != nil {
		return false, err
	}

	if !exists {
		return false, nil
	}

	// Get document ID
	doc, err := GetDocumentByHash(db, hash)
	if err != nil {
		return false, err
	}

	// Check if document has chunks
	var chunkCount int
	err = db.db.QueryRow(`
		SELECT COUNT(*) FROM chunks WHERE document_id = ?
	`, doc.ID).Scan(&chunkCount)
	if err != nil {
		return false, fmt.Errorf("failed to check if document has chunks: %w", err)
	}

	return chunkCount > 0, nil
}

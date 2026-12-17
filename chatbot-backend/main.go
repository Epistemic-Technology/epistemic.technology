package main

import (
	"flag"
	"log"
	"os"
	"time"

	"github.com/Epistemic-Technology/epistemic.technology/chatbot-backend/internal/api"
	"github.com/Epistemic-Technology/epistemic.technology/chatbot-backend/internal/backend"
	"github.com/Epistemic-Technology/epistemic.technology/chatbot-backend/internal/chatbot"
	"github.com/Epistemic-Technology/epistemic.technology/chatbot-backend/internal/index"
	"github.com/Epistemic-Technology/epistemic.technology/chatbot-backend/internal/sources"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: Error loading .env file:", err)
	}

	dbPathFlag := flag.String("db", "", "Path to the database file (overrides DATABASE_PATH env var)")
	apiKeyFlag := flag.String("api-key", "", "OpenAI API key (overrides OPENAI_API_KEY env var)")
	portFlag := flag.String("port", "", "Port to run the API on (overrides PORT env var)")
	hugoContentPathFlag := flag.String("hugo-content-path", "", "Path to the Hugo content directory (overrides HUGO_CONTENT_PATH env var)")
	flag.Parse()

	dbPath := *dbPathFlag
	if dbPath == "" {
		dbPath = os.Getenv("DATABASE_PATH")
		if dbPath == "" {
			log.Fatal("Error: No database path provided. Use --db flag or set DATABASE_PATH environment variable")
		}
	}

	apiKey := *apiKeyFlag
	if apiKey != "" {
		os.Setenv("OPENAI_API_KEY", apiKey)
	} else if os.Getenv("OPENAI_API_KEY") == "" {
		log.Fatal("Error: No OpenAI API key provided. Use --api-key flag or set OPENAI_API_KEY environment variable")
	}

	port := *portFlag
	if port != "" {
		os.Setenv("PORT", port)
	} else if os.Getenv("PORT") == "" {
		log.Fatal("Error: No port provided. Use --port flag or set PORT environment variable")
	}

	hugoContentPath := *hugoContentPathFlag
	if hugoContentPath != "" {
		os.Setenv("HUGO_CONTENT_PATH", hugoContentPath)
	} else if os.Getenv("HUGO_CONTENT_PATH") == "" {
		log.Fatal("Error: No Hugo content path provided. Use --hugo-content-path flag or set HUGO_CONTENT_PATH environment variable")
	}

	database, err := backend.GetDB(dbPath)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer backend.Close(database)

	embeddingClient, err := backend.NewEmbeddingClient()
	if err != nil {
		log.Fatalf("Error creating embeddings client: %v", err)
	}

	llmClient, err := backend.NewLLMClient()
	if err != nil {
		log.Fatalf("Error creating LLM client: %v", err)
	}

	indexer := index.New(database, embeddingClient, sources.FromEnv()...)
	report, err := indexer.Sync()
	if err != nil {
		log.Fatalf("Error building the index: %v", err)
	}
	log.Println("Index synced:", report)
	go resyncEvery(indexer, syncInterval())

	bot := chatbot.NewChatBot(database, embeddingClient, llmClient)
	api.StartAPI(bot)
}

func resyncEvery(indexer *index.Indexer, interval time.Duration) {
	for range time.Tick(interval) {
		report, err := indexer.Sync()
		if err != nil {
			log.Printf("Index sync failed: %v", err)
			continue
		}
		log.Println("Index synced:", report)
	}
}

// syncInterval reads SYNC_INTERVAL (a Go duration such as "30m"), defaulting
// to an hour.
func syncInterval() time.Duration {
	if raw := os.Getenv("SYNC_INTERVAL"); raw != "" {
		interval, err := time.ParseDuration(raw)
		if err != nil || interval < time.Minute {
			log.Fatalf("Error: SYNC_INTERVAL must be a duration of at least 1m, got %q", raw)
		}
		return interval
	}
	return time.Hour
}

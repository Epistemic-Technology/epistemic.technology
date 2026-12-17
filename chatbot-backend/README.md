# Epistemic Technology Chatbot Backend

This is the backend for the Epistemic Technology chatbot. It is a Go application that uses RAG to answer questions about the Epistemic Technology website.

## Architecture

For an explanation of the architecture, see [About our Chatbot](../site/content/about-our-chatbot.md). This service works in conjunction with the [chatbot-frontend](../chatbot-frontend/README.md).

## Environment Variables

The following environment variables are required for the application to function properly:

- `OPENAI_API_KEY` - API key for OpenAI services used for generating embeddings and LLM responses
- `DATABASE_PATH` - Path to the SQLite database file where document embeddings are stored
- `HUGO_CONTENT_PATH` - Path to the Hugo content directory containing the website content to be embedded
- `PORT` - Port on which the server will listen (e.g., "8181")

Optional:

- `SITE_BASE_URL` - Where the Hugo content is published (default `https://epistemic.technology`); used to give each page its URL
- `MIKETHICKE_EXPORT_URL` and `MIKETHICKE_EXPORT_KEY` - The `/export` endpoint of mikethicke.com and its bearer key. When both are set, Mike's long-form writing, publications, and CV are indexed too. The key must match `EXPORT_KEY` on the mikethicke.com service.
- `SYNC_INTERVAL` - How often the index is reconciled with its sources (a Go duration; default `1h`, minimum `1m`)

These environment variables can be set in a `.env` file in the project root directory, or they can be provided as command-line flags when starting the application:

- `--api-key` - Overrides the OPENAI_API_KEY environment variable
- `--db` - Overrides the DATABASE_PATH environment variable
- `--hugo-content-path` - Overrides the HUGO_CONTENT_PATH environment variable
- `--port` - Overrides the PORT environment variable

## CLI

The chatbot backend provides two command-line interfaces:

### Document Management CLI

The `cli.go` tool helps manage the document database:

```
Usage:
  cli sync [--db=<path>]
  cli embed-hugo-directory <directory> [--recursive] [--db=<path>]
  cli embed-hugo-file <file> [--db=<path>]
  cli list-documents [--db=<path>]
  cli get-document-details <document_id> [--db=<path>]
  cli get-db-stats [--db=<path>]
  cli list-chunks [--db=<path>]
  cli list-chunks-for-document <document_id> [--db=<path>]
```

This tool allows you to:

- Run the same reconciling sync the server runs (`sync`, reading the environment variables above)
- Process and embed Hugo content files into the database
- Inspect documents and chunks stored in the database
- View database statistics

### Interactive Chat CLI

The `chat.go` tool provides a simple interactive chat interface:

```
Usage:
  chat [--db=<path>] [--api-key=<key>]
```

This tool:

- Provides an interactive prompt for chatting with the bot
- Maintains conversation history for context
- Displays sources used in responses
- Supports special commands (`exit`, `quit`, `clear`)

## Running the API

The service is expected to be run through Docker. The main entrypoint is [main.go](main.go). On startup it reconciles the index with its sources, then starts the API, and it reconciles again every `SYNC_INTERVAL`.

## Keeping the index current

The index (`internal/index`) is keyed by URL. Each sync asks every source (`internal/sources`) for the documents that should currently exist:

- **site**: every published Markdown page under `HUGO_CONTENT_PATH` (drafts skipped), with the URL Hugo publishes it at.
- **mikethicke**: mikethicke.com's `/export`, when configured. Articles (Substack and other long-form posts, academic publications) and the CV are indexed; short posts (Bluesky, Substack Notes) are not.

A page whose content hash is unchanged is left alone. A new page is embedded and added, a changed page is re-embedded and swapped in within one transaction, and a page that has disappeared from its source is removed along with its chunks. If a source fails to answer (for example mikethicke.com is down), its stored documents are kept and the failure is logged, so a flaky fetch never empties the index.

In production the database lives inside the container, so every deploy rebuilds it from scratch; the reconciliation matters for the hourly resync and for a database kept on a volume. Documents are split into paragraph chunks (long paragraphs are split further to stay inside the embedding model's input limit), plus the whole document as one chunk when it is short enough.

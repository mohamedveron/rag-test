# RAG Chatbot - LinkedIn Content Clone

A powerful RAG (Retrieval Augmented Generation) chatbot system built in Go that allows you to create an AI assistant trained on specific content creator's LinkedIn posts and documents.

## Features

- **Vector-based Document Storage**: Uses PostgreSQL with pgvector extension for efficient similarity search
- **Semantic Search**: Leverages OpenAI's text-embedding-3-small model for generating embeddings
- **Document Ingestion**: RESTful API for ingesting LinkedIn posts and documents
- **Similarity Search**: Find relevant content based on semantic meaning, not just keywords
- **Scalable Architecture**: Clean architecture design with clear separation of concerns
- **Automatic Chunking**: Handles large documents by intelligently splitting them into chunks

## Architecture

```
┌─────────────────┐
│   HTTP API      │  (REST endpoints)
├─────────────────┤
│   API Layer     │  (Business logic orchestration)
├─────────────────┤
│ Document Service│  (Document processing & search)
├─────────────────┤
│ Embeddings Svc  │  (OpenAI integration)
├─────────────────┤
│  PostgreSQL     │  (pgvector for vector storage)
└─────────────────┘
```

## Prerequisites

- Go 1.20 or higher
- Docker and Docker Compose
- OpenAI API key
- jq (optional, for example scripts)

## Quick Start

### 1. Clone and Setup

```bash
cd /path/to/rag-test
cp .env.example .env
```

### 2. Add Your OpenAI API Key

Edit `.env` and add your OpenAI API key:

```bash
OPENAI_API_KEY=sk-your-api-key-here
```

### 3. Start the Services

```bash
# Start PostgreSQL with pgvector
docker-compose up -d postgres

# Wait for PostgreSQL to be ready
sleep 5

# The database will automatically create the required tables
# using the SQL scripts in schemas/
```

### 4. Build and Run the Application

```bash
# Install dependencies
go mod download

# Build the application
go build -o bin/rag-app ./cmd/main.go

# Run the application
export OPENAI_API_KEY=sk-your-api-key-here
./bin/rag-app
```

The server will start on `http://localhost:9090`

## API Endpoints

### Document Management

#### Ingest Single Document
```bash
POST /api/v1/documents
Content-Type: application/json

{
  "content": "Your LinkedIn post content here...",
  "content_type": "linkedin_post",
  "title": "Post Title",
  "author": "Author Name",
  "source_url": "https://linkedin.com/posts/...",
  "metadata": {
    "likes": 100,
    "comments": 20
  }
}
```

#### Ingest Multiple Documents (Batch)
```bash
POST /api/v1/documents/batch
Content-Type: application/json

{
  "documents": [
    {
      "content": "First post content...",
      "content_type": "linkedin_post",
      "title": "First Post"
    },
    {
      "content": "Second post content...",
      "content_type": "linkedin_post",
      "title": "Second Post"
    }
  ]
}
```

#### Search for Similar Documents
```bash
POST /api/v1/documents/search
Content-Type: application/json

{
  "query": "How do I build scalable systems?",
  "limit": 5
}
```

Response:
```json
{
  "results": [
    {
      "document": {
        "id": 1,
        "content": "Document content...",
        "title": "Document title",
        "author": "Author name",
        "created_at": "2024-01-15T10:00:00Z"
      },
      "similarity": 0.89
    }
  ],
  "count": 5
}
```

#### List All Documents
```bash
GET /api/v1/documents?offset=0&limit=20
```

#### Get Single Document
```bash
GET /api/v1/documents/{id}
```

#### Get Documents by Author
```bash
GET /api/v1/documents/author/{author}?offset=0&limit=20
```

#### Delete Document
```bash
DELETE /api/v1/documents/{id}
```

## Usage Examples

### Running Example Scripts

```bash
# Ingest sample LinkedIn posts
./examples/ingest_linkedin_posts.sh

# Search for content
./examples/search_example.sh "How do RAG systems work?"

# Or with custom query
./examples/search_example.sh "Tell me about microservices"
```

### Using cURL

```bash
# Ingest a LinkedIn post
curl -X POST http://localhost:9090/api/v1/documents \
  -H "Content-Type: application/json" \
  -d '{
    "content": "Your post content here",
    "content_type": "linkedin_post",
    "title": "Your Post Title",
    "author": "Your Name"
  }'

# Search for similar content
curl -X POST http://localhost:9090/api/v1/documents/search \
  -H "Content-Type: application/json" \
  -d '{"query": "What is RAG?", "limit": 3}'
```

## How It Works

### 1. Document Ingestion

When you ingest a document:
1. The content is sent to OpenAI's embedding API
2. A 1536-dimensional vector is generated
3. The document and its embedding are stored in PostgreSQL with pgvector

### 2. Semantic Search

When you search:
1. Your query is converted to an embedding vector
2. pgvector performs cosine similarity search
3. The most relevant documents are returned with similarity scores

### 3. Chunking (for large documents)

Documents larger than 8000 characters are automatically:
- Split into overlapping chunks (1000 chars with 200 char overlap)
- Each chunk is embedded separately
- Stored as separate documents with metadata linking them

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `OPENAI_API_KEY` | Your OpenAI API key | Required |
| `PORT` | HTTP server port | 9090 |
| `POSTGRES_HOST` | PostgreSQL host | postgres |
| `POSTGRES_PORT` | PostgreSQL port | 5432 |
| `POSTGRES_USER` | Database user | root |
| `POSTGRES_PASSWORD` | Database password | 123321 |
| `POSTGRES_DB` | Database name | go_app |

### Document Service Config

Configure in [cmd/main.go](cmd/main.go):

```go
docService, err := documents.NewService(docStore, embeddingsSvc, &documents.Config{
    ChunkSize:    1000,  // Characters per chunk
    ChunkOverlap: 200,   // Overlap between chunks
    MaxChunkSize: 8000,  // Max size before chunking
})
```

## Database Schema

The application uses PostgreSQL with the pgvector extension. Key tables:

### documents
```sql
- id: SERIAL PRIMARY KEY
- content: TEXT (the actual content)
- content_type: VARCHAR(50) (linkedin_post, document, article)
- title: VARCHAR(255)
- author: VARCHAR(255)
- source_url: TEXT
- metadata: JSONB (flexible metadata storage)
- embedding: VECTOR(1536) (OpenAI embedding)
- created_at: TIMESTAMP
- updated_at: TIMESTAMP
```

Indexes:
- `documents_embedding_idx`: IVFFlat index for fast vector similarity search
- `documents_content_type_idx`: B-tree index on content_type
- `documents_author_idx`: B-tree index on author

## Development

### Project Structure

```
.
├── cmd/
│   ├── main.go                    # Application entry point
│   └── server/
│       └── http/
│           ├── http.go            # HTTP server setup
│           ├── documents.go       # Document endpoints
│           └── user.go            # User endpoints
├── internal/
│   ├── api/                       # API layer
│   ├── configs/                   # Configuration management
│   ├── documents/                 # Document domain
│   │   ├── domain/                # Domain models
│   │   ├── persistence/           # Data access layer
│   │   └── service.go             # Business logic
│   ├── pkg/
│   │   ├── embeddings/            # OpenAI embeddings integration
│   │   ├── datastore/             # Database connection
│   │   └── logger/                # Logging utilities
│   └── users/                     # User management (existing)
├── schemas/
│   ├── documents.sql              # Document tables schema
│   └── users.sql                  # User tables schema
├── examples/
│   ├── ingest_linkedin_posts.sh   # Example ingestion script
│   └── search_example.sh          # Example search script
└── docker-compose.yml             # Docker services
```

### Running Tests

```bash
go test ./...
```

### Building for Production

```bash
# Build
go build -o bin/rag-app ./cmd/main.go

# Run
./bin/rag-app
```

## Extending the System

### Adding a RAG Chat Endpoint

To add a chatbot endpoint that uses retrieved documents for context:

1. Create a new service in `internal/rag/chatbot.go`
2. Implement chat logic that:
   - Searches for relevant documents
   - Builds context from results
   - Sends context + query to GPT-4
3. Add HTTP endpoint in `cmd/server/http/`

Example:
```go
// Search for relevant docs
results := docService.SearchSimilar(ctx, userQuery, 5)

// Build context
context := buildContext(results)

// Generate response
response := openai.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
    Model: "gpt-4",
    Messages: []openai.ChatCompletionMessage{
        {Role: "system", Content: "You are an assistant trained on specific content..."},
        {Role: "user", Content: context + "\n\n" + userQuery},
    },
})
```

### Custom Embedding Models

To use a different embedding model, modify `internal/pkg/embeddings/embeddings.go`:

```go
embeddingsSvc, err := embeddings.NewService(&embeddings.Config{
    APIKey: openaiAPIKey,
    Model:  "text-embedding-3-large", // or other models
})
```

Note: If using a model with different dimensions, update the schema in `schemas/documents.sql`:
```sql
embedding vector(3072)  -- for text-embedding-3-large
```

## Troubleshooting

### Connection Refused Error
```bash
# Make sure PostgreSQL is running
docker-compose ps

# Check logs
docker-compose logs postgres
```

### OpenAI API Errors
```bash
# Verify API key is set
echo $OPENAI_API_KEY

# Check API key permissions at platform.openai.com
```

### Vector Search is Slow
```bash
# Rebuild the vector index
psql -U root -d go_app -c "REINDEX INDEX documents_embedding_idx;"

# Or adjust the lists parameter in schemas/documents.sql
CREATE INDEX documents_embedding_idx ON documents
USING ivfflat (embedding vector_cosine_ops)
WITH (lists = 100);  -- Increase for larger datasets
```

## Performance Considerations

- **Embedding Generation**: ~50-100ms per document (OpenAI API)
- **Vector Search**: <10ms for datasets up to 1M documents with proper indexing
- **Batch Ingestion**: Process 20 documents in parallel for optimal throughput
- **Index Tuning**: Adjust `lists` parameter based on dataset size:
  - <10K docs: lists = 100
  - 10K-100K docs: lists = 500
  - >100K docs: lists = 1000+

## Cost Estimation (OpenAI)

Using text-embedding-3-small:
- **Cost**: ~$0.00002 per 1K tokens
- **Average LinkedIn Post**: ~200 tokens = $0.000004
- **10,000 posts**: ~$0.04

## Contributing

This is a template project. Feel free to:
- Add more sophisticated chunking strategies
- Implement chat session management
- Add authentication/authorization
- Integrate with LinkedIn API for automatic post fetching
- Add more vector database options (Pinecone, Weaviate, etc.)

## License

[Your License Here]

## Resources

- [pgvector Documentation](https://github.com/pgvector/pgvector)
- [OpenAI Embeddings Guide](https://platform.openai.com/docs/guides/embeddings)
- [RAG Pattern](https://www.anthropic.com/index/contextual-retrieval)
- [Go OpenAI Library](https://github.com/sashabaranov/go-openai)

## Support

For issues and questions:
1. Check the [Troubleshooting](#troubleshooting) section
2. Review existing GitHub issues
3. Create a new issue with detailed information

---

Built with ❤️ using Go, PostgreSQL, pgvector, and OpenAI

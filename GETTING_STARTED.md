# Getting Started with RAG Chatbot

## Quick Setup (5 minutes)

### Step 1: Set Your OpenAI API Key

```bash
export OPENAI_API_KEY="sk-your-key-here"
```

Or create a `.env` file:
```bash
cp .env.example .env
# Edit .env and add your key
```

### Step 2: Start PostgreSQL

```bash
docker-compose up -d postgres
```

Wait 10 seconds for PostgreSQL to initialize and create the tables.

### Step 3: Run the Application

```bash
# Download dependencies
go mod download

# Run the app
go run cmd/main.go
```

The server will start at `http://localhost:9090`

### Step 4: Test It!

```bash
# Ingest sample data
./examples/ingest_linkedin_posts.sh

# Search for content
./examples/search_example.sh "How do RAG systems work?"
```

## What You Just Built

✅ A vector-powered search engine for LinkedIn posts
✅ Semantic similarity search (finds meaning, not just keywords)
✅ RESTful API for document ingestion and search
✅ Automatic text chunking for large documents
✅ PostgreSQL with pgvector for scalable vector storage

## API Endpoints You Can Use

### Ingest a Document
```bash
curl -X POST http://localhost:9090/api/v1/documents \
  -H "Content-Type: application/json" \
  -d '{
    "content": "Your LinkedIn post content here...",
    "title": "Post Title",
    "author": "Your Name"
  }'
```

### Search for Similar Content
```bash
curl -X POST http://localhost:9090/api/v1/documents/search \
  -H "Content-Type: application/json" \
  -d '{
    "query": "What is RAG?",
    "limit": 3
  }'
```

### List All Documents
```bash
curl http://localhost:9090/api/v1/documents
```

## Next Steps

1. **Add Your Content**: Use the API to ingest your LinkedIn posts
2. **Build a Chat Interface**: Create a frontend that uses the search API
3. **Add RAG Chat**: Extend with GPT-4 to generate responses based on retrieved docs
4. **Customize**: Adjust chunking, embedding models, and search parameters

See [README_RAG.md](README_RAG.md) for full documentation.

## Common Issues

**Error: "OPENAI_API_KEY is required"**
- Make sure you've set the environment variable
- Check: `echo $OPENAI_API_KEY`

**Error: "connection refused"**
- PostgreSQL isn't running: `docker-compose up -d postgres`
- Wait 10 seconds after starting

**Slow searches?**
- Normal for first few searches (building indexes)
- Should be <10ms after warmup

## Architecture at a Glance

```
Your Query → Embedding Model (OpenAI) → Vector Search (pgvector) → Top 5 Similar Posts
```

The magic: Your search query is converted to a 1536-dimensional vector, then pgvector finds the closest vectors (most similar posts) using cosine similarity.

Happy building! 🚀

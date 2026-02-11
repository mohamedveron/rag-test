#!/bin/bash

# Example script to ingest LinkedIn posts into the RAG system
# Usage: ./ingest_linkedin_posts.sh

API_URL="http://localhost:9090/api/v1"

# Color codes for output
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "🚀 Starting LinkedIn Posts Ingestion..."
echo ""

# Example: Single post ingestion
echo "📝 Ingesting single LinkedIn post..."
curl -X POST "${API_URL}/documents" \
  -H "Content-Type: application/json" \
  -d '{
    "content": "Excited to share my thoughts on RAG (Retrieval Augmented Generation)! This technology is revolutionizing how we build AI applications by combining the power of large language models with domain-specific knowledge retrieval. Instead of relying solely on the model'\''s training data, RAG systems can query external knowledge bases in real-time, ensuring responses are both accurate and up-to-date. The key components are: 1) A vector database for efficient similarity search, 2) An embedding model to convert text into vectors, and 3) An LLM for natural language generation. This architecture is particularly powerful for building chatbots that need to answer questions based on specific documentation or company knowledge. #AI #MachineLearning #RAG",
    "content_type": "linkedin_post",
    "title": "Understanding RAG: The Future of AI Applications",
    "author": "Content Creator Name",
    "source_url": "https://linkedin.com/posts/example-1",
    "metadata": {
      "likes": 150,
      "comments": 25,
      "date": "2024-01-15"
    }
  }'

echo -e "\n${GREEN}✅ Single post ingested${NC}\n"
sleep 1

# Example: Batch ingestion
echo "📦 Ingesting batch of LinkedIn posts..."
curl -X POST "${API_URL}/documents/batch" \
  -H "Content-Type: application/json" \
  -d '{
    "documents": [
      {
        "content": "Building scalable microservices is an art. Today I want to share 5 key principles: 1) Design for failure - assume everything will break, 2) Use async communication where possible, 3) Implement proper monitoring and alerting, 4) Version your APIs from day one, 5) Document everything. These principles have helped us scale from 100 to 10M users. What are your go-to practices?",
        "content_type": "linkedin_post",
        "title": "5 Principles for Scalable Microservices",
        "author": "Content Creator Name",
        "source_url": "https://linkedin.com/posts/example-2",
        "metadata": {
          "likes": 230,
          "comments": 45,
          "date": "2024-01-20"
        }
      },
      {
        "content": "Just completed a deep dive into vector databases. Here'\''s what I learned: Vector databases like pgvector, Pinecone, and Weaviate are optimized for similarity search at scale. They use algorithms like HNSW and IVF to make search blazingly fast. The killer app? Semantic search that actually understands meaning, not just keywords. Use cases: recommendation engines, similarity detection, and of course, RAG systems. The future is vector-first!",
        "content_type": "linkedin_post",
        "title": "Deep Dive into Vector Databases",
        "author": "Content Creator Name",
        "source_url": "https://linkedin.com/posts/example-3",
        "metadata": {
          "likes": 180,
          "comments": 32,
          "date": "2024-01-25"
        }
      },
      {
        "content": "LLM prompt engineering is more than just writing good prompts. It'\''s about understanding the model'\''s capabilities and limitations. My framework: 1) Be specific and clear, 2) Provide examples (few-shot learning), 3) Use system prompts to set context, 4) Iterate and test, 5) Consider token limits. The difference between a mediocre and great prompt can be 10x in output quality. Master this skill!",
        "content_type": "linkedin_post",
        "title": "The Art of Prompt Engineering",
        "author": "Content Creator Name",
        "source_url": "https://linkedin.com/posts/example-4",
        "metadata": {
          "likes": 320,
          "comments": 67,
          "date": "2024-02-01"
        }
      }
    ]
  }'

echo -e "\n${GREEN}✅ Batch ingestion completed${NC}\n"

# List all documents
echo "📋 Fetching all documents..."
curl -X GET "${API_URL}/documents?limit=10" \
  -H "Content-Type: application/json" | jq '.'

echo -e "\n${GREEN}✅ All operations completed!${NC}"
echo ""
echo "💡 Next steps:"
echo "   - Try searching: curl -X POST ${API_URL}/documents/search -H 'Content-Type: application/json' -d '{\"query\":\"How do RAG systems work?\", \"limit\":3}'"
echo "   - View by author: curl -X GET ${API_URL}/documents/author/Content%20Creator%20Name"
echo ""

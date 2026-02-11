#!/bin/bash

# Example script to search for similar documents
# Usage: ./search_example.sh "your search query"

API_URL="http://localhost:9090/api/v1"
QUERY="${1:-How do I build scalable systems?}"

# Color codes
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}🔍 Searching for: \"${QUERY}\"${NC}"
echo ""

curl -X POST "${API_URL}/documents/search" \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"${QUERY}\", \"limit\":3}" \
  | jq '.results[] | {
      similarity: .similarity,
      title: .document.title,
      content: .document.content | .[0:200] + "...",
      author: .document.author
    }'

echo -e "\n${GREEN}✅ Search completed${NC}"

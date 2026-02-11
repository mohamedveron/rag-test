package domain

import (
	"time"

	"github.com/google/uuid"
)

// Document represents a document with its embedding
type Document struct {
	ID          int                    `json:"id"`
	Content     string                 `json:"content"`
	ContentType string                 `json:"content_type"`
	Title       string                 `json:"title,omitempty"`
	Author      string                 `json:"author,omitempty"`
	SourceURL   string                 `json:"source_url,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Embedding   []float32              `json:"-"` // Don't expose in JSON
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// SearchResult represents a document search result with similarity score
type SearchResult struct {
	Document   *Document `json:"document"`
	Similarity float64   `json:"similarity"`
}

// ChatSession represents a chat conversation session
type ChatSession struct {
	ID        int       `json:"id"`
	SessionID uuid.UUID `json:"session_id"`
	UserID    string    `json:"user_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ChatMessage represents a single message in a chat session
type ChatMessage struct {
	ID        int                    `json:"id"`
	SessionID uuid.UUID              `json:"session_id"`
	Role      string                 `json:"role"` // user, assistant, system
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
}

// ChatRequest represents a request to the chatbot
type ChatRequest struct {
	SessionID *uuid.UUID `json:"session_id,omitempty"`
	Message   string     `json:"message"`
	UserID    string     `json:"user_id,omitempty"`
}

// ChatResponse represents the chatbot's response
type ChatResponse struct {
	SessionID       uuid.UUID       `json:"session_id"`
	Message         string          `json:"message"`
	RelevantDocs    []*SearchResult `json:"relevant_docs,omitempty"`
	SourcesUsed     int             `json:"sources_used"`
	ConversationLen int             `json:"conversation_length"`
}

package documents

import (
	"context"
	"fmt"
	"strings"

	"github.com/mohamedveron/RAG-TEST/internal/documents/domain"
	"github.com/mohamedveron/RAG-TEST/internal/documents/persistence"
	"github.com/mohamedveron/RAG-TEST/internal/pkg/embeddings"
)

// Service handles document operations
type Service struct {
	store           persistence.DocumentStore
	embeddingsSvc   *embeddings.Service
	chunkSize       int
	chunkOverlap    int
	maxChunkSize    int
}

// Config holds the configuration for the documents service
type Config struct {
	ChunkSize    int // Default: 1000 characters
	ChunkOverlap int // Default: 200 characters
	MaxChunkSize int // Default: 8000 characters (OpenAI limit)
}

// NewService creates a new documents service
func NewService(store persistence.DocumentStore, embeddingsSvc *embeddings.Service, cfg *Config) (*Service, error) {
	if store == nil {
		return nil, fmt.Errorf("document store cannot be nil")
	}
	if embeddingsSvc == nil {
		return nil, fmt.Errorf("embeddings service cannot be nil")
	}

	if cfg == nil {
		cfg = &Config{
			ChunkSize:    1000,
			ChunkOverlap: 200,
			MaxChunkSize: 8000,
		}
	}

	return &Service{
		store:         store,
		embeddingsSvc: embeddingsSvc,
		chunkSize:     cfg.ChunkSize,
		chunkOverlap:  cfg.ChunkOverlap,
		maxChunkSize:  cfg.MaxChunkSize,
	}, nil
}

// IngestDocument ingests a document and generates its embedding
func (s *Service) IngestDocument(ctx context.Context, doc *domain.Document) error {
	// Validate document
	if doc.Content == "" {
		return fmt.Errorf("document content cannot be empty")
	}

	// For large documents, we might want to chunk them
	// For now, we'll handle documents as single chunks
	if len(doc.Content) > s.maxChunkSize {
		return s.ingestLargeDocument(ctx, doc)
	}

	// Generate embedding for the content
	embedding, err := s.embeddingsSvc.GenerateEmbedding(ctx, doc.Content)
	if err != nil {
		return fmt.Errorf("failed to generate embedding: %w", err)
	}

	doc.Embedding = embedding

	// Store the document
	if err := s.store.CreateDocument(ctx, doc); err != nil {
		return fmt.Errorf("failed to store document: %w", err)
	}

	return nil
}

// ingestLargeDocument handles large documents by chunking them
func (s *Service) ingestLargeDocument(ctx context.Context, doc *domain.Document) error {
	chunks := s.chunkText(doc.Content)

	// Store each chunk as a separate document
	for i, chunk := range chunks {
		chunkDoc := &domain.Document{
			Content:     chunk,
			ContentType: doc.ContentType,
			Title:       fmt.Sprintf("%s (Part %d/%d)", doc.Title, i+1, len(chunks)),
			Author:      doc.Author,
			SourceURL:   doc.SourceURL,
			Metadata:    doc.Metadata,
		}

		// Add chunk info to metadata
		if chunkDoc.Metadata == nil {
			chunkDoc.Metadata = make(map[string]interface{})
		}
		chunkDoc.Metadata["chunk_index"] = i
		chunkDoc.Metadata["total_chunks"] = len(chunks)
		chunkDoc.Metadata["original_title"] = doc.Title

		embedding, err := s.embeddingsSvc.GenerateEmbedding(ctx, chunk)
		if err != nil {
			return fmt.Errorf("failed to generate embedding for chunk %d: %w", i, err)
		}

		chunkDoc.Embedding = embedding

		if err := s.store.CreateDocument(ctx, chunkDoc); err != nil {
			return fmt.Errorf("failed to store chunk %d: %w", i, err)
		}
	}

	return nil
}

// chunkText splits text into overlapping chunks
func (s *Service) chunkText(text string) []string {
	var chunks []string
	textLen := len(text)

	for i := 0; i < textLen; i += (s.chunkSize - s.chunkOverlap) {
		end := i + s.chunkSize
		if end > textLen {
			end = textLen
		}

		chunk := text[i:end]
		// Trim whitespace
		chunk = strings.TrimSpace(chunk)
		if chunk != "" {
			chunks = append(chunks, chunk)
		}

		if end >= textLen {
			break
		}
	}

	return chunks
}

// IngestBatch ingests multiple documents in batch
func (s *Service) IngestBatch(ctx context.Context, docs []*domain.Document) error {
	for _, doc := range docs {
		if err := s.IngestDocument(ctx, doc); err != nil {
			return fmt.Errorf("failed to ingest document: %w", err)
		}
	}
	return nil
}

// GetDocument retrieves a document by ID
func (s *Service) GetDocument(ctx context.Context, id int) (*domain.Document, error) {
	return s.store.GetDocumentByID(ctx, id)
}

// ListDocuments lists documents with pagination
func (s *Service) ListDocuments(ctx context.Context, offset, limit int) ([]*domain.Document, error) {
	return s.store.ListDocuments(ctx, offset, limit)
}

// DeleteDocument deletes a document
func (s *Service) DeleteDocument(ctx context.Context, id int) error {
	return s.store.DeleteDocument(ctx, id)
}

// GetDocumentsByAuthor retrieves documents by author
func (s *Service) GetDocumentsByAuthor(ctx context.Context, author string, offset, limit int) ([]*domain.Document, error) {
	return s.store.GetDocumentsByAuthor(ctx, author, offset, limit)
}

// SearchSimilar searches for documents similar to the query text
func (s *Service) SearchSimilar(ctx context.Context, query string, limit int) ([]*domain.SearchResult, error) {
	// Generate embedding for the query
	embedding, err := s.embeddingsSvc.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	// Search for similar documents
	results, err := s.store.SearchSimilarDocuments(ctx, embedding, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search similar documents: %w", err)
	}

	return results, nil
}

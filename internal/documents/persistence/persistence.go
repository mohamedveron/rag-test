package persistence

import (
	"context"

	"github.com/mohamedveron/RAG-TEST/internal/documents/domain"
)

// DocumentStore defines the interface for document persistence operations
type DocumentStore interface {
	// CreateDocument creates a new document with its embedding
	CreateDocument(ctx context.Context, doc *domain.Document) error

	// GetDocumentByID retrieves a document by its ID
	GetDocumentByID(ctx context.Context, id int) (*domain.Document, error)

	// SearchSimilarDocuments finds documents similar to the given embedding
	SearchSimilarDocuments(ctx context.Context, embedding []float32, limit int) ([]*domain.SearchResult, error)

	// ListDocuments lists all documents with pagination
	ListDocuments(ctx context.Context, offset, limit int) ([]*domain.Document, error)

	// DeleteDocument deletes a document by its ID
	DeleteDocument(ctx context.Context, id int) error

	// UpdateDocument updates an existing document
	UpdateDocument(ctx context.Context, doc *domain.Document) error

	// GetDocumentsByAuthor retrieves documents by author
	GetDocumentsByAuthor(ctx context.Context, author string, offset, limit int) ([]*domain.Document, error)
}

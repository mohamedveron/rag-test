package api

import (
	"context"

	"github.com/mohamedveron/RAG-TEST/internal/documents"
	"github.com/mohamedveron/RAG-TEST/internal/documents/domain"
)

// DocumentsAPI defines the API interface for documents
type DocumentsAPI interface {
	IngestDocument(ctx context.Context, doc *domain.Document) error
	IngestBatch(ctx context.Context, docs []*domain.Document) error
	GetDocument(ctx context.Context, id int) (*domain.Document, error)
	ListDocuments(ctx context.Context, offset, limit int) ([]*domain.Document, error)
	DeleteDocument(ctx context.Context, id int) error
	GetDocumentsByAuthor(ctx context.Context, author string, offset, limit int) ([]*domain.Document, error)
	SearchSimilar(ctx context.Context, query string, limit int) ([]*domain.SearchResult, error)
}

// documentsAPI implements DocumentsAPI
type documentsAPI struct {
	docService *documents.Service
}

// IngestDocument ingests a document
func (d *documentsAPI) IngestDocument(ctx context.Context, doc *domain.Document) error {
	return d.docService.IngestDocument(ctx, doc)
}

// IngestBatch ingests multiple documents
func (d *documentsAPI) IngestBatch(ctx context.Context, docs []*domain.Document) error {
	return d.docService.IngestBatch(ctx, docs)
}

// GetDocument retrieves a document by ID
func (d *documentsAPI) GetDocument(ctx context.Context, id int) (*domain.Document, error) {
	return d.docService.GetDocument(ctx, id)
}

// ListDocuments lists documents with pagination
func (d *documentsAPI) ListDocuments(ctx context.Context, offset, limit int) ([]*domain.Document, error) {
	return d.docService.ListDocuments(ctx, offset, limit)
}

// DeleteDocument deletes a document
func (d *documentsAPI) DeleteDocument(ctx context.Context, id int) error {
	return d.docService.DeleteDocument(ctx, id)
}

// GetDocumentsByAuthor retrieves documents by author
func (d *documentsAPI) GetDocumentsByAuthor(ctx context.Context, author string, offset, limit int) ([]*domain.Document, error) {
	return d.docService.GetDocumentsByAuthor(ctx, author, offset, limit)
}

// SearchSimilar searches for similar documents
func (d *documentsAPI) SearchSimilar(ctx context.Context, query string, limit int) ([]*domain.SearchResult, error) {
	return d.docService.SearchSimilar(ctx, query, limit)
}

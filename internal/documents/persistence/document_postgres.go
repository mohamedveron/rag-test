package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/mohamedveron/RAG-TEST/internal/documents/domain"
	"github.com/mohamedveron/RAG-TEST/internal/pkg/datastore"
	"github.com/pgvector/pgvector-go"
)

// DocumentPostgresStore implements DocumentStore for PostgreSQL with pgvector
type DocumentPostgresStore struct {
	ds *datastore.Service
}

// NewDocumentPostgresStore creates a new PostgreSQL document store
func NewDocumentPostgresStore(ds *datastore.Service) (*DocumentPostgresStore, error) {
	if ds == nil {
		return nil, fmt.Errorf("datastore service cannot be nil")
	}
	return &DocumentPostgresStore{ds: ds}, nil
}

// CreateDocument creates a new document with its embedding
func (s *DocumentPostgresStore) CreateDocument(ctx context.Context, doc *domain.Document) error {
	metadataJSON, err := json.Marshal(doc.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO documents (content, content_type, title, author, source_url, metadata, embedding)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	embedding := pgvector.NewVector(doc.Embedding)

	err = s.ds.Pool.QueryRow(
		ctx,
		query,
		doc.Content,
		doc.ContentType,
		doc.Title,
		doc.Author,
		doc.SourceURL,
		metadataJSON,
		embedding,
	).Scan(&doc.ID, &doc.CreatedAt, &doc.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create document: %w", err)
	}

	return nil
}

// GetDocumentByID retrieves a document by its ID
func (s *DocumentPostgresStore) GetDocumentByID(ctx context.Context, id int) (*domain.Document, error) {
	query := `
		SELECT id, content, content_type, title, author, source_url, metadata, embedding, created_at, updated_at
		FROM documents
		WHERE id = $1
	`

	doc := &domain.Document{}
	var metadataJSON []byte
	var embedding pgvector.Vector

	err := s.ds.Pool.QueryRow(ctx, query, id).Scan(
		&doc.ID,
		&doc.Content,
		&doc.ContentType,
		&doc.Title,
		&doc.Author,
		&doc.SourceURL,
		&metadataJSON,
		&embedding,
		&doc.CreatedAt,
		&doc.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("document not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &doc.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	doc.Embedding = embedding.Slice()

	return doc, nil
}

// SearchSimilarDocuments finds documents similar to the given embedding using cosine similarity
func (s *DocumentPostgresStore) SearchSimilarDocuments(ctx context.Context, embedding []float32, limit int) ([]*domain.SearchResult, error) {
	query := `
		SELECT
			id, content, content_type, title, author, source_url, metadata, created_at, updated_at,
			1 - (embedding <=> $1) as similarity
		FROM documents
		WHERE embedding IS NOT NULL
		ORDER BY embedding <=> $1
		LIMIT $2
	`

	embeddingVec := pgvector.NewVector(embedding)

	rows, err := s.ds.Pool.Query(ctx, query, embeddingVec, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search similar documents: %w", err)
	}
	defer rows.Close()

	var results []*domain.SearchResult

	for rows.Next() {
		doc := &domain.Document{}
		var metadataJSON []byte
		var similarity float64

		err := rows.Scan(
			&doc.ID,
			&doc.Content,
			&doc.ContentType,
			&doc.Title,
			&doc.Author,
			&doc.SourceURL,
			&metadataJSON,
			&doc.CreatedAt,
			&doc.UpdatedAt,
			&similarity,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan document: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &doc.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
			}
		}

		results = append(results, &domain.SearchResult{
			Document:   doc,
			Similarity: similarity,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating documents: %w", err)
	}

	return results, nil
}

// ListDocuments lists all documents with pagination
func (s *DocumentPostgresStore) ListDocuments(ctx context.Context, offset, limit int) ([]*domain.Document, error) {
	query := squirrel.
		Select("id", "content", "content_type", "title", "author", "source_url", "metadata", "created_at", "updated_at").
		From("documents").
		OrderBy("created_at DESC").
		Offset(uint64(offset)).
		Limit(uint64(limit)).
		PlaceholderFormat(squirrel.Dollar)

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	rows, err := s.ds.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list documents: %w", err)
	}
	defer rows.Close()

	var documents []*domain.Document

	for rows.Next() {
		doc := &domain.Document{}
		var metadataJSON []byte

		err := rows.Scan(
			&doc.ID,
			&doc.Content,
			&doc.ContentType,
			&doc.Title,
			&doc.Author,
			&doc.SourceURL,
			&metadataJSON,
			&doc.CreatedAt,
			&doc.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan document: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &doc.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
			}
		}

		documents = append(documents, doc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating documents: %w", err)
	}

	return documents, nil
}

// DeleteDocument deletes a document by its ID
func (s *DocumentPostgresStore) DeleteDocument(ctx context.Context, id int) error {
	query := `DELETE FROM documents WHERE id = $1`

	cmdTag, err := s.ds.Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("document not found")
	}

	return nil
}

// UpdateDocument updates an existing document
func (s *DocumentPostgresStore) UpdateDocument(ctx context.Context, doc *domain.Document) error {
	metadataJSON, err := json.Marshal(doc.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		UPDATE documents
		SET content = $1, content_type = $2, title = $3, author = $4, source_url = $5, metadata = $6, embedding = $7
		WHERE id = $8
		RETURNING updated_at
	`

	embedding := pgvector.NewVector(doc.Embedding)

	err = s.ds.Pool.QueryRow(
		ctx,
		query,
		doc.Content,
		doc.ContentType,
		doc.Title,
		doc.Author,
		doc.SourceURL,
		metadataJSON,
		embedding,
		doc.ID,
	).Scan(&doc.UpdatedAt)

	if err == sql.ErrNoRows {
		return fmt.Errorf("document not found")
	}
	if err != nil {
		return fmt.Errorf("failed to update document: %w", err)
	}

	return nil
}

// GetDocumentsByAuthor retrieves documents by author
func (s *DocumentPostgresStore) GetDocumentsByAuthor(ctx context.Context, author string, offset, limit int) ([]*domain.Document, error) {
	query := squirrel.
		Select("id", "content", "content_type", "title", "author", "source_url", "metadata", "created_at", "updated_at").
		From("documents").
		Where(squirrel.Eq{"author": author}).
		OrderBy("created_at DESC").
		Offset(uint64(offset)).
		Limit(uint64(limit)).
		PlaceholderFormat(squirrel.Dollar)

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	rows, err := s.ds.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get documents by author: %w", err)
	}
	defer rows.Close()

	var documents []*domain.Document

	for rows.Next() {
		doc := &domain.Document{}
		var metadataJSON []byte

		err := rows.Scan(
			&doc.ID,
			&doc.Content,
			&doc.ContentType,
			&doc.Title,
			&doc.Author,
			&doc.SourceURL,
			&metadataJSON,
			&doc.CreatedAt,
			&doc.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan document: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &doc.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
			}
		}

		documents = append(documents, doc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating documents: %w", err)
	}

	return documents, nil
}

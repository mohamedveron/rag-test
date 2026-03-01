package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/mohamedveron/RAG-TEST/internal/documents/domain"
	"github.com/mohamedveron/RAG-TEST/internal/pkg/logger"
)

// IngestDocumentRequest represents the request to ingest a document
type IngestDocumentRequest struct {
	Content     string                 `json:"content"`
	ContentType string                 `json:"content_type,omitempty"` // linkedin_post, document, article
	Title       string                 `json:"title,omitempty"`
	Author      string                 `json:"author,omitempty"`
	SourceURL   string                 `json:"source_url,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// IngestBatchRequest represents the request to ingest multiple documents
type IngestBatchRequest struct {
	Documents []IngestDocumentRequest `json:"documents"`
}

// SearchRequest represents a search query request
type SearchRequest struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"`
}

// IngestDocument handles POST /documents
func (s *HTTP) IngestDocument(w http.ResponseWriter, r *http.Request) {
	var req IngestDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("failed to decode request", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Content == "" {
		respondWithError(w, http.StatusBadRequest, "Content is required")
		return
	}

	// Set default content type
	if req.ContentType == "" {
		req.ContentType = "linkedin_post"
	}

	doc := &domain.Document{
		Content:     req.Content,
		ContentType: req.ContentType,
		Title:       req.Title,
		Author:      req.Author,
		SourceURL:   req.SourceURL,
		Metadata:    req.Metadata,
	}

	if err := s.apis.Documents().IngestDocument(r.Context(), doc); err != nil {
		logger.Error("failed to ingest document", err)
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to ingest document: %v", err))
		return
	}

	respondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"id":      doc.ID,
		"message": "Document ingested successfully",
	})
}

// IngestBatch handles POST /documents/batch
func (s *HTTP) IngestBatch(w http.ResponseWriter, r *http.Request) {
	var req IngestBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("failed to decode request", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if len(req.Documents) == 0 {
		respondWithError(w, http.StatusBadRequest, "At least one document is required")
		return
	}

	docs := make([]*domain.Document, 0, len(req.Documents))
	for _, docReq := range req.Documents {
		if docReq.Content == "" {
			continue
		}

		if docReq.ContentType == "" {
			docReq.ContentType = "linkedin_post"
		}

		docs = append(docs, &domain.Document{
			Content:     docReq.Content,
			ContentType: docReq.ContentType,
			Title:       docReq.Title,
			Author:      docReq.Author,
			SourceURL:   docReq.SourceURL,
			Metadata:    docReq.Metadata,
		})
	}

	if err := s.apis.Documents().IngestBatch(r.Context(), docs); err != nil {
		logger.Error("failed to ingest batch", err)
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to ingest documents: %v", err))
		return
	}

	respondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"message":        "Documents ingested successfully",
		"count":          len(docs),
		"total_received": len(req.Documents),
	})
}

// GetDocument handles GET /documents/{id}
func (s *HTTP) GetDocument(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid document ID")
		return
	}

	doc, err := s.apis.Documents().GetDocument(r.Context(), id)
	if err != nil {
		logger.Error("failed to get document", err)
		respondWithError(w, http.StatusNotFound, "Document not found")
		return
	}

	respondWithJSON(w, http.StatusOK, doc)
}

// ListDocuments handles GET /documents
func (s *HTTP) ListDocuments(w http.ResponseWriter, r *http.Request) {
	offsetStr := r.URL.Query().Get("offset")
	limitStr := r.URL.Query().Get("limit")

	offset := 0
	limit := 20

	if offsetStr != "" {
		if val, err := strconv.Atoi(offsetStr); err == nil && val >= 0 {
			offset = val
		}
	}

	if limitStr != "" {
		if val, err := strconv.Atoi(limitStr); err == nil && val > 0 && val <= 100 {
			limit = val
		}
	}

	docs, err := s.apis.Documents().ListDocuments(r.Context(), offset, limit)
	if err != nil {
		logger.Error("failed to list documents", err)
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list documents: %v", err))
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"documents": docs,
		"offset":    offset,
		"limit":     limit,
		"count":     len(docs),
	})
}

// DeleteDocument handles DELETE /documents/{id}
func (s *HTTP) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid document ID")
		return
	}

	if err := s.apis.Documents().DeleteDocument(r.Context(), id); err != nil {
		logger.Error("failed to delete document", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete document")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Document deleted successfully",
	})
}

// SearchDocuments handles POST /documents/search
func (s *HTTP) SearchDocuments(w http.ResponseWriter, r *http.Request) {
	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("failed to decode request", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Query == "" {
		respondWithError(w, http.StatusBadRequest, "Query is required")
		return
	}

	if req.Limit == 0 {
		req.Limit = 5
	}
	if req.Limit > 20 {
		req.Limit = 20
	}

	results, err := s.apis.Documents().SearchSimilar(r.Context(), req.Query, req.Limit)
	if err != nil {
		logger.Error("failed to search documents", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to search documents")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"results": results,
		"count":   len(results),
	})
}

// GetDocumentsByAuthor handles GET /documents/author/{author}
func (s *HTTP) GetDocumentsByAuthor(w http.ResponseWriter, r *http.Request) {
	author := chi.URLParam(r, "author")
	if author == "" {
		respondWithError(w, http.StatusBadRequest, "Author is required")
		return
	}

	offsetStr := r.URL.Query().Get("offset")
	limitStr := r.URL.Query().Get("limit")

	offset := 0
	limit := 20

	if offsetStr != "" {
		if val, err := strconv.Atoi(offsetStr); err == nil && val >= 0 {
			offset = val
		}
	}

	if limitStr != "" {
		if val, err := strconv.Atoi(limitStr); err == nil && val > 0 && val <= 100 {
			limit = val
		}
	}

	docs, err := s.apis.Documents().GetDocumentsByAuthor(r.Context(), author, offset, limit)
	if err != nil {
		logger.Error("failed to get documents by author", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get documents by author")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"documents": docs,
		"author":    author,
		"offset":    offset,
		"limit":     limit,
		"count":     len(docs),
	})
}

// Helper functions
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Internal server error"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

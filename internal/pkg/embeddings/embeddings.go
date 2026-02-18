package embeddings

import (
	"context"
	"fmt"

	"github.com/sashabaranov/go-openai"
)

// Service handles embedding generation using OpenAI
type Service struct {
	client    *openai.Client
	model     openai.EmbeddingModel
	modelName string
}

// Config holds the configuration for the embeddings service
type Config struct {
	APIKey string
	Model  string // Default: text-embedding-3-small
}

// NewService creates a new embeddings service
func NewService(cfg *Config) (*Service, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("OpenAI API key is required")
	}

	modelName := cfg.Model
	if modelName == "" {
		modelName = "text-embedding-3-small" // text-embedding-3-small (1536 dimensions)
	}

	// Parse the model name into EmbeddingModel type
	var model openai.EmbeddingModel
	if err := model.UnmarshalText([]byte(modelName)); err != nil {
		return nil, fmt.Errorf("invalid embedding model: %w", err)
	}

	client := openai.NewClient(cfg.APIKey)

	return &Service{
		client:    client,
		model:     model,
		modelName: modelName,
	}, nil
}

// GenerateEmbedding generates an embedding vector for the given text
func (s *Service) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	resp, err := s.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Input: []string{text},
		Model: s.model,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create embedding: %w", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no embedding data returned")
	}

	return resp.Data[0].Embedding, nil
}

// GenerateBatchEmbeddings generates embeddings for multiple texts in a single API call
func (s *Service) GenerateBatchEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("texts cannot be empty")
	}

	// OpenAI has a limit on batch size, typically around 2048 tokens total
	// For safety, we'll process in smaller batches if needed
	const maxBatchSize = 20
	var allEmbeddings [][]float32

	for i := 0; i < len(texts); i += maxBatchSize {
		end := i + maxBatchSize
		if end > len(texts) {
			end = len(texts)
		}

		batch := texts[i:end]
		resp, err := s.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
			Input: batch,
			Model: s.model,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create embeddings for batch: %w", err)
		}

		for _, data := range resp.Data {
			allEmbeddings = append(allEmbeddings, data.Embedding)
		}
	}

	return allEmbeddings, nil
}

// GetDimensions returns the dimension size of the embeddings
func (s *Service) GetDimensions() int {
	// text-embedding-3-small produces 1536 dimensions
	// text-embedding-3-large produces 3072 dimensions
	if s.modelName == "text-embedding-3-large" {
		return 3072
	}
	return 1536
}

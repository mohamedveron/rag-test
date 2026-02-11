package main

import (
	"fmt"

	"github.com/mohamedveron/RAG-TEST/cmd/server/http"
	"github.com/mohamedveron/RAG-TEST/internal/api"
	"github.com/mohamedveron/RAG-TEST/internal/configs"
	"github.com/mohamedveron/RAG-TEST/internal/documents"
	docPersistence "github.com/mohamedveron/RAG-TEST/internal/documents/persistence"
	"github.com/mohamedveron/RAG-TEST/internal/pkg/datastore"
	"github.com/mohamedveron/RAG-TEST/internal/pkg/embeddings"
	"github.com/mohamedveron/RAG-TEST/internal/pkg/logger"
	"github.com/mohamedveron/RAG-TEST/internal/users"
	"github.com/mohamedveron/RAG-TEST/internal/users/persistence"
)

func main() {

	// load configuration
	cfg, err := configs.New()
	if err != nil {
		logger.Fatal(fmt.Sprintf("%+v", err))
		return
	}

	dscfg, err := cfg.Datastore()
	if err != nil {
		logger.Fatal(fmt.Sprintf("%+v", err))
		return
	}

	pqdriver, err := datastore.NewPostgresService(dscfg)
	if err != nil {
		logger.Fatal(fmt.Sprintf("%+v", err))
		return
	}

	// Initialize users service
	userStore, err := persistence.NewUserPostgresPersistence(pqdriver)
	if err != nil {
		logger.Fatal(fmt.Sprintf("%+v", err))
		return
	}
	us, err := users.NewService(userStore)
	if err != nil {
		logger.Fatal(fmt.Sprintf("%+v", err))
		return
	}

	// Initialize OpenAI API key
	openaiAPIKey, err := cfg.OpenAI()
	if err != nil {
		logger.Fatal(fmt.Sprintf("OpenAI configuration error: %+v", err))
		return
	}

	// Initialize embeddings service
	embeddingsSvc, err := embeddings.NewService(&embeddings.Config{
		APIKey: openaiAPIKey,
		Model:  "text-embedding-3-small",
	})
	if err != nil {
		logger.Fatal(fmt.Sprintf("Failed to initialize embeddings service: %+v", err))
		return
	}

	// Initialize documents service
	docStore, err := docPersistence.NewDocumentPostgresStore(pqdriver)
	if err != nil {
		logger.Fatal(fmt.Sprintf("Failed to initialize document store: %+v", err))
		return
	}

	docService, err := documents.NewService(docStore, embeddingsSvc, &documents.Config{
		ChunkSize:    1000,
		ChunkOverlap: 200,
		MaxChunkSize: 8000,
	})
	if err != nil {
		logger.Fatal(fmt.Sprintf("Failed to initialize document service: %+v", err))
		return
	}

	// Initialize API with all services
	a, err := api.NewService(us, docService)
	if err != nil {
		logger.Fatal(fmt.Sprintf("%+v", err))
		return
	}

	httpCfg, err := cfg.HTTP()
	if err != nil {
		logger.Fatal(fmt.Sprintf("%+v", err))
		return
	}

	server := http.New(a, httpCfg)
	server.Start()

}

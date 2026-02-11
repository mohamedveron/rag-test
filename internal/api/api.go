package api

import (
	"time"

	"github.com/mohamedveron/RAG-TEST/internal/documents"
	"github.com/mohamedveron/RAG-TEST/internal/users"
)

var (
	now = time.Now()
)

// API holds all the dependencies required to expose APIs. And each API is a function with *API as its receiver
type API struct {
	users     *users.UsersService
	documents DocumentsAPI
}

// Health returns the health of the app along with other info like version
func (a *API) Health() (map[string]interface{}, error) {
	return map[string]interface{}{
		"env":        "testing",
		"version":    "v0.1.0",
		"commit":     "<git commit hash>",
		"status":     "all systems up and running",
		"startedAt":  now.String(),
		"releasedOn": now.String(),
	}, nil

}

// Documents returns the documents API
func (a *API) Documents() DocumentsAPI {
	return a.documents
}

// NewService returns a new instance of API with all the dependencies initialized
func NewService(us *users.UsersService, ds *documents.Service) (*API, error) {
	return &API{
		users: us,
		documents: &documentsAPI{
			docService: ds,
		},
	}, nil
}

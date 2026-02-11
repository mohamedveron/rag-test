package persistence

import (
	"context"

	"github.com/mohamedveron/RAG-TEST/internal/users/domain"
)

type UsersPersistence interface {
	Create(ctx context.Context, u *domain.User) error
	ReadByEmail(ctx context.Context, email string) (*domain.User, error)
}

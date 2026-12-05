package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/repository"
)

// Repository represents a Git repository in a project.
type Repository struct {
	ID           int
	ProjectID    int
	Name         string
	Description  string
	HookURL      string
	HTTPURL      string
	SSHURL       string
	DisplayOrder int
	PushedAt     Timestamp
	CreatedUser  *User
	Created      Timestamp
	UpdatedUser  *User
	Updated      Timestamp
}

// ──────────────────────────────────────────────────────────────
//  RepositoryService
// ──────────────────────────────────────────────────────────────

// RepositoryService handles communication with the repository-related methods of the Backlog API.
type RepositoryService struct {
	base *repository.Service
}

// List returns a list of Git repositories in a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-git-repositories
func (s *RepositoryService) List(ctx context.Context, projectIDOrKey string) ([]*Repository, error) {
	v, err := s.base.List(ctx, projectIDOrKey)
	return repositoriesFromModel(v), convertError(err)
}

// One returns information about a specific Git repository.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-git-repository
func (s *RepositoryService) One(ctx context.Context, projectIDOrKey string, repositoryIDOrName string) (*Repository, error) {
	v, err := s.base.One(ctx, projectIDOrKey, repositoryIDOrName)
	return repositoryFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newRepositoryService(method *client.Method) *RepositoryService {
	return &RepositoryService{
		base: repository.NewService(method),
	}
}

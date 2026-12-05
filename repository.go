package backlog

import (
	"context"

	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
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
	method *client.Method
}

// List returns a list of Git repositories in a project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-git-repositories
func (s *RepositoryService) List(ctx context.Context, projectIDOrKey string) ([]*Repository, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories")
	resp, err := s.method.Get(ctx, spath, url.Values{})
	if err != nil {
		// repositoriesFromModel returns an empty slice for nil (#755).
		return repositoriesFromModel(nil), convertError(err)
	}

	v := []*model.Repository{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return repositoriesFromModel(nil), convertError(err)
	}

	return repositoriesFromModel(v), nil
}

// One returns information about a specific Git repository.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-git-repository
func (s *RepositoryService) One(ctx context.Context, projectIDOrKey string, repositoryIDOrName string) (*Repository, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateRepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName)
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Repository{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return repositoryFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newRepositoryService(method *client.Method) *RepositoryService {
	return &RepositoryService{
		method: method,
	}
}

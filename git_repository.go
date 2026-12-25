package backlog

import (
	"context"
	"time"

	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// GitRepository represents a Git repository in a project.
type GitRepository struct {
	ID           int
	ProjectID    int
	Name         string
	Description  string
	HookURL      string
	HTTPURL      string
	SSHURL       string
	DisplayOrder int
	PushedAt     time.Time
	CreatedUser  *User
	Created      time.Time
	UpdatedUser  *User
	Updated      time.Time
}

// ──────────────────────────────────────────────────────────────
//  GitRepositoryService
// ──────────────────────────────────────────────────────────────

// GitRepositoryService handles communication with the Git repository-related methods of the Backlog API.
type GitRepositoryService struct {
	method *client.Method
}

// List returns a list of Git repositories in a project.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-git-repositories/
func (s *GitRepositoryService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*GitRepository, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Repository{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return gitRepositoriesFromModel(v), nil
}

// One returns information about a specific Git repository.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-git-repository/
func (s *GitRepositoryService) One(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, opts ...RequestOption) (*GitRepository, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.RepositoryIDOrName(repositoryIDOrName); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "git", "repositories", repositoryIDOrName)
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Repository{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return gitRepositoryFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newGitRepositoryService(method *client.Method) *GitRepositoryService {
	return &GitRepositoryService{
		method: method,
	}
}

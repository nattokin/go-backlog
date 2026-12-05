package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  ProjectSharedFileService
// ──────────────────────────────────────────────────────────────

// ProjectSharedFileService handles communication with the project shared-file-related methods of the Backlog API.
type ProjectSharedFileService struct {
	base *project.SharedFileService

	// Option provides the options accepted by [ProjectSharedFileService] methods.
	Option *ProjectSharedFileOptionService
}

// List returns a list of shared files in the directory of the project.
//
// dirPath is the directory path shown in the project's file tree, e.g. "/design/".
// Use "/" to list the project root. The path is always sent with a trailing
// slash, so "/design" and "/design/" are equivalent.
//
// This method supports options returned by methods in [ProjectSharedFileOptionService],
// such as:
//   - [ProjectSharedFileOptionService.WithCount]
//   - [ProjectSharedFileOptionService.WithOffset]
//   - [ProjectSharedFileOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-shared-files
func (s *ProjectSharedFileService) List(ctx context.Context, projectIDOrKey, dirPath string, opts ...RequestOption) ([]*SharedFile, error) {
	v, err := s.base.List(ctx, projectIDOrKey, dirPath, toInnerOptions(opts)...)
	return sharedFilesFromModel(v), convertError(err)
}

// Download downloads a shared file from the project.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-file
func (s *ProjectSharedFileService) Download(ctx context.Context, projectIDOrKey string, sharedFileID int) (*FileData, error) {
	v, err := s.base.Download(ctx, projectIDOrKey, sharedFileID)
	return fileDataFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  ProjectSharedFileOptionService
// ──────────────────────────────────────────────────────────────

// ProjectSharedFileOptionService provides a domain-specific set of option builders
// for operations within the ProjectSharedFileService.
type ProjectSharedFileOptionService struct {
	base *option.OptionService
}

// WithCount sets the number of shared files to retrieve (1-1000).
func (s *ProjectSharedFileOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithSharedFileCount(count)}
}

// WithOffset sets the number of shared files to skip.
func (s *ProjectSharedFileOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: s.base.WithOffset(offset)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *ProjectSharedFileOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectSharedFileService(method *client.Method, option *option.OptionService) *ProjectSharedFileService {
	return &ProjectSharedFileService{
		base:   project.NewSharedFileService(method),
		Option: newProjectSharedFileOptionService(option),
	}
}

func newProjectSharedFileOptionService(option *option.OptionService) *ProjectSharedFileOptionService {
	return &ProjectSharedFileOptionService{
		base: option,
	}
}

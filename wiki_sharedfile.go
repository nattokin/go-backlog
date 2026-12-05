package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/wiki"
)

// ──────────────────────────────────────────────────────────────
//  WikiSharedFileService
// ──────────────────────────────────────────────────────────────

// WikiSharedFileService handles communication with the wiki shared-file-related methods of the Backlog API.
type WikiSharedFileService struct {
	base *wiki.SharedFileService
}

// List returns a list of shared files linked to the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-shared-files-on-wiki
func (s *WikiSharedFileService) List(ctx context.Context, wikiID int) ([]*SharedFile, error) {
	v, err := s.base.List(ctx, wikiID)
	return sharedFilesFromModel(v), convertError(err)
}

// Link links shared files to the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/link-shared-files-to-wiki
func (s *WikiSharedFileService) Link(ctx context.Context, wikiID int, sharedFileIDs []int) ([]*SharedFile, error) {
	v, err := s.base.Link(ctx, wikiID, sharedFileIDs)
	return sharedFilesFromModel(v), convertError(err)
}

// Unlink removes a shared file link from the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-link-to-shared-file-from-wiki
func (s *WikiSharedFileService) Unlink(ctx context.Context, wikiID, sharedFileID int) (*SharedFile, error) {
	v, err := s.base.Unlink(ctx, wikiID, sharedFileID)
	return sharedFileFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiSharedFileService(method *client.Method) *WikiSharedFileService {
	return &WikiSharedFileService{
		base: wiki.NewSharedFileService(method),
	}
}

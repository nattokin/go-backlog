package backlog

import (
	"context"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  WikiSharedFileService
// ──────────────────────────────────────────────────────────────

// WikiSharedFileService handles communication with the wiki shared-file-related methods of the Backlog API.
type WikiSharedFileService struct {
	base *sharedFileService
}

// List returns a list of shared files linked to the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-shared-files-on-wiki
func (s *WikiSharedFileService) List(ctx context.Context, wikiID int) ([]*SharedFile, error) {
	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "sharedFiles")
	v, err := s.base.List(ctx, spath)
	return sharedFilesFromModel(v), convertError(err)
}

// Link links shared files to the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/link-shared-files-to-wiki
func (s *WikiSharedFileService) Link(ctx context.Context, wikiID int, sharedFileIDs []int) ([]*SharedFile, error) {
	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if len(sharedFileIDs) == 0 {
		ves = append(ves, validation.NewError("sharedFileIDs", "sharedFileIDs must not be empty"))
	} else {
		for _, id := range sharedFileIDs {
			if ve := validate.ValidateSharedFileID(id); ve != nil {
				ves = append(ves, ve)
				break
			}
		}
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "sharedFiles")
	v, err := s.base.Link(ctx, spath, sharedFileIDs)
	return sharedFilesFromModel(v), convertError(err)
}

// Unlink removes a shared file link from the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-link-to-shared-file-from-wiki
func (s *WikiSharedFileService) Unlink(ctx context.Context, wikiID, sharedFileID int) (*SharedFile, error) {
	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateSharedFileID(sharedFileID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "sharedFiles", strconv.Itoa(sharedFileID))
	v, err := s.base.Unlink(ctx, spath)
	return sharedFileFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiSharedFileService(method *client.Method) *WikiSharedFileService {
	return &WikiSharedFileService{
		base: newSharedFileService(method),
	}
}

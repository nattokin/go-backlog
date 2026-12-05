package backlog

import (
	"context"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// IssueSharedFileService handles communication with the issue shared-file-related methods of the Backlog API.
type IssueSharedFileService struct {
	base *sharedFileService
}

// List returns a list of shared files linked to the issue.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-linked-shared-files
func (s *IssueSharedFileService) List(ctx context.Context, issueIDOrKey string) ([]*SharedFile, error) {
	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "sharedFiles")
	v, err := s.base.List(ctx, spath)
	return sharedFilesFromModel(v), convertError(err)
}

// Link links shared files to the issue.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/link-shared-files-to-issue
func (s *IssueSharedFileService) Link(ctx context.Context, issueIDOrKey string, sharedFileIDs []int) ([]*SharedFile, error) {
	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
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

	spath := client.PathJoin("issues", issueIDOrKey, "sharedFiles")
	v, err := s.base.Link(ctx, spath, sharedFileIDs)
	return sharedFilesFromModel(v), convertError(err)
}

// Unlink removes a shared file link from the issue.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-link-to-shared-file-from-issue
func (s *IssueSharedFileService) Unlink(ctx context.Context, issueIDOrKey string, sharedFileID int) (*SharedFile, error) {
	var ves validation.Errors
	if ve := validate.ValidateIssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateSharedFileID(sharedFileID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "sharedFiles", strconv.Itoa(sharedFileID))
	v, err := s.base.Unlink(ctx, spath)
	return sharedFileFromModel(v), convertError(err)
}

func newIssueSharedFileService(method *client.Method) *IssueSharedFileService {
	return &IssueSharedFileService{
		base: newSharedFileService(method),
	}
}

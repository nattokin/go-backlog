package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// IssueSharedFileService handles communication with the issue shared-file-related methods of the Backlog API.
type IssueSharedFileService struct {
	base *sharedFileService
}

// List returns a list of shared files linked to the issue.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-linked-shared-files/
func (s *IssueSharedFileService) List(ctx context.Context, issueIDOrKey string, opts ...RequestOption) ([]*SharedFile, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "sharedFiles")
	return s.base.list(ctx, spath, query, cfg)
}

// Link links shared files to the issue.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/link-shared-files-to-issue/
func (s *IssueSharedFileService) Link(ctx context.Context, issueIDOrKey string, sharedFileIDs []int, opts ...RequestOption) ([]*SharedFile, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.NonEmptyInts("sharedFileIDs", sharedFileIDs); ve != nil {
		ves = append(ves, ve)
	} else {
		for _, id := range sharedFileIDs {
			if ve := validation.SharedFileID(id); ve != nil {
				ves = append(ves, ve)
				break
			}
		}
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "sharedFiles")
	return s.base.link(ctx, spath, form, sharedFileIDs, cfg)
}

// Unlink removes a shared file link from the issue.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-link-to-shared-file-from-issue/
func (s *IssueSharedFileService) Unlink(ctx context.Context, issueIDOrKey string, sharedFileID int, opts ...RequestOption) (*SharedFile, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.SharedFileID(sharedFileID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "sharedFiles", strconv.Itoa(sharedFileID))
	return s.base.unlink(ctx, spath, form, cfg)
}

func newIssueSharedFileService(method *client.Method) *IssueSharedFileService {
	return &IssueSharedFileService{
		base: newSharedFileService(method),
	}
}

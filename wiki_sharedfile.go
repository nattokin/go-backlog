package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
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
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-shared-files-on-wiki/
func (s *WikiSharedFileService) List(ctx context.Context, wikiID int, opts ...RequestOption) ([]*SharedFile, error) {
	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "sharedFiles")
	return s.base.list(ctx, spath, query, cfg)
}

// Link links shared files to the wiki page.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/link-shared-files-to-wiki/
func (s *WikiSharedFileService) Link(ctx context.Context, wikiID int, sharedFileIDs []int, opts ...RequestOption) ([]*SharedFile, error) {
	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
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

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "sharedFiles")
	return s.base.link(ctx, spath, form, sharedFileIDs, cfg)
}

// Unlink removes a shared file link from the wiki page.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-link-to-shared-file-from-wiki/
func (s *WikiSharedFileService) Unlink(ctx context.Context, wikiID, sharedFileID int, opts ...RequestOption) (*SharedFile, error) {
	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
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

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "sharedFiles", strconv.Itoa(sharedFileID))
	return s.base.unlink(ctx, spath, form, cfg)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiSharedFileService(method *client.Method) *WikiSharedFileService {
	return &WikiSharedFileService{
		base: newSharedFileService(method),
	}
}

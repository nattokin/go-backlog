package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/wiki"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  Wiki models
// ──────────────────────────────────────────────────────────────

// Wiki represents a wiki page in a project.
type Wiki struct {
	ID          int
	ProjectID   int
	Name        string
	Content     string
	Tags        []*Tag
	Attachments []*Attachment
	SharedFiles []*SharedFile
	Stars       []*Star
	CreatedUser *User
	Created     Timestamp
	UpdatedUser *User
	Updated     Timestamp
}

// ──────────────────────────────────────────────────────────────
//  WikiService
// ──────────────────────────────────────────────────────────────

// WikiService handles communication with the wiki-related methods of the Backlog API.
type WikiService struct {
	base *wiki.Service

	// Attachment provides access to wiki attachment-related API endpoints.
	Attachment *WikiAttachmentService
	// History provides access to wiki history-related API endpoints.
	History *WikiHistoryService
	// SharedFile provides access to wiki shared file-related API endpoints.
	SharedFile *WikiSharedFileService
	// Star provides access to wiki star-related API endpoints.
	Star *WikiStarService

	// Option provides the options accepted by [WikiService] methods.
	Option *WikiOptionService
}

// List returns a list of all wiki pages in the project.
//
// This method supports options returned by methods in [WikiOptionService],
// such as:
//   - [WikiOptionService.WithKeyword]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-list
func (s *WikiService) List(ctx context.Context, projectIDOrKey string, opts ...RequestOption) ([]*Wiki, error) {
	v, err := s.base.List(ctx, projectIDOrKey, toInnerOptions(opts)...)
	return wikisFromModel(v), convertError(err)
}

// Count returns the number of wiki pages in the project.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/count-wiki-page
func (s *WikiService) Count(ctx context.Context, projectIDOrKey string) (int, error) {
	v, err := s.base.Count(ctx, projectIDOrKey)
	return v, convertError(err)
}

// Tags returns a list of tags used in the project's wiki pages.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-tag-list
func (s *WikiService) Tags(ctx context.Context, projectIDOrKey string) ([]*Tag, error) {
	v, err := s.base.Tags(ctx, projectIDOrKey)
	return tagsFromModel(v), convertError(err)
}

// One returns a wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page
func (s *WikiService) One(ctx context.Context, wikiID int) (*Wiki, error) {
	v, err := s.base.One(ctx, wikiID)
	return wikiFromModel(v), convertError(err)
}

// Create creates a new wiki page.
//
// This method supports options returned by methods in [WikiOptionService],
// such as:
//   - [WikiOptionService.WithMailNotify]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-wiki-page
func (s *WikiService) Create(ctx context.Context, projectID int, name, content string, opts ...RequestOption) (*Wiki, error) {
	v, err := s.base.Create(ctx, projectID, name, content, toInnerOptions(opts)...)
	return wikiFromModel(v), convertError(err)
}

// Update updates a wiki page.
//
// This method supports options returned by methods in [WikiOptionService],
// such as:
//   - [WikiOptionService.WithContent]
//   - [WikiOptionService.WithMailNotify]
//   - [WikiOptionService.WithName]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-wiki-page
func (s *WikiService) Update(ctx context.Context, wikiID int, option RequestOption, opts ...RequestOption) (*Wiki, error) {
	v, err := s.base.Update(ctx, wikiID, toInnerOption(option), toInnerOptions(opts)...)
	return wikiFromModel(v), convertError(err)
}

// Delete deletes a wiki page.
//
// This method supports options returned by methods in [WikiOptionService],
// such as:
//   - [WikiOptionService.WithMailNotify]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-wiki-page
func (s *WikiService) Delete(ctx context.Context, wikiID int, opts ...RequestOption) (*Wiki, error) {
	v, err := s.base.Delete(ctx, wikiID, toInnerOptions(opts)...)
	return wikiFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  WikiOptionService
// ──────────────────────────────────────────────────────────────

// WikiOptionService provides a domain-specific set of option builders
// for operations within the WikiService.
type WikiOptionService struct {
	base *option.OptionService
}

// WithKeyword filters wiki pages by keyword.
func (s *WikiOptionService) WithKeyword(keyword string) RequestOption {
	return &requestOption{opt: s.base.WithKeyword(keyword)}
}

// WithContent sets the content of a wiki page.
func (s *WikiOptionService) WithContent(content string) RequestOption {
	return &requestOption{opt: s.base.WithContent(content)}
}

// WithMailNotify sets whether to send a mail notification.
func (s *WikiOptionService) WithMailNotify(enabled bool) RequestOption {
	return &requestOption{opt: s.base.WithMailNotify(enabled)}
}

// WithName sets the name of a wiki page.
func (s *WikiOptionService) WithName(name string) RequestOption {
	return &requestOption{opt: s.base.WithName(name)}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiService(method *client.Method, option *option.OptionService) *WikiService {
	return &WikiService{
		base:       wiki.NewService(method),
		Attachment: newWikiAttachmentService(method),
		History:    newWikiHistoryService(method, option),
		Option:     newWikiOptionService(option),
		SharedFile: newWikiSharedFileService(method),
		Star:       newWikiStarService(method, option),
	}
}

func newWikiOptionService(option *option.OptionService) *WikiOptionService {
	return &WikiOptionService{
		base: option,
	}
}

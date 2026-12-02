package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/wiki"
	"github.com/nattokin/go-backlog/internal/model"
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

// WikiHistory represents a version history entry for a wiki page.
type WikiHistory struct {
	PageID      int
	Version     int
	Name        string
	Content     string
	CreatedUser *User
	Created     Timestamp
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
//  WikiAttachmentService
// ──────────────────────────────────────────────────────────────

// WikiAttachmentService handles communication with the wiki attachment-related methods of the Backlog API.
type WikiAttachmentService struct {
	base *wiki.AttachmentService
}

// Attach attaches files uploaded to the space to the specified wiki.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/attach-file-to-wiki
func (s *WikiAttachmentService) Attach(ctx context.Context, wikiID int, attachmentIDs []int) ([]*Attachment, error) {
	v, err := s.base.Attach(ctx, wikiID, attachmentIDs)
	return attachmentsFromModel(v), convertError(err)
}

// List returns a list of files attached to the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-wiki-attachments
func (s *WikiAttachmentService) List(ctx context.Context, wikiID int) ([]*Attachment, error) {
	v, err := s.base.List(ctx, wikiID)
	return attachmentsFromModel(v), convertError(err)
}

// Delete deletes a file attached to the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-wiki-attachment
func (s *WikiAttachmentService) Delete(ctx context.Context, wikiID, attachmentID int) (*Attachment, error) {
	v, err := s.base.Delete(ctx, wikiID, attachmentID)
	return attachmentFromModel(v), convertError(err)
}

// Download downloads a file attached to the wiki page.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-attachment
func (s *WikiAttachmentService) Download(ctx context.Context, wikiID, attachmentID int) (*FileData, error) {
	v, err := s.base.Download(ctx, wikiID, attachmentID)
	return fileDataFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  WikiHistoryService
// ──────────────────────────────────────────────────────────────

// WikiHistoryService handles communication with the wiki history-related methods of the Backlog API.
type WikiHistoryService struct {
	base *wiki.HistoryService

	// Option provides the options accepted by [WikiHistoryService] methods.
	Option *WikiHistoryOptionService
}

// List returns the version history of a wiki page.
//
// This method supports options returned by methods in [WikiHistoryOptionService],
// such as:
//   - [WikiHistoryOptionService.WithCount]
//   - [WikiHistoryOptionService.WithMaxID]
//   - [WikiHistoryOptionService.WithMinID]
//   - [WikiHistoryOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-history/
func (s *WikiHistoryService) List(ctx context.Context, wikiID int, opts ...RequestOption) ([]*WikiHistory, error) {
	v, err := s.base.List(ctx, wikiID, toInnerOptions(opts)...)
	return wikiHistoriesFromModel(v), convertError(err)
}

// WikiHistoryOptionService provides a domain-specific set of option builders
// for operations within the WikiHistoryService.
type WikiHistoryOptionService struct {
	base *option.OptionService
}

// WithCount sets the number of history entries to retrieve (1-100).
func (s *WikiHistoryOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithCount(count)}
}

// WithMaxID sets the maximum ID to filter results.
func (s *WikiHistoryOptionService) WithMaxID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMaxID(id)}
}

// WithMinID sets the minimum ID to filter results.
func (s *WikiHistoryOptionService) WithMinID(id int) RequestOption {
	return &requestOption{opt: s.base.WithMinID(id)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *WikiHistoryOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
}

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
//  WikiStarService
// ──────────────────────────────────────────────────────────────

// WikiStarService handles communication with the wiki star-related methods of the Backlog API.
type WikiStarService struct {
	base *wiki.StarService
	star *StarService
}

// List returns a list of stars on the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-star
func (s *WikiStarService) List(ctx context.Context, wikiID int) ([]*Star, error) {
	v, err := s.base.List(ctx, wikiID)
	return starsFromModel(v), convertError(err)
}

// Add adds a star to the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star
func (s *WikiStarService) Add(ctx context.Context, wikiID int) error {
	return s.star.Add(ctx, s.star.Option.WithWikiID(wikiID))
}

// Remove removes a star by its ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star
func (s *WikiStarService) Remove(ctx context.Context, starID int) error {
	return s.star.Remove(ctx, starID)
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

func newWikiAttachmentService(method *client.Method) *WikiAttachmentService {
	return &WikiAttachmentService{
		base: wiki.NewAttachmentService(method),
	}
}

func newWikiHistoryService(method *client.Method, option *option.OptionService) *WikiHistoryService {
	return &WikiHistoryService{
		base:   wiki.NewHistoryService(method),
		Option: newWikiHistoryOptionService(option),
	}
}

func newWikiHistoryOptionService(option *option.OptionService) *WikiHistoryOptionService {
	return &WikiHistoryOptionService{
		base: option,
	}
}

func newWikiSharedFileService(method *client.Method) *WikiSharedFileService {
	return &WikiSharedFileService{
		base: wiki.NewSharedFileService(method),
	}
}

func newWikiStarService(method *client.Method, option *option.OptionService) *WikiStarService {
	return &WikiStarService{
		base: wiki.NewStarService(method),
		star: newStarService(method, option),
	}
}

func newWikiOptionService(option *option.OptionService) *WikiOptionService {
	return &WikiOptionService{
		base: option,
	}
}

// ──────────────────────────────────────────────────────────────
//  Helpers
// ──────────────────────────────────────────────────────────────

func wikiFromModel(m *model.Wiki) *Wiki {
	if m == nil {
		return nil
	}
	tags := make([]*Tag, len(m.Tags))
	for i, v := range m.Tags {
		tags[i] = tagFromModel(v)
	}
	attachments := make([]*Attachment, len(m.Attachments))
	for i, v := range m.Attachments {
		attachments[i] = attachmentFromModel(v)
	}
	sharedFiles := make([]*SharedFile, len(m.SharedFiles))
	for i, v := range m.SharedFiles {
		sharedFiles[i] = sharedFileFromModel(v)
	}
	stars := make([]*Star, len(m.Stars))
	for i, v := range m.Stars {
		stars[i] = starFromModel(v)
	}
	return &Wiki{
		ID:          m.ID,
		ProjectID:   m.ProjectID,
		Name:        m.Name,
		Content:     m.Content,
		Tags:        tags,
		Attachments: attachments,
		SharedFiles: sharedFiles,
		Stars:       stars,
		CreatedUser: userFromModel(m.CreatedUser),
		Created:     Timestamp{m.Created},
		UpdatedUser: userFromModel(m.UpdatedUser),
		Updated:     Timestamp{m.Updated},
	}
}

func wikisFromModel(ms []*model.Wiki) []*Wiki {
	result := make([]*Wiki, len(ms))
	for i, v := range ms {
		result[i] = wikiFromModel(v)
	}
	return result
}

func wikiHistoryFromModel(m *model.WikiHistory) *WikiHistory {
	if m == nil {
		return nil
	}
	return &WikiHistory{
		PageID:      m.PageID,
		Version:     m.Version,
		Name:        m.Name,
		Content:     m.Content,
		CreatedUser: userFromModel(m.CreatedUser),
		Created:     Timestamp{m.Created},
	}
}

func wikiHistoriesFromModel(ms []*model.WikiHistory) []*WikiHistory {
	result := make([]*WikiHistory, len(ms))
	for i, v := range ms {
		result[i] = wikiHistoryFromModel(v)
	}
	return result
}

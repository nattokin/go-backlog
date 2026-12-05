package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/wiki"
)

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
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiAttachmentService(method *client.Method) *WikiAttachmentService {
	return &WikiAttachmentService{
		base: wiki.NewAttachmentService(method),
	}
}

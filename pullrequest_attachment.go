package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/pullrequest"
)

// ──────────────────────────────────────────────────────────────
//  PullRequestAttachmentService
// ──────────────────────────────────────────────────────────────

// PullRequestAttachmentService handles communication with the pull request attachment-related methods of the Backlog API.
type PullRequestAttachmentService struct {
	base *pullrequest.AttachmentService
}

// List returns a list of all attachments in the pull request.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-pull-request-attachment
func (s *PullRequestAttachmentService) List(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int) ([]*Attachment, error) {
	v, err := s.base.List(ctx, projectIDOrKey, repositoryIDOrName, prNumber)
	return attachmentsFromModel(v), convertError(err)
}

// Delete deletes a file attached to the pull request.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-pull-request-attachments
func (s *PullRequestAttachmentService) Delete(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, attachmentID int) (*Attachment, error) {
	v, err := s.base.Delete(ctx, projectIDOrKey, repositoryIDOrName, prNumber, attachmentID)
	return attachmentFromModel(v), convertError(err)
}

// Download downloads a file attached to the pull request.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/download-pull-request-attachment
func (s *PullRequestAttachmentService) Download(ctx context.Context, projectIDOrKey string, repositoryIDOrName string, prNumber int, attachmentID int) (*FileData, error) {
	v, err := s.base.Download(ctx, projectIDOrKey, repositoryIDOrName, prNumber, attachmentID)
	return fileDataFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newPullRequestAttachmentService(method *client.Method) *PullRequestAttachmentService {
	return &PullRequestAttachmentService{
		base: pullrequest.NewAttachmentService(method),
	}
}

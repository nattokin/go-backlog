package backlog

import (
	"context"
	"io"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/space"
)

// ──────────────────────────────────────────────────────────────
//  SpaceAttachmentService
// ──────────────────────────────────────────────────────────────

// SpaceAttachmentService handles communication with the space attachment-related methods of the Backlog API.
type SpaceAttachmentService struct {
	base *space.AttachmentService
}

// Upload uploads any file to the space.
//
// The file name must not be empty.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/post-attachment-file
func (s *SpaceAttachmentService) Upload(ctx context.Context, fileName string, r io.Reader) (*Attachment, error) {
	v, err := s.base.Upload(ctx, fileName, r)
	return attachmentFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newSpaceAttachmentService(method *client.Method) *SpaceAttachmentService {
	return &SpaceAttachmentService{
		base: space.NewAttachmentService(method),
	}
}

package backlog

import (
	"context"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
)

// attachmentService holds HTTP logic shared by the attachment services of
// issues, pull requests and wikis. It is spath-agnostic: callers supply the
// full sub-path and are responsible for validation and path construction.
type attachmentService struct {
	method *client.Method
}

// List returns the attachments at spath.
func (s *attachmentService) List(ctx context.Context, spath string) ([]*model.Attachment, error) {
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return nil, err
	}

	v := []*model.Attachment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}

	return v, nil
}

// Delete deletes the attachment at spath and returns it.
func (s *attachmentService) Delete(ctx context.Context, spath string) (*model.Attachment, error) {
	resp, err := s.method.Delete(ctx, spath, nil)
	if err != nil {
		return nil, err
	}

	v := &model.Attachment{}
	if err := client.DecodeResponse(resp, v); err != nil {
		return nil, err
	}

	return v, nil
}

// Download streams the attachment at spath.
// The caller is responsible for closing FileData.Body after use.
func (s *attachmentService) Download(ctx context.Context, spath string) (*model.FileData, error) {
	resp, err := s.method.Download(ctx, spath, nil)
	if err != nil {
		return nil, err
	}

	return client.DownloadResponse(resp)
}

// newAttachmentService returns a *attachmentService that sends requests through method.
func newAttachmentService(method *client.Method) *attachmentService {
	return &attachmentService{method: method}
}

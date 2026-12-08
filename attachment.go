package backlog

import (
	"context"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// attachmentService holds the requests shared by [IssueAttachmentService],
// [PullRequestAttachmentService] and [WikiAttachmentService].
type attachmentService struct {
	method *client.Method
}

// list returns the attachments at spath.
func (s *attachmentService) list(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) ([]*Attachment, error) {
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Attachment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return attachmentsFromModel(v), nil
}

// delete deletes the attachment at spath and returns it.
func (s *attachmentService) delete(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*Attachment, error) {
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Attachment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return attachmentFromModel(&v), nil
}

// download streams the attachment at spath.
// The caller is responsible for closing FileData.Body after use.
func (s *attachmentService) download(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*FileData, error) {
	resp, err := s.method.Download(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v, err := client.DownloadResponse(resp)
	if err != nil {
		return nil, convertError(err)
	}

	return fileDataFromModel(v), nil
}

// newAttachmentService returns a *attachmentService that sends requests through method.
func newAttachmentService(method *client.Method) *attachmentService {
	return &attachmentService{method: method}
}

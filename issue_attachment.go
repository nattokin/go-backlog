package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// IssueAttachmentService handles communication with the issue attachment-related methods of the Backlog API.
type IssueAttachmentService struct {
	base *attachmentService
}

// List returns a list of all attachments in the issue.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-issue-attachments/
func (s *IssueAttachmentService) List(ctx context.Context, issueIDOrKey string, opts ...RequestOption) ([]*Attachment, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "attachments")
	return s.base.list(ctx, spath, query, cfg)
}

// Delete deletes a file attached to the issue.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/delete-issue-attachment/
func (s *IssueAttachmentService) Delete(ctx context.Context, issueIDOrKey string, attachmentID int, opts ...RequestOption) (*Attachment, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.AttachmentID(attachmentID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "attachments", strconv.Itoa(attachmentID))
	return s.base.delete(ctx, spath, form, cfg)
}

// Download downloads a file attached to the issue.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-issue-attachment/
func (s *IssueAttachmentService) Download(ctx context.Context, issueIDOrKey string, attachmentID int, opts ...RequestOption) (*FileData, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.AttachmentID(attachmentID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "attachments", strconv.Itoa(attachmentID))
	return s.base.download(ctx, spath, query, cfg)
}

func newIssueAttachmentService(method *client.Method) *IssueAttachmentService {
	return &IssueAttachmentService{
		base: newAttachmentService(method),
	}
}

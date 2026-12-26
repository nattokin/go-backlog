package backlog

import (
	"context"
	"io"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  SpaceAttachmentService
// ──────────────────────────────────────────────────────────────

// SpaceAttachmentService handles communication with the space attachment-related methods of the Backlog API.
type SpaceAttachmentService struct {
	method *client.Method
}

// Upload uploads any file to the space.
//
// To attach the file, pass the ID of the returned [Attachment] to the
// WithAttachmentIDs option of an issue, a pull request or a comment on either,
// or to [WikiAttachmentService.Attach]. If attaching the file fails, the
// uploaded file is deleted an hour later.
//
// fileName must not be empty and r must not be nil.
//
// The content of r is streamed while it is read, so the whole file is not held
// in memory, and r is no longer read once Upload returns. An error returned by
// r is returned after part of the request may already have been sent, and may
// be wrapped by the Doer (for example in a *url.Error by *http.Client), so check
// it with errors.Is or errors.As. A Doer set with [WithDoer] must read the
// request body to the end: Upload fails when the body is not fully sent. A
// streamed body cannot be resent, so the upload fails on a 307 or 308 redirect
// if that Doer follows redirects.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/post-attachment-file/
func (s *SpaceAttachmentService) Upload(ctx context.Context, fileName string, r io.Reader, opts ...RequestOption) (*Attachment, error) {
	var ves validation.Errors
	if ve := validation.NonEmptyString("fileName", fileName); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.NonNilReader("r", r); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Upload(ctx, "space/attachment", fileName, r, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Attachment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return attachmentFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newSpaceAttachmentService(method *client.Method) *SpaceAttachmentService {
	return &SpaceAttachmentService{
		method: method,
	}
}

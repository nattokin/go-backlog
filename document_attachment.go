package backlog

import (
	"context"
	"io"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  DocumentAttachmentService
// ──────────────────────────────────────────────────────────────

// DocumentAttachmentService handles communication with the document attachment-related methods of the Backlog API.
//
// The API has no endpoint that lists the attachments of a document; they are
// in [Document.Attachments] returned by [DocumentService.One].
type DocumentAttachmentService struct {
	method *client.Method
	base   *attachmentService
}

// Add attaches a file to a document. The file is read from r and sent with
// fileName. Unlike wiki and issue attachments, the file does not need to be
// uploaded with [SpaceAttachmentService.Upload] beforehand.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-document-attachment/
func (s *DocumentAttachmentService) Add(ctx context.Context, documentID string, fileName string, r io.Reader, opts ...RequestOption) (*Attachment, error) {
	var ves validation.Errors
	if ve := validation.DocumentID(documentID); ve != nil {
		ves = append(ves, ve)
	}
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

	spath := client.PathJoin("documents", documentID, "attachments")
	resp, err := s.method.Upload(ctx, spath, fileName, r, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Attachment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return attachmentFromModel(&v), nil
}

// Download downloads a file attached to a document.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-document-attachments/
func (s *DocumentAttachmentService) Download(ctx context.Context, documentID string, attachmentID int, opts ...RequestOption) (*FileData, error) {
	var ves validation.Errors
	if ve := validation.DocumentID(documentID); ve != nil {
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

	spath := client.PathJoin("documents", documentID, "attachments", strconv.Itoa(attachmentID))
	return s.base.download(ctx, spath, query, cfg)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newDocumentAttachmentService(method *client.Method) *DocumentAttachmentService {
	return &DocumentAttachmentService{
		method: method,
		base:   newAttachmentService(method),
	}
}

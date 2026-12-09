package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  WikiAttachmentService
// ──────────────────────────────────────────────────────────────

// WikiAttachmentService handles communication with the wiki attachment-related methods of the Backlog API.
type WikiAttachmentService struct {
	base   *attachmentService
	method *client.Method
}

// Attach attaches files uploaded to the space to the specified wiki.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/attach-file-to-wiki/
func (s *WikiAttachmentService) Attach(ctx context.Context, wikiID int, attachmentIDs []int, opts ...RequestOption) ([]*Attachment, error) {
	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.NonEmptyInts("attachmentIDs", attachmentIDs); ve != nil {
		ves = append(ves, ve)
	} else {
		for _, id := range attachmentIDs {
			if ve := validation.AttachmentID(id); ve != nil {
				ves = append(ves, ve)
				break
			}
		}
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "attachments")
	for _, id := range attachmentIDs {
		form.Add(option.ParamAttachmentIDs.Value(), strconv.Itoa(id))
	}

	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Attachment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return attachmentsFromModel(v), nil
}

// List returns a list of files attached to the wiki page.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-wiki-attachments/
func (s *WikiAttachmentService) List(ctx context.Context, wikiID int, opts ...RequestOption) ([]*Attachment, error) {
	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "attachments")
	return s.base.list(ctx, spath, query, cfg)
}

// Delete deletes a file attached to the wiki page.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-wiki-attachment/
func (s *WikiAttachmentService) Delete(ctx context.Context, wikiID, attachmentID int, opts ...RequestOption) (*Attachment, error) {
	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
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

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "attachments", strconv.Itoa(attachmentID))
	return s.base.delete(ctx, spath, form, cfg)
}

// Download downloads a file attached to the wiki page.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-attachment/
func (s *WikiAttachmentService) Download(ctx context.Context, wikiID, attachmentID int, opts ...RequestOption) (*FileData, error) {
	var ves validation.Errors
	if ve := validation.WikiID(wikiID); ve != nil {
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

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "attachments", strconv.Itoa(attachmentID))
	return s.base.download(ctx, spath, query, cfg)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newWikiAttachmentService(method *client.Method) *WikiAttachmentService {
	return &WikiAttachmentService{
		base:   newAttachmentService(method),
		method: method,
	}
}

package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/validate"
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/attach-file-to-wiki
func (s *WikiAttachmentService) Attach(ctx context.Context, wikiID int, attachmentIDs []int) ([]*Attachment, error) {
	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if len(attachmentIDs) == 0 {
		ves = append(ves, validation.NewError("attachmentIDs", "attachmentIDs must not be empty"))
	} else {
		for _, id := range attachmentIDs {
			if ve := validate.ValidateAttachmentID(id); ve != nil {
				ves = append(ves, ve)
				break
			}
		}
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "attachments")
	form := url.Values{}
	for _, id := range attachmentIDs {
		form.Add("attachmentId[]", strconv.Itoa(id))
	}

	resp, err := s.method.Post(ctx, spath, form)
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-wiki-attachments
func (s *WikiAttachmentService) List(ctx context.Context, wikiID int) ([]*Attachment, error) {
	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "attachments")
	v, err := s.base.List(ctx, spath)
	return attachmentsFromModel(v), convertError(err)
}

// Delete deletes a file attached to the wiki page.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-wiki-attachment
func (s *WikiAttachmentService) Delete(ctx context.Context, wikiID, attachmentID int) (*Attachment, error) {
	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateAttachmentID(attachmentID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "attachments", strconv.Itoa(attachmentID))
	v, err := s.base.Delete(ctx, spath)
	return attachmentFromModel(v), convertError(err)
}

// Download downloads a file attached to the wiki page.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-wiki-page-attachment
func (s *WikiAttachmentService) Download(ctx context.Context, wikiID, attachmentID int) (*FileData, error) {
	var ves validation.Errors
	if ve := validate.ValidateWikiID(wikiID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateAttachmentID(attachmentID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("wikis", strconv.Itoa(wikiID), "attachments", strconv.Itoa(attachmentID))
	v, err := s.base.Download(ctx, spath)
	return fileDataFromModel(v), convertError(err)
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

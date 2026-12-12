package backlog

import (
	"context"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  DocumentTagService
// ──────────────────────────────────────────────────────────────

// DocumentTagService handles communication with the document tag-related methods of the Backlog API.
type DocumentTagService struct {
	method *client.Method
}

// Add adds tags to a document by name.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-document-tag/
func (s *DocumentTagService) Add(ctx context.Context, documentID string, tagNames []string, opts ...RequestOption) ([]*Tag, error) {
	var ves validation.Errors
	if ve := validation.DocumentID(documentID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.NonEmptyStrings("tagNames", tagNames); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	for _, name := range tagNames {
		form.Add("tagNames[]", name)
	}
	spath := client.PathJoin("documents", documentID, "tags")
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Tag{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return tagsFromModel(v), nil
}

// Remove removes tags from a document by name.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-document-tag/
func (s *DocumentTagService) Remove(ctx context.Context, documentID string, tagNames []string, opts ...RequestOption) error {
	var ves validation.Errors
	if ve := validation.DocumentID(documentID); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.NonEmptyStrings("tagNames", tagNames); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return convertError(err)
	}

	for _, name := range tagNames {
		form.Add("tagNames[]", name)
	}
	spath := client.PathJoin("documents", documentID, "tags")
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return convertError(err)
	}
	client.DiscardResponse(resp)

	return nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newDocumentTagService(method *client.Method) *DocumentTagService {
	return &DocumentTagService{
		method: method,
	}
}

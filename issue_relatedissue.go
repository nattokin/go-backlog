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
//  RelatedIssue models
// ──────────────────────────────────────────────────────────────

// RelatedIssue represents an issue related to another issue.
// It has the fields of [Issue] and the type of the relation.
type RelatedIssue struct {
	Issue

	// Type is the type of the relation. At present it is always
	// [IssueRelationTypeRelates].
	Type IssueRelationType `json:"type"`
}

// MarshalJSON encodes the issue and the type of the relation in the format
// of the Backlog API. A time without a value, and ParentIssueID when it is 0,
// are null.
func (i RelatedIssue) MarshalJSON() ([]byte, error) {
	return marshalModel(i, "parentIssueId")
}

// ──────────────────────────────────────────────────────────────
//  IssueRelatedIssueService
// ──────────────────────────────────────────────────────────────

// IssueRelatedIssueService handles communication with the related issue-related methods of the Backlog API.
type IssueRelatedIssueService struct {
	method *client.Method
}

// List returns the issues related to the issue.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-related-issues/
func (s *IssueRelatedIssueService) List(ctx context.Context, issueIDOrKey string, opts ...RequestOption) ([]*RelatedIssue, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "relatedIssues")
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.RelatedIssue{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return relatedIssuesFromModel(v), nil
}

// Add relates the issue identified by targetIssueID to the issue.
// The target issue must be one you can view, and an issue can have up to 50
// related issues. Relating issues that are already related, or an issue to
// itself, is not an error.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-related-issue/
func (s *IssueRelatedIssueService) Add(ctx context.Context, issueIDOrKey string, targetIssueID int, opts ...RequestOption) (*RelatedIssue, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.PositiveInt("targetIssueID", targetIssueID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	form.Set("targetIssueId", strconv.Itoa(targetIssueID))
	spath := client.PathJoin("issues", issueIDOrKey, "relatedIssues")
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.RelatedIssue{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return relatedIssueFromModel(&v), nil
}

// Remove removes the relation between the issue and the related issue
// identified by relatedIssueID. Neither issue is deleted.
// It returns an error if the issues are not related.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-related-issue/
func (s *IssueRelatedIssueService) Remove(ctx context.Context, issueIDOrKey string, relatedIssueID int, opts ...RequestOption) (*RelatedIssue, error) {
	var ves validation.Errors
	if ve := validation.IssueIDOrKey(issueIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.PositiveInt("relatedIssueID", relatedIssueID); ve != nil {
		ves = append(ves, ve)
	}
	form := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(form, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("issues", issueIDOrKey, "relatedIssues", strconv.Itoa(relatedIssueID))
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.RelatedIssue{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return relatedIssueFromModel(&v), nil
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newIssueRelatedIssueService(method *client.Method) *IssueRelatedIssueService {
	return &IssueRelatedIssueService{
		method: method,
	}
}

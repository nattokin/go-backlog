// Package star implements the Backlog Star API service.
package star

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// Service handles star-related Backlog API calls.
type Service struct {
	method *client.Method
}

// Add adds a star to a resource (issue, comment, wiki page, pull request, or pull request comment).
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/add-star
func (s *Service) Add(ctx context.Context, opt *option.APIParamOption) error {
	form := url.Values{}
	validTypes := []option.APIParamOptionType{
		option.ParamIssueID,
		option.ParamCommentID,
		option.ParamWikiID,
		option.ParamPullRequestID,
		option.ParamPullRequestCommentID,
	}
	if err := option.ApplyOptions(form, validTypes, opt); err != nil {
		return err
	}

	if _, err := s.method.Post(ctx, "stars", form); err != nil {
		return err
	}

	return nil
}

// Remove removes a star by its ID.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/remove-star
func (s *Service) Remove(ctx context.Context, starID int) error {
	var ves validation.Errors
	if ve := validate.ValidateStarID(starID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return ves
	}

	spath := client.PathJoin("stars", strconv.Itoa(starID))
	if _, err := s.method.Delete(ctx, spath, nil); err != nil {
		return err
	}

	return nil
}

// NewService returns a *Service that sends requests through method.
func NewService(method *client.Method) *Service {
	return &Service{method: method}
}

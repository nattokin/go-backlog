package backlog

import (
	"context"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// commentListValidTypes are the option types accepted by comment list endpoints.
var commentListValidTypes = []option.ParamType{
	option.ParamMinID,
	option.ParamMaxID,
	option.ParamCount,
	option.ParamOrder,
}

// commentService holds the requests shared by [IssueCommentService] and
// [PullRequestCommentService].
type commentService struct {
	method *client.Method
}

// list returns the comments at spath, requested with query.
func (s *commentService) list(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) ([]*Comment, error) {
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return commentsFromModel(v), nil
}

// add posts form to spath and returns the added comment.
func (s *commentService) add(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*Comment, error) {
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return commentFromModel(&v), nil
}

// count returns the number of comments at spath.
func (s *commentService) count(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (int, error) {
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return 0, convertError(err)
	}

	v, err := client.DecodeCount(resp)
	return v, convertError(err)
}

// one returns the comment at spath.
func (s *commentService) one(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*Comment, error) {
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return commentFromModel(&v), nil
}

// update patches the comment at spath with form and returns the updated comment.
func (s *commentService) update(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*Comment, error) {
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return commentFromModel(&v), nil
}

// newCommentService returns a *commentService that sends requests through method.
func newCommentService(method *client.Method) *commentService {
	return &commentService{method: method}
}

package backlog

import (
	"context"
	"net/url"
	"slices"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// commentFilterValidTypes are the option types accepted by the iterators over comments.
var commentFilterValidTypes = []option.ParamType{
	option.ParamMinID,
	option.ParamMaxID,
	option.ParamOrder,
}

// commentListValidTypes are the option types accepted by comment list endpoints.
var commentListValidTypes = slices.Concat(commentFilterValidTypes,
	[]option.ParamType{
		option.ParamCount,
	})

// commentService holds the requests shared by [IssueCommentService] and
// [PullRequestCommentService]. It returns the internal model, which each
// service converts into its own type.
type commentService struct {
	method *client.Method
}

// list returns the comments at spath, requested with query.
func (s *commentService) list(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) ([]*model.Comment, error) {
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return v, nil
}

// add posts form to spath and returns the added comment.
func (s *commentService) add(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*model.Comment, error) {
	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return &v, nil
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
func (s *commentService) one(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) (*model.Comment, error) {
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return &v, nil
}

// update patches the comment at spath with form and returns the updated comment.
func (s *commentService) update(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*model.Comment, error) {
	resp, err := s.method.Patch(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return &v, nil
}

// newCommentService returns a *commentService that sends requests through method.
func newCommentService(method *client.Method) *commentService {
	return &commentService{method: method}
}

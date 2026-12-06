package backlog

import (
	"context"
	"net/url"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validation"
)

// commentListValidTypes are the option types accepted by comment list endpoints.
var commentListValidTypes = []option.APIParamOptionType{
	option.ParamMinID,
	option.ParamMaxID,
	option.ParamCount,
	option.ParamOrder,
}

// commentService holds HTTP logic shared by the comment services of issues
// and pull requests. It is spath-agnostic: callers supply the full sub-path
// and are responsible for validation and path construction.
type commentService struct {
	method *client.Method
}

// ApplyListOptions validates and applies opts to query for List.
func (s *commentService) ApplyListOptions(query url.Values, opts ...*option.APIParamOption) error {
	return option.ApplyOptions(query, commentListValidTypes, opts...)
}

// FetchList executes the GET request for comment listing.
func (s *commentService) FetchList(ctx context.Context, spath string, query url.Values) ([]*model.Comment, error) {
	resp, err := s.method.Get(ctx, spath, query)
	if err != nil {
		return nil, err
	}

	v := []*model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}

	return v, nil
}

// ApplyAddOptions validates content + opts against validTypes and applies them to form for Add.
// Callers supply validTypes because the accepted parameters differ per comment endpoint.
// validTypes must not contain the content key: an option for it is rejected
// instead of overriding the content argument.
func (s *commentService) ApplyAddOptions(form url.Values, validTypes []option.APIParamOptionType, content string, opts ...*option.APIParamOption) error {
	optSvc := &option.OptionService{}
	fixed := []*option.APIParamOption{optSvc.WithContent(content)}
	return option.ApplyOptionsWithFixed(form, validTypes, fixed, opts...)
}

// FetchAdd executes the POST request for adding a comment.
func (s *commentService) FetchAdd(ctx context.Context, spath string, form url.Values) (*model.Comment, error) {
	resp, err := s.method.Post(ctx, spath, form)
	if err != nil {
		return nil, err
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}

	return &v, nil
}

// Count returns the number of comments at spath.
func (s *commentService) Count(ctx context.Context, spath string) (int, error) {
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return 0, err
	}

	v := map[string]int{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return 0, err
	}

	return v["count"], nil
}

// One returns the comment at spath.
func (s *commentService) One(ctx context.Context, spath string) (*model.Comment, error) {
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return nil, err
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}

	return &v, nil
}

// ApplyUpdateOptions validates content and writes it into form.
// Returns a *ValidationError if content is invalid, nil otherwise.
func (s *commentService) ApplyUpdateOptions(form url.Values, content string) *validation.Error {
	opt := (&option.OptionService{}).WithContent(content)
	if ve := opt.Check(); ve != nil {
		return ve
	}
	opt.Set(form)
	return nil
}

// FetchUpdate executes the PATCH request for updating a comment.
func (s *commentService) FetchUpdate(ctx context.Context, spath string, form url.Values) (*model.Comment, error) {
	resp, err := s.method.Patch(ctx, spath, form)
	if err != nil {
		return nil, err
	}

	v := model.Comment{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}

	return &v, nil
}

// newCommentService returns a *commentService that sends requests through method.
func newCommentService(method *client.Method) *commentService {
	return &commentService{method: method}
}

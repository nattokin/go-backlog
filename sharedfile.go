package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// sharedFileService holds the requests shared by [IssueSharedFileService] and
// [WikiSharedFileService].
type sharedFileService struct {
	method *client.Method
}

// list returns the shared files linked at spath.
func (s *sharedFileService) list(ctx context.Context, spath string, query url.Values, cfg option.CallConfig) ([]*SharedFile, error) {
	resp, err := s.method.Get(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.SharedFile{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return sharedFilesFromModel(v), nil
}

// link links the shared files identified by sharedFileIDs at spath, adding
// them to form, and returns the linked files.
func (s *sharedFileService) link(ctx context.Context, spath string, form url.Values, sharedFileIDs []int, cfg option.CallConfig) ([]*SharedFile, error) {
	for _, id := range sharedFileIDs {
		form.Add("fileId[]", strconv.Itoa(id))
	}

	resp, err := s.method.Post(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := []*model.SharedFile{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return sharedFilesFromModel(v), nil
}

// unlink removes the shared file link at spath and returns the unlinked file.
func (s *sharedFileService) unlink(ctx context.Context, spath string, form url.Values, cfg option.CallConfig) (*SharedFile, error) {
	resp, err := s.method.Delete(ctx, spath, form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.SharedFile{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return sharedFileFromModel(&v), nil
}

// newSharedFileService returns a *sharedFileService that sends requests through method.
func newSharedFileService(method *client.Method) *sharedFileService {
	return &sharedFileService{method: method}
}

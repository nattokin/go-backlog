package backlog

import (
	"context"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
)

// sharedFileService holds HTTP logic shared by the shared file services of
// issues and wikis. It is spath-agnostic: callers supply the full sub-path and
// are responsible for validation and path construction.
type sharedFileService struct {
	method *client.Method
}

// List returns the shared files linked at spath.
func (s *sharedFileService) List(ctx context.Context, spath string) ([]*model.SharedFile, error) {
	resp, err := s.method.Get(ctx, spath, nil)
	if err != nil {
		return nil, err
	}

	v := []*model.SharedFile{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}

	return v, nil
}

// Link links the shared files identified by sharedFileIDs at spath and returns
// the linked files.
func (s *sharedFileService) Link(ctx context.Context, spath string, sharedFileIDs []int) ([]*model.SharedFile, error) {
	form := url.Values{}
	for _, id := range sharedFileIDs {
		form.Add("fileId[]", strconv.Itoa(id))
	}

	resp, err := s.method.Post(ctx, spath, form)
	if err != nil {
		return nil, err
	}

	v := []*model.SharedFile{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, err
	}

	return v, nil
}

// Unlink removes the shared file link at spath and returns the unlinked file.
func (s *sharedFileService) Unlink(ctx context.Context, spath string) (*model.SharedFile, error) {
	resp, err := s.method.Delete(ctx, spath, nil)
	if err != nil {
		return nil, err
	}

	v := &model.SharedFile{}
	if err := client.DecodeResponse(resp, v); err != nil {
		return nil, err
	}

	return v, nil
}

// newSharedFileService returns a *sharedFileService that sends requests through method.
func newSharedFileService(method *client.Method) *sharedFileService {
	return &sharedFileService{method: method}
}

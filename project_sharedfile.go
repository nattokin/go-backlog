package backlog

import (
	"context"
	"iter"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/pagination"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  ProjectSharedFileService
// ──────────────────────────────────────────────────────────────

var projectSharedFileFilterValidTypes = []option.ParamType{
	option.ParamOrder,
}

var projectSharedFileListValidTypes = slices.Concat(projectSharedFileFilterValidTypes,
	[]option.ParamType{
		option.ParamOffset,
		option.ParamCount,
	})

// ProjectSharedFileService handles communication with the project shared-file-related methods of the Backlog API.
type ProjectSharedFileService struct {
	method *client.Method

	// Option provides the options accepted by [ProjectSharedFileService] methods.
	Option *ProjectSharedFileOptionService
}

// List returns a list of shared files in the directory of the project.
//
// dirPath is the directory path shown in the project's file tree, e.g. "/design/".
// Use "/" to list the project root. The path is always sent with a trailing
// slash, so "/design" and "/design/" are equivalent.
//
// The API returns up to 1000 shared files unless
// [ProjectSharedFileOptionService.WithCount] is passed.
//
// This method supports the following options returned by methods in
// [ProjectSharedFileOptionService]:
//   - [ProjectSharedFileOptionService.WithCount]
//   - [ProjectSharedFileOptionService.WithOffset]
//   - [ProjectSharedFileOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-shared-files/
func (s *ProjectSharedFileService) List(ctx context.Context, projectIDOrKey, dirPath string, opts ...RequestOption) ([]*SharedFile, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.DirPath(dirPath); ve != nil {
		ves = append(ves, ve)
	}

	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, projectSharedFileListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	return s.list(ctx, projectIDOrKey, dirPath, query, cfg)
}

// All returns an iterator that lazily fetches all shared files in the
// directory of the project with automatic pagination, along with any
// validation error encountered at call time.
//
// dirPath is the directory path, in the same form as for
// [ProjectSharedFileService.List].
//
// perPage controls how many shared files are fetched per API call (1-1000).
// Iteration stops automatically when all shared files have been returned. The
// caller must not pass WithCount or WithOffset in opts; those are managed
// internally. If they are passed, an error is returned immediately.
//
// Pages are fetched with an offset, so the iterator does not see a consistent
// snapshot of the shared files. If shared files are added, deleted or updated
// while iterating, later pages shift, and a shared file can be skipped or
// returned more than once. When consistency matters, de-duplicate the results
// by their ID field.
//
// This method supports the following options returned by methods in
// [ProjectSharedFileOptionService]:
//   - [ProjectSharedFileOptionService.WithOrder]
//
// It also accepts the options of [OptionService], which every method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-shared-files/
func (s *ProjectSharedFileService) All(ctx context.Context, projectIDOrKey, dirPath string, perPage int, opts ...RequestOption) (iter.Seq2[*SharedFile, error], error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.DirPath(dirPath); ve != nil {
		ves = append(ves, ve)
	}

	baseQuery := url.Values{}
	fixed := []*option.Option{option.WithSharedFileCount("perPage", perPage)}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(baseQuery, &cfg, projectSharedFileFilterValidTypes, fixed, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	return pagination.All(ctx, perPage, func(ctx context.Context, offset int) ([]*SharedFile, error) {
		q := maps.Clone(baseQuery)
		q.Set(option.ParamOffset.Value(), strconv.Itoa(offset))
		return s.list(ctx, projectIDOrKey, dirPath, q, cfg)
	}), nil
}

func (s *ProjectSharedFileService) list(ctx context.Context, projectIDOrKey, dirPath string, query url.Values, cfg option.CallConfig) ([]*SharedFile, error) {
	// The directory is sent in its directory form, with a trailing slash:
	// "/design/" -> files/metadata/design/, "/" -> files/metadata/.
	// Each directory name becomes its own segment; the empty segments
	// produced by leading, trailing or repeated slashes are dropped.
	segments := append([]string{"projects", projectIDOrKey, "files", "metadata"}, splitDirPath(dirPath)...)
	spath := client.PathJoin(segments...) + "/"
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

// Download downloads a shared file from the project.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-file/
func (s *ProjectSharedFileService) Download(ctx context.Context, projectIDOrKey string, sharedFileID int, opts ...RequestOption) (*FileData, error) {
	var ves validation.Errors
	if ve := validation.ProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validation.SharedFileID(sharedFileID); ve != nil {
		ves = append(ves, ve)
	}
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.MergeValidationErrors(ves, option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "files", strconv.Itoa(sharedFileID))
	resp, err := s.method.Download(ctx, spath, query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v, err := client.DownloadResponse(resp)
	return fileDataFromModel(v), convertError(err)
}

// splitDirPath splits dirPath into directory names, dropping empty segments.
func splitDirPath(dirPath string) []string {
	return strings.FieldsFunc(dirPath, func(r rune) bool { return r == '/' })
}

// ──────────────────────────────────────────────────────────────
//  ProjectSharedFileOptionService
// ──────────────────────────────────────────────────────────────

// ProjectSharedFileOptionService provides the option builders for the methods of
// ProjectSharedFileService.
type ProjectSharedFileOptionService struct{}

// WithCount sets the number of shared files to retrieve (1-1000). The API
// returns up to 1000 if this option is not passed.
func (s *ProjectSharedFileOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: option.WithSharedFileCount("count", count).SetName("WithCount")}
}

// WithOffset sets the number of shared files to skip.
func (s *ProjectSharedFileOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: option.WithOffset("offset", offset).SetName("WithOffset")}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *ProjectSharedFileOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: option.WithOrder("order", string(order)).SetName("WithOrder")}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectSharedFileService(method *client.Method) *ProjectSharedFileService {
	return &ProjectSharedFileService{
		method: method,

		Option: newProjectSharedFileOptionService(),
	}
}

func newProjectSharedFileOptionService() *ProjectSharedFileOptionService {
	return &ProjectSharedFileOptionService{}
}

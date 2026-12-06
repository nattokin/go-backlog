package backlog

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/validate"
	"github.com/nattokin/go-backlog/internal/validation"
)

// ──────────────────────────────────────────────────────────────
//  ProjectSharedFileService
// ──────────────────────────────────────────────────────────────

var projectSharedFileListValidTypes = []option.APIParamOptionType{
	option.ParamOrder,
	option.ParamOffset,
	option.ParamCount,
}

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
// This method supports options returned by methods in [ProjectSharedFileOptionService],
// such as:
//   - [ProjectSharedFileOptionService.WithCount]
//   - [ProjectSharedFileOptionService.WithOffset]
//   - [ProjectSharedFileOptionService.WithOrder]
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-list-of-shared-files
func (s *ProjectSharedFileService) List(ctx context.Context, projectIDOrKey, dirPath string, opts ...RequestOption) ([]*SharedFile, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateDirPath(dirPath); ve != nil {
		ves = append(ves, ve)
	}

	query := url.Values{}
	if err := option.MergeValidationErrors(ves, option.ApplyOptions(query, projectSharedFileListValidTypes, nil, toInnerOptions(opts)...)); err != nil {
		return nil, convertError(err)
	}

	// The directory is sent in its directory form, with a trailing slash:
	// "/design/" -> files/metadata/design/, "/" -> files/metadata/.
	// Each directory name becomes its own segment; the empty segments
	// produced by leading, trailing or repeated slashes are dropped.
	segments := append([]string{"projects", projectIDOrKey, "files", "metadata"}, splitDirPath(dirPath)...)
	spath := client.PathJoin(segments...) + "/"
	resp, err := s.method.Get(ctx, spath, query)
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
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-file
func (s *ProjectSharedFileService) Download(ctx context.Context, projectIDOrKey string, sharedFileID int) (*FileData, error) {
	var ves validation.Errors
	if ve := validate.ValidateProjectIDOrKey(projectIDOrKey); ve != nil {
		ves = append(ves, ve)
	}
	if ve := validate.ValidateSharedFileID(sharedFileID); ve != nil {
		ves = append(ves, ve)
	}
	if len(ves) > 0 {
		return nil, convertError(ves)
	}

	spath := client.PathJoin("projects", projectIDOrKey, "files", strconv.Itoa(sharedFileID))
	resp, err := s.method.Download(ctx, spath, nil)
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

// ProjectSharedFileOptionService provides a domain-specific set of option builders
// for operations within the ProjectSharedFileService.
type ProjectSharedFileOptionService struct {
	base *option.OptionService
}

// WithCount sets the number of shared files to retrieve (1-1000).
func (s *ProjectSharedFileOptionService) WithCount(count int) RequestOption {
	return &requestOption{opt: s.base.WithSharedFileCount(count)}
}

// WithOffset sets the number of shared files to skip.
func (s *ProjectSharedFileOptionService) WithOffset(offset int) RequestOption {
	return &requestOption{opt: s.base.WithOffset(offset)}
}

// WithOrder sets the sort order of results.
// Use the [Order] constants; other non-empty values are sent to the API as is.
func (s *ProjectSharedFileOptionService) WithOrder(order Order) RequestOption {
	return &requestOption{opt: s.base.WithOrder(string(order))}
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newProjectSharedFileService(method *client.Method, option *option.OptionService) *ProjectSharedFileService {
	return &ProjectSharedFileService{
		method: method,

		Option: newProjectSharedFileOptionService(option),
	}
}

func newProjectSharedFileOptionService(option *option.OptionService) *ProjectSharedFileOptionService {
	return &ProjectSharedFileOptionService{
		base: option,
	}
}

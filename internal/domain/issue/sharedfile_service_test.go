package issue_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/issue"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestSharedFileService_List(t *testing.T) {
	cases := map[string]struct {
		issueIDOrKey           string
		expectError            bool
		wantValidationErrCount int
		mockGetFn              func(ctx context.Context, spath string, query url.Values) (*http.Response, error)
	}{
		"success": {
			issueIDOrKey: "TEST-1",
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/sharedFiles", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"success-numeric-id": {
			issueIDOrKey: "1234",
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/1234/sharedFiles", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"error-issueIDOrKey-empty": {
			issueIDOrKey:           "",
			wantValidationErrCount: 1,
		},
		"error-issueIDOrKey-zero": {
			issueIDOrKey:           "0",
			wantValidationErrCount: 1,
		},
		"error-client": {
			issueIDOrKey: "TEST-1",
			expectError:  true,
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},
		"error-client-api-error": {
			issueIDOrKey: "TEST-1",
			expectError:  true,
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
		},
		"error-invalid-json": {
			issueIDOrKey: "TEST-1",
			expectError:  true,
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockGetFn != nil {
				method.Get = tc.mockGetFn
			}
			s := issue.NewSharedFileService(method)

			files, err := s.List(context.Background(), tc.issueIDOrKey)

			if tc.wantValidationErrCount > 0 {
				assert.Nil(t, files)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Len(t, ves, tc.wantValidationErrCount)
				}
				return
			}

			if tc.expectError {
				assert.Error(t, err)
				assert.Nil(t, files)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, files)
			assert.Len(t, files, len(fixture.SharedFile.List))
			for i, w := range fixture.SharedFile.List {
				assert.Equal(t, w.ID, files[i].ID)
				assert.Equal(t, w.Type, files[i].Type)
				assert.Equal(t, w.Dir, files[i].Dir)
				assert.Equal(t, w.Name, files[i].Name)
				assert.Equal(t, w.Size, files[i].Size)
			}
		})
	}
}

func TestSharedFileService_Link(t *testing.T) {
	cases := map[string]struct {
		issueIDOrKey           string
		sharedFileIDs          []int
		expectError            bool
		wantValidationErrCount int
		mockPostFn             func(ctx context.Context, spath string, form url.Values) (*http.Response, error)
	}{
		"success-single": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/sharedFiles", spath)
				assert.Equal(t, url.Values{
					"fileId[]": {"454403"},
				}, form)
				return mock.NewResponse(fixture.SharedFile.SingleListJSON), nil
			},
		},
		"success-multiple": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403, 454404},
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"fileId[]": {"454403", "454404"},
				}, form)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"error-issueIDOrKey-empty": {
			issueIDOrKey:           "",
			sharedFileIDs:          []int{1},
			wantValidationErrCount: 1,
		},
		"error-sharedFileIDs-empty": {
			issueIDOrKey:           "TEST-1",
			sharedFileIDs:          []int{},
			wantValidationErrCount: 1,
		},
		"error-sharedFileIDs-invalid": {
			issueIDOrKey:           "TEST-1",
			sharedFileIDs:          []int{0, 1},
			wantValidationErrCount: 1,
		},
		"error-validation-all": {
			issueIDOrKey:           "",
			sharedFileIDs:          []int{},
			wantValidationErrCount: 2,
		},
		"error-client": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
			expectError:   true,
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},
		"error-client-api-error": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
			expectError:   true,
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
		},
		"error-invalid-json": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
			expectError:   true,
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPostFn != nil {
				method.Post = tc.mockPostFn
			}
			s := issue.NewSharedFileService(method)

			files, err := s.Link(context.Background(), tc.issueIDOrKey, tc.sharedFileIDs)

			if tc.wantValidationErrCount > 0 {
				assert.Nil(t, files)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Len(t, ves, tc.wantValidationErrCount)
				}
				return
			}

			if tc.expectError {
				assert.Error(t, err)
				assert.Nil(t, files)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, files)
			assert.NotEmpty(t, files)
			for _, f := range files {
				assert.Positive(t, f.ID)
				assert.NotEmpty(t, f.Name)
			}
		})
	}
}

func TestSharedFileService_Unlink(t *testing.T) {
	cases := map[string]struct {
		issueIDOrKey           string
		sharedFileID           int
		expectError            bool
		wantValidationErrCount int
		mockDeleteFn           func(ctx context.Context, spath string, form url.Values) (*http.Response, error)
	}{
		"success": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
			mockDeleteFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/sharedFiles/454403", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.SharedFile.SingleJSON), nil
			},
		},
		"error-issueIDOrKey-empty": {
			issueIDOrKey:           "",
			sharedFileID:           454403,
			wantValidationErrCount: 1,
		},
		"error-issueIDOrKey-zero": {
			issueIDOrKey:           "0",
			sharedFileID:           454403,
			wantValidationErrCount: 1,
		},
		"error-sharedFileID-zero": {
			issueIDOrKey:           "TEST-1",
			sharedFileID:           0,
			wantValidationErrCount: 1,
		},
		"error-sharedFileID-negative": {
			issueIDOrKey:           "TEST-1",
			sharedFileID:           -1,
			wantValidationErrCount: 1,
		},
		"error-validation-all": {
			issueIDOrKey:           "",
			sharedFileID:           0,
			wantValidationErrCount: 2,
		},
		"error-client": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
			expectError:  true,
			mockDeleteFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},
		"error-client-api-error": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
			expectError:  true,
			mockDeleteFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
		},
		"error-invalid-json": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
			expectError:  true,
			mockDeleteFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockDeleteFn != nil {
				method.Delete = tc.mockDeleteFn
			}
			s := issue.NewSharedFileService(method)

			file, err := s.Unlink(context.Background(), tc.issueIDOrKey, tc.sharedFileID)

			if tc.wantValidationErrCount > 0 {
				assert.Nil(t, file)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Len(t, ves, tc.wantValidationErrCount)
				}
				return
			}

			if tc.expectError {
				assert.Error(t, err)
				assert.Nil(t, file)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, file)
			assert.Equal(t, fixture.SharedFile.Single.ID, file.ID)
			assert.Equal(t, fixture.SharedFile.Single.Name, file.Name)
			assert.Equal(t, fixture.SharedFile.Single.Type, file.Type)
			assert.Equal(t, fixture.SharedFile.Single.Dir, file.Dir)
		})
	}
}

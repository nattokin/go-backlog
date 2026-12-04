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
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey          string
		expectError           bool
		wantValidationTargets []string
		mockGetFn             func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)
	}{
		"success": {
			issueIDOrKey: "TEST-1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/sharedFiles", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"success-numeric-id": {
			issueIDOrKey: "1234",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/1234/sharedFiles", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"error-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-client": {
			issueIDOrKey: "TEST-1",
			expectError:  true,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},
		"error-client-api-error": {
			issueIDOrKey: "TEST-1",
			expectError:  true,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
		},
		"error-invalid-json": {
			issueIDOrKey: "TEST-1",
			expectError:  true,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockGetFn != nil {
				method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := issue.NewSharedFileService(method)

			files, err := s.List(context.Background(), tc.issueIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, files)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.expectError {
				require.Error(t, err)
				assert.Nil(t, files)
				return
			}

			require.NoError(t, err)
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
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey          string
		sharedFileIDs         []int
		expectError           bool
		wantValidationTargets []string
		mockPostFn            func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)
	}{
		"success-single": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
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
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"fileId[]": {"454403", "454404"},
				}, form)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"error-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			sharedFileIDs:         []int{1},
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-sharedFileIDs-empty": {
			issueIDOrKey:          "TEST-1",
			sharedFileIDs:         []int{},
			wantValidationTargets: []string{"sharedFileIDs"},
		},
		"error-sharedFileIDs-invalid": {
			issueIDOrKey:          "TEST-1",
			sharedFileIDs:         []int{0, 1},
			wantValidationTargets: []string{"sharedFileID"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			sharedFileIDs:         []int{},
			wantValidationTargets: []string{"issueIDOrKey", "sharedFileIDs"},
		},
		"error-client": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
			expectError:   true,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},
		"error-client-api-error": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
			expectError:   true,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
		},
		"error-invalid-json": {
			issueIDOrKey:  "TEST-1",
			sharedFileIDs: []int{454403},
			expectError:   true,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPostFn != nil {
				method.Post = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPostFn(t, ctx, spath, form)
				}
			}
			s := issue.NewSharedFileService(method)

			files, err := s.Link(context.Background(), tc.issueIDOrKey, tc.sharedFileIDs)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, files)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.expectError {
				require.Error(t, err)
				assert.Nil(t, files)
				return
			}

			require.NoError(t, err)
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
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey          string
		sharedFileID          int
		expectError           bool
		wantValidationTargets []string
		mockDeleteFn          func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)
	}{
		"success": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/sharedFiles/454403", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.SharedFile.SingleJSON), nil
			},
		},
		"error-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			sharedFileID:          454403,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			sharedFileID:          454403,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-sharedFileID-zero": {
			issueIDOrKey:          "TEST-1",
			sharedFileID:          0,
			wantValidationTargets: []string{"sharedFileID"},
		},
		"error-sharedFileID-negative": {
			issueIDOrKey:          "TEST-1",
			sharedFileID:          -1,
			wantValidationTargets: []string{"sharedFileID"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			sharedFileID:          0,
			wantValidationTargets: []string{"issueIDOrKey", "sharedFileID"},
		},
		"error-client": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
			expectError:  true,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},
		"error-client-api-error": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
			expectError:  true,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
		},
		"error-invalid-json": {
			issueIDOrKey: "TEST-1",
			sharedFileID: 454403,
			expectError:  true,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockDeleteFn != nil {
				method.Delete = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockDeleteFn(t, ctx, spath, form)
				}
			}
			s := issue.NewSharedFileService(method)

			file, err := s.Unlink(context.Background(), tc.issueIDOrKey, tc.sharedFileID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, file)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.expectError {
				require.Error(t, err)
				assert.Nil(t, file)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, file)
			assert.Equal(t, fixture.SharedFile.Single.ID, file.ID)
			assert.Equal(t, fixture.SharedFile.Single.Name, file.Name)
			assert.Equal(t, fixture.SharedFile.Single.Type, file.Type)
			assert.Equal(t, fixture.SharedFile.Single.Dir, file.Dir)
		})
	}
}

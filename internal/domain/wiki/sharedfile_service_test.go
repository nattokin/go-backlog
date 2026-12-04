package wiki_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/wiki"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestSharedFileService_List(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		wikiID int

		expectError           bool
		wantValidationTargets []string

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)
	}{
		"success": {
			wikiID: 1234,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/1234/sharedFiles", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},

		"error-wikiID-zero": {
			wikiID:                0,
			wantValidationTargets: []string{"wikiID"},
		},

		"error-wikiID-negative": {
			wikiID:                -1,
			wantValidationTargets: []string{"wikiID"},
		},

		"error-client": {
			wikiID:      1234,
			expectError: true,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},

		"error-invalid-json": {
			wikiID:      1234,
			expectError: true,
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
			s := wiki.NewSharedFileService(method)

			files, err := s.List(context.Background(), tc.wikiID)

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

			for i, v := range fixture.SharedFile.List {
				assert.Equal(t, v.ID, files[i].ID)
				assert.Equal(t, v.Type, files[i].Type)
				assert.Equal(t, v.Dir, files[i].Dir)
				assert.Equal(t, v.Name, files[i].Name)
				assert.Equal(t, v.Size, files[i].Size)
			}
		})
	}
}

func TestSharedFileService_Link(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		wikiID        int
		sharedFileIDs []int

		expectError           bool
		wantValidationTargets []string

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)
	}{
		"success-single": {
			wikiID:        1234,
			sharedFileIDs: []int{454403},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/1234/sharedFiles", spath)
				assert.Equal(t, url.Values{
					"fileId[]": {"454403"},
				}, form)
				return mock.NewResponse(fixture.SharedFile.SingleListJSON), nil
			},
		},

		"success-multiple": {
			wikiID:        1,
			sharedFileIDs: []int{454403, 454404},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"fileId[]": {"454403", "454404"},
				}, form)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},

		"error-wikiID-zero": {
			wikiID:                0,
			sharedFileIDs:         []int{1},
			wantValidationTargets: []string{"wikiID"},
		},

		"error-sharedFileIDs-empty": {
			wikiID:                1,
			sharedFileIDs:         []int{},
			wantValidationTargets: []string{"sharedFileIDs"},
		},

		"error-sharedFileIDs-invalid": {
			wikiID:                1,
			sharedFileIDs:         []int{0, 1},
			wantValidationTargets: []string{"sharedFileID"},
		},

		"error-validation-all": {
			wikiID:                0,
			sharedFileIDs:         []int{},
			wantValidationTargets: []string{"wikiID", "sharedFileIDs"},
		},

		"error-client": {
			wikiID:        1234,
			sharedFileIDs: []int{454403},
			expectError:   true,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},

		"error-invalid-json": {
			wikiID:        1234,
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
			s := wiki.NewSharedFileService(method)

			files, err := s.Link(context.Background(), tc.wikiID, tc.sharedFileIDs)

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
		wikiID       int
		sharedFileID int

		expectError           bool
		wantValidationTargets []string

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)
	}{
		"success": {
			wikiID:       1234,
			sharedFileID: 454403,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/1234/sharedFiles/454403", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.SharedFile.SingleJSON), nil
			},
		},

		"error-wikiID-zero": {
			wikiID:                0,
			sharedFileID:          454403,
			wantValidationTargets: []string{"wikiID"},
		},

		"error-wikiID-negative": {
			wikiID:                -1,
			sharedFileID:          454403,
			wantValidationTargets: []string{"wikiID"},
		},

		"error-sharedFileID-zero": {
			wikiID:                1,
			sharedFileID:          0,
			wantValidationTargets: []string{"sharedFileID"},
		},

		"error-sharedFileID-negative": {
			wikiID:                1,
			sharedFileID:          -1,
			wantValidationTargets: []string{"sharedFileID"},
		},

		"error-validation-all": {
			wikiID:                0,
			sharedFileID:          0,
			wantValidationTargets: []string{"wikiID", "sharedFileID"},
		},

		"error-client": {
			wikiID:       1234,
			sharedFileID: 454403,
			expectError:  true,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},

		"error-invalid-json": {
			wikiID:       1234,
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
			s := wiki.NewSharedFileService(method)

			file, err := s.Unlink(context.Background(), tc.wikiID, tc.sharedFileID)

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

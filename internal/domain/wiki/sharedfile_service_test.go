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
	cases := map[string]struct {
		wikiID int

		expectError            bool
		wantValidationErrCount int

		mockGetFn func(ctx context.Context, spath string, query url.Values) (*http.Response, error)
	}{
		"success": {
			wikiID: 1234,
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/1234/sharedFiles", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},

		"error-wikiID-zero": {
			wikiID:                 0,
			wantValidationErrCount: 1,
		},

		"error-wikiID-negative": {
			wikiID:                 -1,
			wantValidationErrCount: 1,
		},

		"error-client": {
			wikiID:      1234,
			expectError: true,
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},

		"error-invalid-json": {
			wikiID:      1234,
			expectError: true,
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
			s := wiki.NewSharedFileService(method)

			files, err := s.List(context.Background(), tc.wikiID)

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
	cases := map[string]struct {
		wikiID        int
		sharedFileIDs []int

		expectError            bool
		wantValidationErrCount int

		mockPostFn func(ctx context.Context, spath string, form url.Values) (*http.Response, error)
	}{
		"success-single": {
			wikiID:        1234,
			sharedFileIDs: []int{454403},
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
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
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"fileId[]": {"454403", "454404"},
				}, form)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},

		"error-wikiID-zero": {
			wikiID:                 0,
			sharedFileIDs:          []int{1},
			wantValidationErrCount: 1,
		},

		"error-sharedFileIDs-empty": {
			wikiID:                 1,
			sharedFileIDs:          []int{},
			wantValidationErrCount: 1,
		},

		"error-sharedFileIDs-invalid": {
			wikiID:                 1,
			sharedFileIDs:          []int{0, 1},
			wantValidationErrCount: 1,
		},

		"error-validation-all": {
			wikiID:                 0,
			sharedFileIDs:          []int{},
			wantValidationErrCount: 2,
		},

		"error-client": {
			wikiID:        1234,
			sharedFileIDs: []int{454403},
			expectError:   true,
			mockPostFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},

		"error-invalid-json": {
			wikiID:        1234,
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
			s := wiki.NewSharedFileService(method)

			files, err := s.Link(context.Background(), tc.wikiID, tc.sharedFileIDs)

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
		wikiID       int
		sharedFileID int

		expectError            bool
		wantValidationErrCount int

		mockDeleteFn func(ctx context.Context, spath string, form url.Values) (*http.Response, error)
	}{
		"success": {
			wikiID:       1234,
			sharedFileID: 454403,
			mockDeleteFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/1234/sharedFiles/454403", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.SharedFile.SingleJSON), nil
			},
		},

		"error-wikiID-zero": {
			wikiID:                 0,
			sharedFileID:           454403,
			wantValidationErrCount: 1,
		},

		"error-wikiID-negative": {
			wikiID:                 -1,
			sharedFileID:           454403,
			wantValidationErrCount: 1,
		},

		"error-sharedFileID-zero": {
			wikiID:                 1,
			sharedFileID:           0,
			wantValidationErrCount: 1,
		},

		"error-sharedFileID-negative": {
			wikiID:                 1,
			sharedFileID:           -1,
			wantValidationErrCount: 1,
		},

		"error-validation-all": {
			wikiID:                 0,
			sharedFileID:           0,
			wantValidationErrCount: 2,
		},

		"error-client": {
			wikiID:       1234,
			sharedFileID: 454403,
			expectError:  true,
			mockDeleteFn: func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, errors.New("error")
			},
		},

		"error-invalid-json": {
			wikiID:       1234,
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
			s := wiki.NewSharedFileService(method)

			file, err := s.Unlink(context.Background(), tc.wikiID, tc.sharedFileID)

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

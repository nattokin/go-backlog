package project_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestSharedFileService_List(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey string
		dirPath        string
		options        []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-project-key": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/files/metadata/design/", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"success-project-id": {
			projectIDOrKey: "1234",
			dirPath:        "/design/",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/1234/files/metadata/design/", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"success-nested-dirPath": {
			projectIDOrKey: "TEST",
			dirPath:        "/PressRelease/20091130/",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/files/metadata/PressRelease/20091130/", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"success-root-dirPath": {
			projectIDOrKey: "TEST",
			dirPath:        "/",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/files/metadata/", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"success-dirPath-without-trailing-slash": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/files/metadata/design/", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"success-dirPath-repeated-slashes": {
			projectIDOrKey: "TEST",
			dirPath:        "//design//2024/",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/files/metadata/design/2024/", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},
		"success-with-options": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			options: []*option.APIParamOption{
				o.WithOrder("asc"),
				o.WithOffset(10),
				o.WithSharedFileCount(1000),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/files/metadata/design/", spath)
				assert.Equal(t, url.Values{
					"order":  {"asc"},
					"offset": {"10"},
					"count":  {"1000"},
				}, query)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			dirPath:               "/design/",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			dirPath:               "/design/",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-dirPath-empty": {
			projectIDOrKey:        "TEST",
			dirPath:               "",
			wantValidationTargets: []string{"dirPath"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			dirPath:               "",
			wantValidationTargets: []string{"projectIDOrKey", "dirPath"},
		},
		"error-validation-option": {
			projectIDOrKey:        "TEST",
			dirPath:               "/design/",
			options:               []*option.APIParamOption{o.WithSharedFileCount(1001)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-invalid-option-type": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			options:        []*option.APIParamOption{o.WithKeyword("foo")},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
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
			s := project.NewSharedFileService(method)
			files, err := s.List(context.Background(), tc.projectIDOrKey, tc.dirPath, tc.options...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, files)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, files)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, files)
			assert.Len(t, files, len(fixture.SharedFile.List))
		})
	}
}

func TestSharedFileService_List_pathTraversal(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string
		dirPath        string
		wantTarget     string
	}{
		"dirPath-parent-directory":  {projectIDOrKey: "TEST", dirPath: "/design/../../../users/1/", wantTarget: "dirPath"},
		"dirPath-current-directory": {projectIDOrKey: "TEST", dirPath: "/./design/", wantTarget: "dirPath"},
		"dirPath-backslash":         {projectIDOrKey: "TEST", dirPath: `/..\design/`, wantTarget: "dirPath"},
		"dirPath-control-character": {projectIDOrKey: "TEST", dirPath: "/design\x00/", wantTarget: "dirPath"},
		"projectIDOrKey-traversal":  {projectIDOrKey: "../users/1", dirPath: "/", wantTarget: "projectIDOrKey"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// mock.NewMethod fails the test if any request is sent.
			s := project.NewSharedFileService(mock.NewMethod(t))
			files, err := s.List(context.Background(), tc.projectIDOrKey, tc.dirPath)

			assert.Nil(t, files)
			var ves validation.Errors
			if assert.ErrorAs(t, err, &ves) && assert.Len(t, ves, 1) {
				assert.Equal(t, tc.wantTarget, ves[0].Target())
				assert.Contains(t, ves[0].Message(), "invalid "+tc.wantTarget)
			}
		})
	}
}

func TestSharedFileService_Download(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string
		sharedFileID   int

		mockDownloadFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantFilename          string
		wantContentType       string
	}{
		"success-project-key": {
			projectIDOrKey: "TEST",
			sharedFileID:   454403,
			mockDownloadFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/files/454403", spath)
				assert.Empty(t, query)
				return mock.NewBinaryResponse("01_buz.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "01_buz.png",
			wantContentType: "image/png",
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			sharedFileID:          454403,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			sharedFileID:          454403,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-sharedFileID-zero": {
			projectIDOrKey:        "TEST",
			sharedFileID:          0,
			wantValidationTargets: []string{"sharedFileID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			sharedFileID:          0,
			wantValidationTargets: []string{"projectIDOrKey", "sharedFileID"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			sharedFileID:   454403,
			mockDownloadFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockDownloadFn != nil {
				method.Download = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockDownloadFn(t, ctx, spath, query)
				}
			}
			s := project.NewSharedFileService(method)
			got, err := s.Download(context.Background(), tc.projectIDOrKey, tc.sharedFileID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantFilename, got.Filename)
			assert.Equal(t, tc.wantContentType, got.ContentType)
			require.NotNil(t, got.Body)
			got.Body.Close()
		})
	}
}

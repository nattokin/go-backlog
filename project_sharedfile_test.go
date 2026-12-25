package backlog_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestProjectSharedFileService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.SharedFile.Option

	cases := map[string]struct {
		projectIDOrKey string
		dirPath        string
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.SharedFile
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-project-key": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/files/metadata/design/", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			want: fixture.SharedFile.List,
		},
		"success-size-over-32-bit": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[{"id":1,"size":4294967296}]`), nil
			},
			want: []*backlog.SharedFile{{ID: 1, Size: 4294967296}},
		},
		"success-project-id": {
			projectIDOrKey: "1234",
			dirPath:        "/design/",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/1234/files/metadata/design/", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			want: fixture.SharedFile.List,
		},
		"success-nested-dirPath": {
			projectIDOrKey: "TEST",
			dirPath:        "/PressRelease/20091130/",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/TEST/files/metadata/PressRelease/20091130/", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			want: fixture.SharedFile.List,
		},
		"success-root-dirPath": {
			projectIDOrKey: "TEST",
			dirPath:        "/",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/TEST/files/metadata/", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			want: fixture.SharedFile.List,
		},
		"success-dirPath-without-trailing-slash": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/TEST/files/metadata/design/", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			want: fixture.SharedFile.List,
		},
		"success-dirPath-repeated-slashes": {
			projectIDOrKey: "TEST",
			dirPath:        "//design//2024/",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/TEST/files/metadata/design/2024/", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			want: fixture.SharedFile.List,
		},
		"success-non-ascii-dirPath": {
			projectIDOrKey: "TEST",
			dirPath:        "/資料/a b/",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/TEST/files/metadata/%E8%B3%87%E6%96%99/a%20b/", req.URL.EscapedPath())
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			want: fixture.SharedFile.List,
		},
		"success-with-options": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			opts: []backlog.RequestOption{
				o.WithOrder(backlog.OrderAsc),
				o.WithOffset(10),
				o.WithCount(1000),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/TEST/files/metadata/design/", req.URL.Path)
				assert.Equal(t, url.Values{
					"order":  {"asc"},
					"offset": {"10"},
					"count":  {"1000"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			want: fixture.SharedFile.List,
		},
		"success-empty": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.SharedFile{},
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
		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			dirPath:               "/design/",
			opts:                  []backlog.RequestOption{o.WithCount(1001)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			dirPath:               "",
			opts:                  []backlog.RequestOption{o.WithCount(1001)},
			wantValidationTargets: []string{"projectIDOrKey", "dirPath", "count"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			opts:           []backlog.RequestOption{o.WithOffset(10), nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			dirPath:        "",
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamKeyword.Value()}},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			dirPath:        "",
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamKeyword.Value()}},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamOffset.Value()}},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			dirPath:        "/design/",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.SharedFile.List(ctx, tc.projectIDOrKey, tc.dirPath, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectSharedFileService_All(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.SharedFile.Option

	type page struct {
		query url.Values
		body  string
	}

	// pages returns a doFunc that serves the pages in order and checks the
	// query of each request. It fails on an extra request.
	pages := func(pages ...page) func(*testing.T, *http.Request) (*http.Response, error) {
		var calls atomic.Int32
		return func(t *testing.T, req *http.Request) (*http.Response, error) {
			n := int(calls.Add(1))
			if n > len(pages) {
				t.Errorf("unexpected request #%d", n)
				return nil, mock.ErrNetwork
			}
			assert.Equal(t, http.MethodGet, req.Method)
			assert.Equal(t, "/api/v2/projects/TEST/files/metadata/design/", req.URL.Path)
			assert.Equal(t, pages[n-1].query, req.URL.Query())
			return mock.NewResponse(pages[n-1].body), nil
		}
	}

	cases := map[string]struct {
		projectIDOrKey string
		dirPath        string
		perPage        int
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)
		// limit stops the iteration after that many shared files when it is not 0.
		limit int

		want                  []*backlog.SharedFile
		wantIDs               []int
		assertError           assert.ErrorAssertionFunc
		assertIterError       assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single-page": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        1000,
			doFunc:         pages(page{url.Values{"count": {"1000"}, "offset": {"0"}}, fixture.SharedFile.ListJSON}),
			want:           fixture.SharedFile.List,
		},
		"success-multi-page": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":1},{"id":2}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[{"id":3},{"id":4}]`},
				page{url.Values{"count": {"2"}, "offset": {"4"}}, `[{"id":5}]`},
			),
			wantIDs: []int{1, 2, 3, 4, 5},
		},
		"success-exact-multiple-of-perPage": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":1},{"id":2}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[]`},
			),
			wantIDs: []int{1, 2},
		},
		"success-with-all-options": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        2,
			opts:           []backlog.RequestOption{o.WithOrder(backlog.OrderAsc)},
			doFunc: pages(
				page{url.Values{"order": {"asc"}, "count": {"2"}, "offset": {"0"}}, `[{"id":1},{"id":2}]`},
				page{url.Values{"order": {"asc"}, "count": {"2"}, "offset": {"2"}}, `[{"id":3}]`},
			),
			wantIDs: []int{1, 2, 3},
		},
		"success-break": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        2,
			doFunc:         pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":1},{"id":2}]`}),
			limit:          1,
			wantIDs:        []int{1},
		},

		"error-validation-perPage-zero": {
			projectIDOrKey:        "TEST",
			dirPath:               "/design",
			perPage:               0,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-perPage-too-large": {
			projectIDOrKey:        "TEST",
			dirPath:               "/design",
			perPage:               1001,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			dirPath:               "",
			perPage:               0,
			opts:                  []backlog.RequestOption{o.WithOrder("")},
			wantValidationTargets: []string{"projectIDOrKey", "dirPath", "perPage", "order"},
		},

		"error-nil-option": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        10,
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        10,
			opts:           []backlog.RequestOption{oc.Issue.Comment.Option.WithNotifiedUserIDs([]int{1})},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-count": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        10,
			opts:           []backlog.RequestOption{o.WithCount(50)},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-offset": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        10,
			opts:           []backlog.RequestOption{o.WithOffset(5)},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        10,
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamOrder.Value()}},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertIterError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertIterError: mock.ErrorAs[*json.SyntaxError](),
		},
		"error-on-second-page": {
			projectIDOrKey: "TEST",
			dirPath:        "/design",
			perPage:        2,
			doFunc: func() func(*testing.T, *http.Request) (*http.Response, error) {
				first := pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":1},{"id":2}]`})
				var calls atomic.Int32
				return func(t *testing.T, req *http.Request) (*http.Response, error) {
					if calls.Add(1) == 1 {
						return first(t, req)
					}
					return mock.NewNotFoundResponse(), nil
				}
			}(),
			wantIDs:         []int{1, 2},
			assertIterError: mock.ErrorAs[*backlog.APIResponseError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			seq, err := c.Project.SharedFile.All(ctx, tc.projectIDOrKey, tc.dirPath, tc.perPage, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, seq)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, seq)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)

			var got []*backlog.SharedFile
			var gotIDs []int
			var iterErr error
			for v, err := range seq {
				if err != nil {
					assert.Nil(t, v)
					iterErr = err
					break
				}
				got = append(got, v)
				gotIDs = append(gotIDs, v.ID)
				if tc.limit > 0 && len(got) == tc.limit {
					break
				}
			}

			if tc.assertIterError != nil {
				tc.assertIterError(t, iterErr)
			} else {
				require.NoError(t, iterErr)
			}

			if tc.want != nil {
				assert.Equal(t, tc.want, got)
				return
			}
			assert.Equal(t, tc.wantIDs, gotIDs)
		})
	}
}

func TestProjectSharedFileService_List_pathTraversal(t *testing.T) {
	t.Parallel()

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

			// mock.NewUnexpectedDoFunc fails the test if any request is sent.
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, mock.NewUnexpectedDoFunc(t))))
			require.NoError(t, err)

			got, err := c.Project.SharedFile.List(t.Context(), tc.projectIDOrKey, tc.dirPath)

			assert.Nil(t, got)
			var target *backlog.ValidationError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, []string{tc.wantTarget}, mock.JoinedValidationTargets(err))
				assert.Contains(t, target.Message(), "invalid "+tc.wantTarget)
			}
		})
	}
}

func TestProjectSharedFileService_Download(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		sharedFileID   int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		wantFilename          string
		wantContentType       string
		wantBody              []byte
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-project-key": {
			projectIDOrKey: "TEST",
			sharedFileID:   454403,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/files/454403", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewBinaryResponse("01_buz.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "01_buz.png",
			wantContentType: "image/png",
			wantBody:        []byte("PNG"),
		},
		"success-project-id": {
			projectIDOrKey: "1234",
			sharedFileID:   454403,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/1234/files/454403", req.URL.Path)
				return mock.NewBinaryResponse("01_buz.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "01_buz.png",
			wantContentType: "image/png",
			wantBody:        []byte("PNG"),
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
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			sharedFileID:   454403,
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-no-content": {
			projectIDOrKey: "TEST",
			sharedFileID:   454403,
			doFunc:         mock.IgnoreT(mock.NewNoContentDoFunc()),
			assertError:    mock.ErrorIs(backlog.ErrNoContent),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.SharedFile.Download(ctx, tc.projectIDOrKey, tc.sharedFileID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			defer got.Body.Close()
			assert.Equal(t, tc.wantFilename, got.Filename)
			assert.Equal(t, tc.wantContentType, got.ContentType)
			body, err := io.ReadAll(got.Body)
			require.NoError(t, err)
			assert.Equal(t, tc.wantBody, body)
		})
	}
}

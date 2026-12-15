package backlog_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestDocumentTagService_Add(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		documentID string
		tagNames   []string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.DocumentTag
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			tagNames:   []string{"tag1", "tag2"},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/documents/0193b335c62173de9547bab5dd0b5324/tags", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"tagNames[]": {"tag1", "tag2"}}, req.PostForm)
				return mock.NewResponse(fixture.Document.TagListJSON), nil
			},
			want: fixture.Document.TagList,
		},

		"error-validation-documentID-empty": {
			documentID:            "",
			tagNames:              []string{"tag1"},
			wantValidationTargets: []string{"documentID"},
		},
		"error-validation-tagNames-empty": {
			documentID:            "0193b335c62173de9547bab5dd0b5324",
			tagNames:              nil,
			wantValidationTargets: []string{"tagNames"},
		},
		"error-validation-tagNames-blank": {
			documentID:            "0193b335c62173de9547bab5dd0b5324",
			tagNames:              []string{"tag1", " "},
			wantValidationTargets: []string{"tagNames"},
		},
		"error-validation-all": {
			documentID:            "",
			tagNames:              nil,
			wantValidationTargets: []string{"documentID", "tagNames"},
		},

		"error-client-network": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			tagNames:   []string{"tag1"},
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			documentID:  "0193b335c62173de9547bab5dd0b5324",
			tagNames:    []string{"tag1"},
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			tagNames:   []string{"tag1"},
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

			got, err := c.Document.Tag.Add(ctx, tc.documentID, tc.tagNames)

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

func TestDocumentTagService_Remove(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		documentID string
		tagNames   []string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			tagNames:   []string{"tag1", "tag2"},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/documents/0193b335c62173de9547bab5dd0b5324/tags", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Equal(t, url.Values{"tagNames[]": {"tag1", "tag2"}}, form)
				return mock.NewNoContentResponse(), nil
			},
		},
		"success-ok-with-body": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			tagNames:   []string{"tag1"},
			doFunc: func(t *testing.T, _ *http.Request) (*http.Response, error) {
				return mock.NewMustCloseResponse(t, `[]`), nil
			},
		},

		"error-validation-documentID-empty": {
			documentID:            "",
			tagNames:              []string{"tag1"},
			wantValidationTargets: []string{"documentID"},
		},
		"error-validation-tagNames-empty": {
			documentID:            "0193b335c62173de9547bab5dd0b5324",
			tagNames:              []string{},
			wantValidationTargets: []string{"tagNames"},
		},
		"error-validation-all": {
			documentID:            "",
			tagNames:              nil,
			wantValidationTargets: []string{"documentID", "tagNames"},
		},

		"error-client-network": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			tagNames:   []string{"tag1"},
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			documentID:  "0193b335c62173de9547bab5dd0b5324",
			tagNames:    []string{"tag1"},
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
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

			err = c.Document.Tag.Remove(ctx, tc.documentID, tc.tagNames)

			if len(tc.wantValidationTargets) > 0 {
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				tc.assertError(t, err)
				return
			}

			assert.NoError(t, err)
		})
	}
}

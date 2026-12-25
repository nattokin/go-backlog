package backlog_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

// newHeaderClient returns a Client whose responses have the status code and
// body given, with the header X-Test: ok.
func newHeaderClient(t *testing.T, statusCode int, body string) *backlog.Client {
	t.Helper()

	c, err := backlog.NewClient(
		"https://example.backlog.com", "apiKey",
		backlog.WithDoer(mock.NewDoer(t, func(*http.Request) (*http.Response, error) {
			resp := mock.NewErrorResponse(statusCode, body)
			resp.Header = http.Header{}
			resp.Header.Set("X-Test", "ok")
			return resp, nil
		})),
	)
	require.NoError(t, err)

	return c
}

func TestOptionService_CaptureHeader(t *testing.T) {
	t.Parallel()

	c := newHeaderClient(t, http.StatusOK, `[]`)

	var h backlog.ResponseHeader
	_, err := c.Wiki.List(t.Context(), "PRJ", c.Wiki.Option.WithKeyword("design"), c.Option.CaptureHeader(&h))

	require.NoError(t, err)
	assert.Equal(t, "ok", h.Get("X-Test"))
}

func TestOptionService_CaptureHeader_errorResponse(t *testing.T) {
	t.Parallel()

	c := newHeaderClient(t, http.StatusTooManyRequests, `{"errors":[]}`)

	var h backlog.ResponseHeader
	_, err := c.Wiki.List(t.Context(), "PRJ", c.Option.CaptureHeader(&h))

	mock.ErrorAs[*backlog.APIResponseError]()(t, err)
	assert.Equal(t, "ok", h.Get("X-Test"))
}

// Creating the option clears h, so h does not keep the headers of a previous
// call when no response is received.
func TestOptionService_CaptureHeader_clear(t *testing.T) {
	t.Parallel()

	errDoer := errors.New("http client error")

	c, err := backlog.NewClient(
		"https://example.backlog.com", "apiKey",
		backlog.WithDoer(mock.NewDoer(t, func(*http.Request) (*http.Response, error) { return nil, errDoer })),
	)
	require.NoError(t, err)

	h := backlog.ResponseHeader{
		Header:    http.Header{"X-Test": {"stale"}},
		Redirects: []http.Header{{"X-Test": {"stale"}}},
	}
	opt := c.Option.CaptureHeader(&h)
	assert.Equal(t, backlog.ResponseHeader{}, h)

	_, err = c.Wiki.List(t.Context(), "PRJ", opt)

	require.ErrorIs(t, err, errDoer)
	assert.Equal(t, backlog.ResponseHeader{}, h)
}

func TestOptionService_CaptureHeader_twice(t *testing.T) {
	t.Parallel()

	c := newHeaderClient(t, http.StatusOK, `[]`)

	var h1, h2 backlog.ResponseHeader
	_, err := c.Wiki.List(t.Context(), "PRJ", c.Option.CaptureHeader(&h1), c.Option.CaptureHeader(&h2))

	require.NoError(t, err)
	assert.Equal(t, "ok", h1.Get("X-Test"))
	assert.Equal(t, "ok", h2.Get("X-Test"))
}

func TestOptionService_CaptureHeader_redirect(t *testing.T) {
	t.Parallel()

	errDoer := errors.New("http client error")

	respond := func(status int, header http.Header) *http.Response {
		return &http.Response{StatusCode: status, Header: header, Body: http.NoBody}
	}
	// The icon of user 1 is redirected twice. last returns the last response.
	newClient := func(t *testing.T, last func() (*http.Response, error)) *backlog.Client {
		t.Helper()

		c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
			switch req.URL.String() {
			case "https://example.backlog.com/api/v2/users/1/icon":
				return respond(http.StatusSeeOther, http.Header{
					"Location":              {"https://apps.example.com/icon"},
					"X-Ratelimit-Limit":     {"60"},
					"X-Ratelimit-Remaining": {"59"},
					"X-Ratelimit-Reset":     {"1735689600"},
				}), nil
			case "https://apps.example.com/icon":
				return respond(http.StatusFound, http.Header{"Location": {"https://cdn.example.com/icon.png"}}), nil
			case "https://cdn.example.com/icon.png":
				return last()
			default:
				return respond(http.StatusOK, http.Header{"X-Test": {"ok"}}), nil
			}
		})))
		require.NoError(t, err)
		return c
	}

	cases := map[string]struct {
		last        func() (*http.Response, error)
		wantETags   []string
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			last: func() (*http.Response, error) {
				return respond(http.StatusOK, http.Header{"Etag": {"a"}}), nil
			},
			wantETags:   []string{"", "a"},
			assertError: assert.NoError,
		},
		"error-response": {
			last: func() (*http.Response, error) {
				return respond(http.StatusNotFound, http.Header{"Etag": {"b"}}), nil
			},
			wantETags:   []string{"", "b"},
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-client": {
			last:        func() (*http.Response, error) { return nil, errDoer },
			wantETags:   []string{""},
			assertError: mock.ErrorIs(errDoer),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := newClient(t, tc.last)

			var h backlog.ResponseHeader
			f, err := c.User.Icon(t.Context(), 1, c.Option.CaptureHeader(&h))
			tc.assertError(t, err)
			if f != nil {
				defer f.Body.Close()
			}

			assert.Equal(t, "https://apps.example.com/icon", h.Get("Location"))
			if rl := h.RateLimitStatus(); assert.NotNil(t, rl) {
				assert.Equal(t, 59, rl.Remaining)
			}
			var etags []string
			for _, r := range h.Redirects {
				etags = append(etags, r.Get("ETag"))
			}
			assert.Equal(t, tc.wantETags, etags)

			// A call that is not redirected replaces all that h held.
			f, err = c.User.Icon(t.Context(), 2, c.Option.CaptureHeader(&h))
			require.NoError(t, err)
			defer f.Body.Close()
			assert.Equal(t, http.Header{"X-Test": {"ok"}}, h.Header)
			assert.Nil(t, h.Redirects)
		})
	}
}

func TestOptionService_CaptureHeader_nil(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient(
		"https://example.backlog.com", "apiKey",
		backlog.WithDoer(mock.NewDoer(t, mock.NewUnexpectedDoFunc(t))),
	)
	require.NoError(t, err)

	_, err = c.Wiki.List(t.Context(), "PRJ", c.Option.CaptureHeader(nil))

	var ve *backlog.ValidationError
	require.ErrorAs(t, err, &ve)
	assert.Equal(t, "h", ve.Target())
	assert.Equal(t, "CaptureHeader: invalid h: must not be nil", ve.Message())
}

// TestOptionService_CaptureHeader_everyMethod checks that every method passes the option
// down to the HTTP call. The headers are stored before the body is decoded,
// so the body of the response does not matter.
func TestOptionService_CaptureHeader_everyMethod(t *testing.T) {
	t.Parallel()

	for name, call := range everyMethod(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := newHeaderClient(t, http.StatusOK, `{}`)

			var h backlog.ResponseHeader
			call(c, c.Option.CaptureHeader(&h))

			assert.Equal(t, "ok", h.Get("X-Test"))
		})
	}
}

// newJSONClient returns a Client whose responses have the status code and
// body given. Unlike newHeaderClient, it reads the request body first, so
// that uploads finish.
func newJSONClient(t *testing.T, statusCode int, body string) *backlog.Client {
	t.Helper()

	c, err := backlog.NewClient(
		"https://example.backlog.com", "apiKey",
		backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
			if req.Body != nil {
				_, _ = io.Copy(io.Discard, req.Body)
			}
			resp := mock.NewErrorResponse(statusCode, body)
			resp.Header = http.Header{}
			return resp, nil
		})),
	)
	require.NoError(t, err)

	return c
}

func TestOptionService_CaptureRawJSON(t *testing.T) {
	t.Parallel()

	body := `[{"id":1,"name":"Home","newKey":"value"}]`
	c := newJSONClient(t, http.StatusOK, body)

	var raw json.RawMessage
	wikis, err := c.Wiki.List(t.Context(), "PRJ", c.Wiki.Option.WithKeyword("design"), c.Option.CaptureRawJSON(&raw))

	require.NoError(t, err)
	require.Len(t, wikis, 1)
	assert.Equal(t, "Home", wikis[0].Name)
	assert.JSONEq(t, body, string(raw))
}

func TestOptionService_CaptureRawJSON_errorResponse(t *testing.T) {
	t.Parallel()

	c := newJSONClient(t, http.StatusNotFound, `{"errors":[{"message":"No project.","code":6,"moreInfo":""}]}`)

	// The errors are in the returned error, so the body is not stored, and
	// the call sets raw to nil.
	var raw json.RawMessage
	opt := c.Option.CaptureRawJSON(&raw)
	raw = json.RawMessage(`"stale"`)
	_, err := c.Wiki.List(t.Context(), "PRJ", opt)

	mock.ErrorAs[*backlog.APIResponseError]()(t, err)
	assert.Nil(t, raw)
}

// The access token is obtained before the request is sent. When that fails, no
// response is received, so the call sets raw to nil.
func TestOptionService_CaptureRawJSON_accessTokenError(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewOAuthClient(
		"https://example.backlog.com",
		func(context.Context) (string, error) { return "", errors.New("refresh failed") },
		backlog.WithDoer(mock.NewDoer(t, mock.NewUnexpectedDoFunc(t))),
	)
	require.NoError(t, err)

	var raw json.RawMessage
	opt := c.Option.CaptureRawJSON(&raw)
	raw = json.RawMessage(`"stale"`)
	_, err = c.Wiki.List(t.Context(), "PRJ", opt)

	require.EqualError(t, err, "backlog: failed to get the access token: refresh failed")
	assert.Nil(t, raw)
}

// Creating the option sets raw to nil, so raw does not keep the JSON of a
// previous call even when the method rejects its arguments or options.
func TestOptionService_CaptureRawJSON_clear(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient(
		"https://example.backlog.com", "apiKey",
		backlog.WithDoer(mock.NewDoer(t, mock.NewUnexpectedDoFunc(t))),
	)
	require.NoError(t, err)

	raw := json.RawMessage(`"stale"`)
	opt := c.Option.CaptureRawJSON(&raw)
	assert.Nil(t, raw)

	_, err = c.Wiki.List(t.Context(), "", opt)

	mock.ErrorAs[*backlog.ValidationError]()(t, err)
	assert.Nil(t, raw)
}

func TestOptionService_CaptureRawJSON_twice(t *testing.T) {
	t.Parallel()

	c := newJSONClient(t, http.StatusOK, `[]`)

	var raw1, raw2 json.RawMessage
	_, err := c.Wiki.List(t.Context(), "PRJ", c.Option.CaptureRawJSON(&raw1), c.Option.CaptureRawJSON(&raw2))

	require.NoError(t, err)
	assert.JSONEq(t, `[]`, string(raw1))
	assert.JSONEq(t, `[]`, string(raw2))
}

func TestOptionService_CaptureRawJSON_nil(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient(
		"https://example.backlog.com", "apiKey",
		backlog.WithDoer(mock.NewDoer(t, mock.NewUnexpectedDoFunc(t))),
	)
	require.NoError(t, err)

	_, err = c.Wiki.List(t.Context(), "PRJ", c.Option.CaptureRawJSON(nil))

	var ve *backlog.ValidationError
	require.ErrorAs(t, err, &ve)
	assert.Equal(t, "raw", ve.Target())
	assert.Equal(t, "CaptureRawJSON: invalid raw: must not be nil", ve.Message())
}

// TestOptionService_CaptureRawJSON_everyMethod checks that every method passes
// the option down to the HTTP call, and that the methods that decode no JSON
// set raw to nil.
func TestOptionService_CaptureRawJSON_everyMethod(t *testing.T) {
	t.Parallel()

	// noJSON are the methods that decode no JSON: the downloads, and the
	// methods whose response carries no data.
	noJSON := map[string]bool{
		"Document.Attachment.Download":    true,
		"Document.Tag.Remove":             true,
		"Issue.Attachment.Download":       true,
		"Issue.Star.Add":                  true,
		"Issue.Star.Remove":               true,
		"Notification.MarkAsRead":         true,
		"Project.Icon":                    true,
		"Project.SharedFile.Download":     true,
		"PullRequest.Attachment.Download": true,
		"PullRequest.Star.Add":            true,
		"PullRequest.Star.Remove":         true,
		"Space.Icon":                      true,
		"Star.Add":                        true,
		"Star.Remove":                     true,
		"Team.Icon":                       true,
		"User.Icon":                       true,
		"Watching.MarkAsRead":             true,
		"Wiki.Attachment.Download":        true,
		"Wiki.Star.Add":                   true,
		"Wiki.Star.Remove":                true,
	}

	for name, call := range everyMethod(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := newJSONClient(t, http.StatusOK, `{}`)

			// raw has a value before the call, to check that the call replaces it.
			var raw json.RawMessage
			opt := c.Option.CaptureRawJSON(&raw)
			raw = json.RawMessage(`"stale"`)
			call(c, opt)

			if noJSON[name] {
				assert.Nil(t, raw)
			} else {
				assert.JSONEq(t, `{}`, string(raw))
			}
		})
	}
}

// everyMethod returns a call of every method of the Client, by name, that
// passes opts to the method and ignores its results.
func everyMethod(t *testing.T) map[string]func(c *backlog.Client, opts ...backlog.RequestOption) {
	return map[string]func(c *backlog.Client, opts ...backlog.RequestOption){
		"Document.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.Document.All(t.Context(), 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"Document.Attachment.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.Attachment.Add(t.Context(), "doc", "f.txt", strings.NewReader("x"), opts...)
		},
		"Document.Attachment.Download": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.Attachment.Download(t.Context(), "doc", 1, opts...)
		},
		"Document.Comment.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.Comment.List(t.Context(), "doc", opts...)
		},
		"Document.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.Count(t.Context(), "PRJ", opts...)
		},
		"Document.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.Create(t.Context(), 1, opts...)
		},
		"Document.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.Delete(t.Context(), "doc", opts...)
		},
		"Document.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.List(t.Context(), opts...)
		},
		"Document.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.One(t.Context(), "doc", opts...)
		},
		"Document.Tag.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.Tag.Add(t.Context(), "doc", []string{"tag"}, opts...)
		},
		"Document.Tag.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Document.Tag.Remove(t.Context(), "doc", []string{"tag"}, opts...)
		},
		"Document.Tree": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.Tree(t.Context(), "PRJ", opts...)
		},
		"Document.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.Update(t.Context(), "doc", c.Document.Option.WithTitle("t"), opts...)
		},
		"Document.UpdateContent": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Document.UpdateContent(t.Context(), "doc", "content", opts...)
		},
		"Issue.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.Issue.All(t.Context(), 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"Issue.Attachment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Attachment.Delete(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Attachment.Download": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Attachment.Download(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Attachment.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Attachment.List(t.Context(), "PRJ-1", opts...)
		},
		"Issue.Comment.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.Issue.Comment.All(t.Context(), "PRJ-1", 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"Issue.Comment.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Add(t.Context(), "PRJ-1", "text", opts...)
		},
		"Issue.Comment.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Count(t.Context(), "PRJ-1", opts...)
		},
		"Issue.Comment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Delete(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Comment.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.List(t.Context(), "PRJ-1", opts...)
		},
		"Issue.Comment.Notifications": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Notifications(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Comment.Notify": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Notify(t.Context(), "PRJ-1", 1, []int{1}, opts...)
		},
		"Issue.Comment.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.One(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Comment.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Update(t.Context(), "PRJ-1", 1, "text", opts...)
		},
		"Issue.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Count(t.Context(), opts...)
		},
		"Issue.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Create(t.Context(), 1, "text", 1, 1, opts...)
		},
		"Issue.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Delete(t.Context(), "PRJ-1", opts...)
		},
		"Issue.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.List(t.Context(), opts...)
		},
		"Issue.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.One(t.Context(), "PRJ-1", opts...)
		},
		"Issue.Participants": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Participants(t.Context(), "PRJ-1", opts...)
		},
		"Issue.RelatedIssue.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.RelatedIssue.Add(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.RelatedIssue.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.RelatedIssue.List(t.Context(), "PRJ-1", opts...)
		},
		"Issue.RelatedIssue.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.RelatedIssue.Remove(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.SharedFile.Link": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.SharedFile.Link(t.Context(), "PRJ-1", []int{1}, opts...)
		},
		"Issue.SharedFile.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.SharedFile.List(t.Context(), "PRJ-1", opts...)
		},
		"Issue.SharedFile.Unlink": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.SharedFile.Unlink(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Star.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Issue.Star.Add(t.Context(), 1, opts...)
		},
		"Issue.Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Issue.Star.Remove(t.Context(), 1, opts...)
		},
		"Issue.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Update(t.Context(), "PRJ-1", c.Issue.Option.WithSummary("summary"), opts...)
		},
		"Notification.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.Notification.All(t.Context(), 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"Notification.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Notification.Count(t.Context(), opts...)
		},
		"Notification.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Notification.List(t.Context(), opts...)
		},
		"Notification.MarkAsRead": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Notification.MarkAsRead(t.Context(), 1, opts...)
		},
		"Notification.ResetUnreadCount": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Notification.ResetUnreadCount(t.Context(), opts...)
		},
		"Priority.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Priority.List(t.Context(), opts...)
		},
		"Project.Activity.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.Project.Activity.All(t.Context(), "PRJ", 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"Project.Activity.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Activity.List(t.Context(), "PRJ", opts...)
		},
		"Project.Category.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Category.Create(t.Context(), "PRJ", "text", opts...)
		},
		"Project.Category.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Category.Delete(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Category.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Category.List(t.Context(), "PRJ", opts...)
		},
		"Project.Category.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Category.Update(t.Context(), "PRJ", 1, "text", opts...)
		},
		"Project.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Create(t.Context(), "PRJ", "text", opts...)
		},
		"Project.CustomField.AddListItem": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.AddListItem(t.Context(), "PRJ", 1, "text", opts...)
		},
		"Project.CustomField.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.Create(t.Context(), "PRJ", backlog.CustomFieldTypeText, "text", opts...)
		},
		"Project.CustomField.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.Delete(t.Context(), "PRJ", 1, opts...)
		},
		"Project.CustomField.DeleteListItem": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.DeleteListItem(t.Context(), "PRJ", 1, 1, opts...)
		},
		"Project.CustomField.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.List(t.Context(), "PRJ", opts...)
		},
		"Project.CustomField.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.Update(t.Context(), "PRJ", 1, c.Project.CustomField.Option.WithName("name"), opts...)
		},
		"Project.CustomField.UpdateListItem": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.UpdateListItem(t.Context(), "PRJ", 1, 1, "text", opts...)
		},
		"Project.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Delete(t.Context(), "PRJ", opts...)
		},
		"Project.DiskUsage": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.DiskUsage(t.Context(), "PRJ", opts...)
		},
		"Project.Icon": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Icon(t.Context(), "PRJ", opts...)
		},
		"Project.IssueType.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.IssueType.Create(t.Context(), "PRJ", "text", "#e30000", opts...)
		},
		"Project.IssueType.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.IssueType.Delete(t.Context(), "PRJ", 1, 1, opts...)
		},
		"Project.IssueType.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.IssueType.List(t.Context(), "PRJ", opts...)
		},
		"Project.IssueType.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.IssueType.Update(t.Context(), "PRJ", 1, c.Project.IssueType.Option.WithName("name"), opts...)
		},
		"Project.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.List(t.Context(), opts...)
		},
		"Project.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.One(t.Context(), "PRJ", opts...)
		},
		"Project.SharedFile.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.Project.SharedFile.All(t.Context(), "PRJ", "/", 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"Project.SharedFile.Download": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.SharedFile.Download(t.Context(), "PRJ", 1, opts...)
		},
		"Project.SharedFile.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.SharedFile.List(t.Context(), "PRJ", "text", opts...)
		},
		"Project.Status.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Status.Create(t.Context(), "PRJ", "text", "#e30000", opts...)
		},
		"Project.Status.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Status.Delete(t.Context(), "PRJ", 1, 1, opts...)
		},
		"Project.Status.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Status.List(t.Context(), "PRJ", opts...)
		},
		"Project.Status.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Status.Update(t.Context(), "PRJ", 1, c.Project.Status.Option.WithName("name"), opts...)
		},
		"Project.Status.UpdateOrder": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Status.UpdateOrder(t.Context(), "PRJ", []int{1}, opts...)
		},
		"Project.Team.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Team.Add(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Team.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Team.List(t.Context(), "PRJ", opts...)
		},
		"Project.Team.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Team.Remove(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Update(t.Context(), "PRJ", c.Project.Option.WithName("name"), opts...)
		},
		"Project.User.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.Add(t.Context(), "PRJ", 1, opts...)
		},
		"Project.User.AddAdmin": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.AddAdmin(t.Context(), "PRJ", 1, opts...)
		},
		"Project.User.Admins": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.Admins(t.Context(), "PRJ", opts...)
		},
		"Project.User.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.List(t.Context(), "PRJ", opts...)
		},
		"Project.User.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.Remove(t.Context(), "PRJ", 1, opts...)
		},
		"Project.User.RemoveAdmin": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.RemoveAdmin(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Version.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Version.Create(t.Context(), "PRJ", "text", opts...)
		},
		"Project.Version.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Version.Delete(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Version.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Version.List(t.Context(), "PRJ", opts...)
		},
		"Project.Version.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Version.Update(t.Context(), "PRJ", 1, c.Project.Version.Option.WithName("name"), opts...)
		},
		"Project.Webhook.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Webhook.Create(t.Context(), "PRJ", "text", "text", opts...)
		},
		"Project.Webhook.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Webhook.Delete(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Webhook.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Webhook.List(t.Context(), "PRJ", opts...)
		},
		"Project.Webhook.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Webhook.One(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Webhook.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Webhook.Update(t.Context(), "PRJ", 1, c.Project.Webhook.Option.WithName("name"), opts...)
		},
		"PullRequest.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.PullRequest.All(t.Context(), "PRJ", "repo", 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"PullRequest.Attachment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Attachment.Delete(t.Context(), "PRJ", "repo", 1, 1, opts...)
		},
		"PullRequest.Attachment.Download": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Attachment.Download(t.Context(), "PRJ", "repo", 1, 1, opts...)
		},
		"PullRequest.Attachment.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Attachment.List(t.Context(), "PRJ", "repo", 1, opts...)
		},
		"PullRequest.Comment.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.PullRequest.Comment.All(t.Context(), "PRJ", "repo", 1, 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"PullRequest.Comment.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Comment.Add(t.Context(), "PRJ", "repo", 1, "text", opts...)
		},
		"PullRequest.Comment.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Comment.Count(t.Context(), "PRJ", "repo", 1, opts...)
		},
		"PullRequest.Comment.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Comment.List(t.Context(), "PRJ", "repo", 1, opts...)
		},
		"PullRequest.Comment.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Comment.Update(t.Context(), "PRJ", "repo", 1, 1, "text", opts...)
		},
		"PullRequest.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Count(t.Context(), "PRJ", "repo", opts...)
		},
		"PullRequest.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Create(t.Context(), "PRJ", "repo", "text", "text", "text", "text", opts...)
		},
		"PullRequest.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.List(t.Context(), "PRJ", "repo", opts...)
		},
		"PullRequest.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.One(t.Context(), "PRJ", "repo", 1, opts...)
		},
		"PullRequest.Star.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.PullRequest.Star.Add(t.Context(), 1, opts...)
		},
		"PullRequest.Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.PullRequest.Star.Remove(t.Context(), 1, opts...)
		},
		"PullRequest.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Update(t.Context(), "PRJ", "repo", 1, c.PullRequest.Option.WithSummary("summary"), opts...)
		},
		"RateLimit.Info": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.RateLimit.Info(t.Context(), opts...)
		},
		"RecentlyViewed.AddIssue": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.RecentlyViewed.AddIssue(t.Context(), "PRJ-1", opts...)
		},
		"RecentlyViewed.AddWiki": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.RecentlyViewed.AddWiki(t.Context(), 1, opts...)
		},
		"RecentlyViewed.AllIssues": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.RecentlyViewed.AllIssues(t.Context(), 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"RecentlyViewed.AllProjects": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.RecentlyViewed.AllProjects(t.Context(), 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"RecentlyViewed.AllWikis": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.RecentlyViewed.AllWikis(t.Context(), 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"RecentlyViewed.Issues": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.RecentlyViewed.Issues(t.Context(), opts...)
		},
		"RecentlyViewed.Projects": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.RecentlyViewed.Projects(t.Context(), opts...)
		},
		"RecentlyViewed.Wikis": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.RecentlyViewed.Wikis(t.Context(), opts...)
		},
		"GitRepository.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.GitRepository.List(t.Context(), "PRJ", opts...)
		},
		"GitRepository.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.GitRepository.One(t.Context(), "PRJ", "repo", opts...)
		},
		"Resolution.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Resolution.List(t.Context(), opts...)
		},
		"Space.Activity.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.Space.Activity.All(t.Context(), 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"Space.Activity.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Activity.List(t.Context(), opts...)
		},
		"Space.Activity.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Activity.One(t.Context(), 1, opts...)
		},
		"Space.Attachment.Upload": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Attachment.Upload(t.Context(), "file.txt", strings.NewReader("data"), opts...)
		},
		"Space.DiskUsage": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.DiskUsage(t.Context(), opts...)
		},
		"Space.Icon": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Icon(t.Context(), opts...)
		},
		"Space.Info": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Info(t.Context(), opts...)
		},
		"Space.Licence": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Licence(t.Context(), opts...)
		},
		"Space.Notification": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Notification(t.Context(), opts...)
		},
		"Space.UpdateNotification": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.UpdateNotification(t.Context(), "text", opts...)
		},
		"Star.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Star.Add(t.Context(), c.Star.Option.WithIssueID(1), opts...)
		},
		"Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Star.Remove(t.Context(), 1, opts...)
		},
		"User.Activity.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.User.Activity.All(t.Context(), 1, 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"User.Activity.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.Activity.List(t.Context(), 1, opts...)
		},
		"Team.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.Team.All(t.Context(), 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"Team.Icon": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Team.Icon(t.Context(), 1, opts...)
		},
		"Team.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Team.List(t.Context(), opts...)
		},
		"Team.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Team.One(t.Context(), 1, opts...)
		},
		"User.Icon": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.Icon(t.Context(), 1, opts...)
		},
		"User.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.List(t.Context(), opts...)
		},
		"User.Me": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.Me(t.Context(), opts...)
		},
		"User.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.One(t.Context(), 1, opts...)
		},
		"User.Star.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.User.Star.All(t.Context(), 1, 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"User.Star.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.Star.Count(t.Context(), 1, opts...)
		},
		"User.Star.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.Star.List(t.Context(), 1, opts...)
		},
		"Watching.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.Watching.All(t.Context(), 1, 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"Watching.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.Add(t.Context(), "PRJ-1", opts...)
		},
		"Watching.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.Count(t.Context(), 1, opts...)
		},
		"Watching.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.Delete(t.Context(), 1, opts...)
		},
		"Watching.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.List(t.Context(), 1, opts...)
		},
		"Watching.MarkAsRead": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Watching.MarkAsRead(t.Context(), 1, opts...)
		},
		"Watching.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.One(t.Context(), 1, opts...)
		},
		"Watching.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.Update(t.Context(), 1, "text", opts...)
		},
		"Wiki.Attachment.Attach": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Attachment.Attach(t.Context(), 1, []int{1}, opts...)
		},
		"Wiki.Attachment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Attachment.Delete(t.Context(), 1, 1, opts...)
		},
		"Wiki.Attachment.Download": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Attachment.Download(t.Context(), 1, 1, opts...)
		},
		"Wiki.Attachment.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Attachment.List(t.Context(), 1, opts...)
		},
		"Wiki.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Count(t.Context(), "PRJ", opts...)
		},
		"Wiki.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Create(t.Context(), 1, "text", "text", opts...)
		},
		"Wiki.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Delete(t.Context(), 1, opts...)
		},
		"Wiki.History.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.Wiki.History.All(t.Context(), 1, 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"Wiki.History.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.History.List(t.Context(), 1, opts...)
		},
		"Wiki.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.List(t.Context(), "PRJ", opts...)
		},
		"Wiki.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.One(t.Context(), 1, opts...)
		},
		"Wiki.SharedFile.Link": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.SharedFile.Link(t.Context(), 1, []int{1}, opts...)
		},
		"Wiki.SharedFile.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.SharedFile.List(t.Context(), 1, opts...)
		},
		"Wiki.SharedFile.Unlink": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.SharedFile.Unlink(t.Context(), 1, 1, opts...)
		},
		"Wiki.Star.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Wiki.Star.Add(t.Context(), 1, opts...)
		},
		"Wiki.Star.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Star.List(t.Context(), 1, opts...)
		},
		"Wiki.Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Wiki.Star.Remove(t.Context(), 1, opts...)
		},
		"Wiki.Tags": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Tags(t.Context(), "PRJ", opts...)
		},
		"Wiki.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Update(t.Context(), 1, c.Wiki.Option.WithName("name"), opts...)
		},
	}
}

func TestActivityOptionService(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := c.User.Activity.Option

	// --- Integer options ------------------------------------------------------------
	t.Run("integer-options", func(t *testing.T) {
		cases := map[string]struct {
			option    backlog.RequestOption
			key       string
			wantValue int
		}{
			"with-query-min-id": {
				option:    o.WithIDAfter(5),
				key:       option.ParamMinID.Value(),
				wantValue: 5,
			},
			"with-query-max-id": {
				option:    o.WithIDBefore(10),
				key:       option.ParamMaxID.Value(),
				wantValue: 10,
			},
			"with-query-min-id-real-activity-id": {
				option:    o.WithIDAfter(123456789),
				key:       option.ParamMinID.Value(),
				wantValue: 123456789,
			},
			"with-query-max-id-real-activity-id": {
				option:    o.WithIDBefore(123456789),
				key:       option.ParamMaxID.Value(),
				wantValue: 123456789,
			},
			"with-query-count": {
				option:    o.WithCount(25),
				key:       option.ParamCount.Value(),
				wantValue: 25,
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				require.Nil(t, tc.option.Check())

				query := url.Values{}
				err := tc.option.Set(query)
				require.NoError(t, err)
				assert.Equal(t, strconv.Itoa(tc.wantValue), query.Get(tc.key))
			})
		}
	})

	// --- Enum options ---------------------------------------------------------------
	t.Run("enum-options", func(t *testing.T) {
		cases := map[string]struct {
			option    backlog.RequestOption
			key       string
			wantValue string
		}{
			"with-query-order-asc": {
				option:    o.WithOrder(backlog.OrderAsc),
				key:       option.ParamOrder.Value(),
				wantValue: string(backlog.OrderAsc),
			},
			"with-query-order-desc": {
				option:    o.WithOrder(backlog.OrderDesc),
				key:       option.ParamOrder.Value(),
				wantValue: string(backlog.OrderDesc),
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				query := url.Values{}
				err := tc.option.Set(query)
				require.NoError(t, err)
				assert.Equal(t, tc.wantValue, query.Get(tc.key))
			})
		}
	})

	// --- Special options -------------------------------------------------------------
	t.Run("special-options", func(t *testing.T) {
		cases := map[string]struct {
			option    backlog.RequestOption
			key       string
			wantValue []int
		}{
			"with-query-activity-type-ids": {
				option:    o.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated, backlog.ActivityTypeIssueCommented}),
				key:       option.ParamActivityTypeIDs.Value(),
				wantValue: []int{1, 2, 3},
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				query := url.Values{}
				err := tc.option.Set(query)
				require.NoError(t, err)

				expected := make([]string, len(tc.wantValue))
				for i, v := range tc.wantValue {
					expected[i] = strconv.Itoa(v)
				}

				values := (query)[tc.key]
				assert.Equal(t, expected, values)
			})
		}
	})
}

func TestRequestOption_Check(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := c.User.Activity.Option

	t.Run("valid-returns-nil", func(t *testing.T) {
		t.Parallel()
		opt := o.WithCount(20)
		assert.Nil(t, opt.Check())
	})

	t.Run("invalid-returns-ValidationError", func(t *testing.T) {
		t.Parallel()
		// count=0 is invalid; Check() should propagate the ValidationError
		opt := o.WithCount(0)
		ve := opt.Check()
		require.NotNil(t, ve)
		assert.NotEmpty(t, ve.Target())
		assert.NotEmpty(t, ve.Message())
	})
}

// failingCheckOption is a custom RequestOption whose Check always returns a ValidationError.
// It is used to verify that toInnerOption correctly wraps option.Check() in CheckFunc,
// propagating the error through the internal pipeline back to the caller as a *ValidationError.
type failingCheckOption struct {
	key string
}

func (o *failingCheckOption) Type() string { return o.key }
func (o *failingCheckOption) Key() string  { return o.key }
func (o *failingCheckOption) Check() *backlog.ValidationError {
	return backlog.NewValidationError(o.key, "always fails")
}
func (o *failingCheckOption) Set(url.Values) error { return nil }

// failingSetOption is a custom RequestOption whose Set always returns mock.ErrSetFailed.
// It is used to verify that a method returns the error of Set without sending a request.
type failingSetOption struct {
	key string
}

func (o *failingSetOption) Type() string                    { return o.key }
func (o *failingSetOption) Key() string                     { return o.key }
func (o *failingSetOption) Check() *backlog.ValidationError { return nil }
func (o *failingSetOption) Set(url.Values) error            { return mock.ErrSetFailed }

// untypedOption is a custom RequestOption with an empty Type, which sends a
// parameter that a method does not list. Its Key is key, which may be empty.
type untypedOption struct {
	key   string
	param string
	value string
}

func (o *untypedOption) Type() string                    { return "" }
func (o *untypedOption) Key() string                     { return o.key }
func (o *untypedOption) Check() *backlog.ValidationError { return nil }
func (o *untypedOption) Set(v url.Values) error          { v.Add(o.param, o.value); return nil }

func TestRequestOption_emptyTypeAndKey(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		opts        []backlog.RequestOption
		want        []string
		assertError assert.ErrorAssertionFunc
	}{
		"empty-type-not-checked-against-the-method": {
			opts: []backlog.RequestOption{&untypedOption{key: "extra", param: "extra", value: "a"}},
			want: []string{"a"},
		},
		"empty-key-not-checked-for-duplicates": {
			opts: []backlog.RequestOption{
				&untypedOption{param: "extra", value: "a"},
				&untypedOption{param: "extra", value: "b"},
			},
			want: []string{"a", "b"},
		},
		"same-key-duplicate": {
			opts: []backlog.RequestOption{
				&untypedOption{key: "extra", param: "extra", value: "a"},
				&untypedOption{key: "extra", param: "extra", value: "b"},
			},
			assertError: mock.ErrorAs[*backlog.DuplicateOptionError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got url.Values
			c, err := backlog.NewClient(
				"https://example.backlog.com", "apiKey",
				backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
					got = req.URL.Query()
					return mock.NewResponse("[]"), nil
				})),
			)
			require.NoError(t, err)

			_, err = c.Wiki.List(t.Context(), "PRJ", tc.opts...)

			if tc.assertError != nil {
				tc.assertError(t, err)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got["extra"])
		})
	}
}

// TestRequestOption_methodsWithoutAPIOptions checks that every method that
// accepts no option of this package takes options, and rejects an option of
// this package and a nil option without sending a request.
func TestRequestOption_methodsWithoutAPIOptions(t *testing.T) {
	t.Parallel()

	methods := map[string]func(c *backlog.Client, opts ...backlog.RequestOption) error{
		"Document.Attachment.Add": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Document.Attachment.Add(t.Context(), "doc", "f.txt", strings.NewReader("x"), opts...)
			return err
		},
		"Document.Attachment.Download": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Document.Attachment.Download(t.Context(), "doc", 1, opts...)
			return err
		},
		"Document.Comment.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Document.Comment.List(t.Context(), "doc", opts...)
			return err
		},
		"Document.Count": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Document.Count(t.Context(), "PRJ", opts...)
			return err
		},
		"Document.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Document.Delete(t.Context(), "doc", opts...)
			return err
		},
		"Document.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Document.One(t.Context(), "doc", opts...)
			return err
		},
		"Document.Tag.Add": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Document.Tag.Add(t.Context(), "doc", []string{"tag"}, opts...)
			return err
		},
		"Document.Tag.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			err := c.Document.Tag.Remove(t.Context(), "doc", []string{"tag"}, opts...)
			return err
		},
		"Document.Tree": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Document.Tree(t.Context(), "PRJ", opts...)
			return err
		},
		"Document.UpdateContent": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Document.UpdateContent(t.Context(), "doc", "content", opts...)
			return err
		},
		"Issue.Attachment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.Attachment.Delete(t.Context(), "PRJ-1", 1, opts...)
			return err
		},
		"Issue.Attachment.Download": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.Attachment.Download(t.Context(), "PRJ-1", 1, opts...)
			return err
		},
		"Issue.Attachment.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.Attachment.List(t.Context(), "PRJ-1", opts...)
			return err
		},
		"Issue.Comment.Count": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.Comment.Count(t.Context(), "PRJ-1", opts...)
			return err
		},
		"Issue.Comment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.Comment.Delete(t.Context(), "PRJ-1", 1, opts...)
			return err
		},
		"Issue.Comment.Notifications": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.Comment.Notifications(t.Context(), "PRJ-1", 1, opts...)
			return err
		},
		"Issue.Comment.Notify": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.Comment.Notify(t.Context(), "PRJ-1", 1, []int{1}, opts...)
			return err
		},
		"Issue.Comment.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.Comment.One(t.Context(), "PRJ-1", 1, opts...)
			return err
		},
		"Issue.Comment.Update": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.Comment.Update(t.Context(), "PRJ-1", 1, "text", opts...)
			return err
		},
		"Issue.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.Delete(t.Context(), "PRJ-1", opts...)
			return err
		},
		"Issue.Participants": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.Participants(t.Context(), "PRJ-1", opts...)
			return err
		},
		"Issue.RelatedIssue.Add": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.RelatedIssue.Add(t.Context(), "PRJ-1", 1, opts...)
			return err
		},
		"Issue.RelatedIssue.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.RelatedIssue.List(t.Context(), "PRJ-1", opts...)
			return err
		},
		"Issue.RelatedIssue.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.RelatedIssue.Remove(t.Context(), "PRJ-1", 1, opts...)
			return err
		},
		"Issue.SharedFile.Link": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.SharedFile.Link(t.Context(), "PRJ-1", []int{1}, opts...)
			return err
		},
		"Issue.SharedFile.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.SharedFile.List(t.Context(), "PRJ-1", opts...)
			return err
		},
		"Issue.SharedFile.Unlink": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Issue.SharedFile.Unlink(t.Context(), "PRJ-1", 1, opts...)
			return err
		},
		"Issue.Star.Add": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			return c.Issue.Star.Add(t.Context(), 1, opts...)
		},
		"Issue.Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			return c.Issue.Star.Remove(t.Context(), 1, opts...)
		},
		"Notification.MarkAsRead": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			return c.Notification.MarkAsRead(t.Context(), 1, opts...)
		},
		"Notification.ResetUnreadCount": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Notification.ResetUnreadCount(t.Context(), opts...)
			return err
		},
		"Priority.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Priority.List(t.Context(), opts...)
			return err
		},
		"Project.Category.Create": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Category.Create(t.Context(), "PRJ", "text", opts...)
			return err
		},
		"Project.Category.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Category.Delete(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"Project.Category.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Category.List(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.Category.Update": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Category.Update(t.Context(), "PRJ", 1, "text", opts...)
			return err
		},
		"Project.CustomField.AddListItem": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.CustomField.AddListItem(t.Context(), "PRJ", 1, "text", opts...)
			return err
		},
		"Project.CustomField.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.CustomField.Delete(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"Project.CustomField.DeleteListItem": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.CustomField.DeleteListItem(t.Context(), "PRJ", 1, 1, opts...)
			return err
		},
		"Project.CustomField.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.CustomField.List(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.CustomField.UpdateListItem": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.CustomField.UpdateListItem(t.Context(), "PRJ", 1, 1, "text", opts...)
			return err
		},
		"Project.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Delete(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.DiskUsage": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.DiskUsage(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.Icon": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Icon(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.IssueType.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.IssueType.Delete(t.Context(), "PRJ", 1, 1, opts...)
			return err
		},
		"Project.IssueType.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.IssueType.List(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.One(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.SharedFile.Download": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.SharedFile.Download(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"Project.Status.Create": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Status.Create(t.Context(), "PRJ", "text", "#e30000", opts...)
			return err
		},
		"Project.Status.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Status.Delete(t.Context(), "PRJ", 1, 1, opts...)
			return err
		},
		"Project.Status.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Status.List(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.Status.UpdateOrder": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Status.UpdateOrder(t.Context(), "PRJ", []int{1}, opts...)
			return err
		},
		"Project.Team.Add": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Team.Add(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"Project.Team.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Team.List(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.Team.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Team.Remove(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"Project.User.Add": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.User.Add(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"Project.User.AddAdmin": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.User.AddAdmin(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"Project.User.Admins": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.User.Admins(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.User.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.User.Remove(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"Project.User.RemoveAdmin": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.User.RemoveAdmin(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"Project.Version.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Version.Delete(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"Project.Version.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Version.List(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.Webhook.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Webhook.Delete(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"Project.Webhook.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Webhook.List(t.Context(), "PRJ", opts...)
			return err
		},
		"Project.Webhook.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Project.Webhook.One(t.Context(), "PRJ", 1, opts...)
			return err
		},
		"PullRequest.Attachment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.PullRequest.Attachment.Delete(t.Context(), "PRJ", "repo", 1, 1, opts...)
			return err
		},
		"PullRequest.Attachment.Download": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.PullRequest.Attachment.Download(t.Context(), "PRJ", "repo", 1, 1, opts...)
			return err
		},
		"PullRequest.Attachment.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.PullRequest.Attachment.List(t.Context(), "PRJ", "repo", 1, opts...)
			return err
		},
		"PullRequest.Comment.Count": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.PullRequest.Comment.Count(t.Context(), "PRJ", "repo", 1, opts...)
			return err
		},
		"PullRequest.Comment.Update": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.PullRequest.Comment.Update(t.Context(), "PRJ", "repo", 1, 1, "text", opts...)
			return err
		},
		"PullRequest.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.PullRequest.One(t.Context(), "PRJ", "repo", 1, opts...)
			return err
		},
		"PullRequest.Star.Add": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			return c.PullRequest.Star.Add(t.Context(), 1, opts...)
		},
		"PullRequest.Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			return c.PullRequest.Star.Remove(t.Context(), 1, opts...)
		},
		"RateLimit.Info": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.RateLimit.Info(t.Context(), opts...)
			return err
		},
		"RecentlyViewed.AddIssue": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.RecentlyViewed.AddIssue(t.Context(), "PRJ-1", opts...)
			return err
		},
		"RecentlyViewed.AddWiki": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.RecentlyViewed.AddWiki(t.Context(), 1, opts...)
			return err
		},
		"GitRepository.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.GitRepository.List(t.Context(), "PRJ", opts...)
			return err
		},
		"GitRepository.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.GitRepository.One(t.Context(), "PRJ", "repo", opts...)
			return err
		},
		"Resolution.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Resolution.List(t.Context(), opts...)
			return err
		},
		"Space.Activity.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Space.Activity.One(t.Context(), 1, opts...)
			return err
		},
		"Space.Attachment.Upload": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Space.Attachment.Upload(t.Context(), "file.txt", strings.NewReader("data"), opts...)
			return err
		},
		"Space.DiskUsage": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Space.DiskUsage(t.Context(), opts...)
			return err
		},
		"Space.Icon": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Space.Icon(t.Context(), opts...)
			return err
		},
		"Space.Info": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Space.Info(t.Context(), opts...)
			return err
		},
		"Space.Licence": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Space.Licence(t.Context(), opts...)
			return err
		},
		"Space.Notification": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Space.Notification(t.Context(), opts...)
			return err
		},
		"Space.UpdateNotification": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Space.UpdateNotification(t.Context(), "text", opts...)
			return err
		},
		"Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			return c.Star.Remove(t.Context(), 1, opts...)
		},
		"Team.Icon": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Team.Icon(t.Context(), 1, opts...)
			return err
		},
		"Team.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Team.One(t.Context(), 1, opts...)
			return err
		},
		"User.Icon": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.User.Icon(t.Context(), 1, opts...)
			return err
		},
		"User.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.User.List(t.Context(), opts...)
			return err
		},
		"User.Me": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.User.Me(t.Context(), opts...)
			return err
		},
		"User.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.User.One(t.Context(), 1, opts...)
			return err
		},
		"Watching.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Watching.Delete(t.Context(), 1, opts...)
			return err
		},
		"Watching.MarkAsRead": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			return c.Watching.MarkAsRead(t.Context(), 1, opts...)
		},
		"Watching.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Watching.One(t.Context(), 1, opts...)
			return err
		},
		"Watching.Update": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Watching.Update(t.Context(), 1, "text", opts...)
			return err
		},
		"Wiki.Attachment.Attach": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Wiki.Attachment.Attach(t.Context(), 1, []int{1}, opts...)
			return err
		},
		"Wiki.Attachment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Wiki.Attachment.Delete(t.Context(), 1, 1, opts...)
			return err
		},
		"Wiki.Attachment.Download": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Wiki.Attachment.Download(t.Context(), 1, 1, opts...)
			return err
		},
		"Wiki.Attachment.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Wiki.Attachment.List(t.Context(), 1, opts...)
			return err
		},
		"Wiki.Count": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Wiki.Count(t.Context(), "PRJ", opts...)
			return err
		},
		"Wiki.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Wiki.One(t.Context(), 1, opts...)
			return err
		},
		"Wiki.SharedFile.Link": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Wiki.SharedFile.Link(t.Context(), 1, []int{1}, opts...)
			return err
		},
		"Wiki.SharedFile.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Wiki.SharedFile.List(t.Context(), 1, opts...)
			return err
		},
		"Wiki.SharedFile.Unlink": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Wiki.SharedFile.Unlink(t.Context(), 1, 1, opts...)
			return err
		},
		"Wiki.Star.Add": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			return c.Wiki.Star.Add(t.Context(), 1, opts...)
		},
		"Wiki.Star.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Wiki.Star.List(t.Context(), 1, opts...)
			return err
		},
		"Wiki.Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			return c.Wiki.Star.Remove(t.Context(), 1, opts...)
		},
		"Wiki.Tags": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Wiki.Tags(t.Context(), "PRJ", opts...)
			return err
		},
	}

	for name, call := range methods {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient(
				"https://example.backlog.com", "apiKey",
				backlog.WithDoer(mock.NewDoer(t, mock.NewUnexpectedDoFunc(t))),
			)
			require.NoError(t, err)

			err = call(c, c.Issue.Option.WithCount(1))
			mock.ErrorAs[*backlog.UnsupportedOptionError]()(t, err)

			err = call(c, nil)
			mock.ErrorAs[*backlog.InvalidOptionError]()(t, err)
		})
	}
}

func Test_toInnerOption_CheckFunc(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient(
		"https://example.backlog.com", "apiKey",
		backlog.WithDoer(mock.NewDoer(t, mock.NewNotFoundDoFunc())),
	)
	require.NoError(t, err)

	opt := &failingCheckOption{key: option.ParamCount.Value()}
	_, err = c.Issue.Comment.List(t.Context(), "PRJ-1", opt)

	var ve *backlog.ValidationError
	require.ErrorAs(t, err, &ve)
	assert.Equal(t, option.ParamCount.Value(), ve.Target())
	assert.Equal(t, "always fails", ve.Message())
}

// TestRequestOption_validationErrorNames checks that a validation error is
// reported with the Go argument name as the target, and that an error from
// an option of this package names the option in the message.
func TestRequestOption_validationErrorNames(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)

	cases := map[string]struct {
		call        func() error
		wantTarget  string
		wantMessage string
	}{
		"option": {
			call: func() error {
				_, err := c.Issue.List(t.Context(), c.Issue.Option.WithCount(0))
				return err
			},
			wantTarget:  "count",
			wantMessage: "WithCount: invalid count: must be between 1 and 100",
		},
		"option-with-a-different-api-parameter": {
			call: func() error {
				_, err := c.Project.CustomField.Create(t.Context(), "TEST", backlog.CustomFieldTypeDate, "Due",
					c.Project.CustomField.Option.WithMinDate("2024/01/01"))
				return err
			},
			wantTarget:  "date",
			wantMessage: `WithMinDate: invalid date: must be formatted as yyyy-MM-dd, got "2024/01/01"`,
		},
		"custom-field-option": {
			call: func() error {
				_, err := c.Issue.Update(t.Context(), "PRJ-1", c.Issue.Option.WithCustomFieldItems(5, []int{0}))
				return err
			},
			wantTarget:  "itemIDs",
			wantMessage: "WithCustomFieldItems: invalid itemIDs: 0 must not be less than 1 (customField_5)",
		},
		"fixed-argument": {
			call: func() error {
				_, err := c.Issue.All(t.Context(), 0)
				return err
			},
			wantTarget:  "perPage",
			wantMessage: "invalid perPage: must be between 1 and 100",
		},
		"custom-option": {
			call: func() error {
				_, err := c.Issue.Comment.List(t.Context(), "PRJ-1", &failingCheckOption{key: option.ParamCount.Value()})
				return err
			},
			wantTarget:  option.ParamCount.Value(),
			wantMessage: "always fails",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var ve *backlog.ValidationError
			require.ErrorAs(t, tc.call(), &ve)
			assert.Equal(t, tc.wantTarget, ve.Target())
			assert.Equal(t, tc.wantMessage, ve.Message())
			assert.Equal(t, "backlog: "+tc.wantMessage, ve.Error())
		})
	}
}

// TestOptionServices_optionNames checks that every method of every option
// service names the option it returns after itself, so that errors from the
// option name the method the caller wrote.
func TestOptionServices_optionNames(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)

	services := findOptionServices(reflect.ValueOf(c), map[reflect.Type]bool{})
	require.NotEmpty(t, services)

	for _, svc := range services {
		typ := svc.Type()
		for i := range typ.NumMethod() {
			method := typ.Method(i)
			t.Run(typ.Elem().Name()+"."+method.Name, func(t *testing.T) {
				t.Parallel()

				args := []reflect.Value{svc}
				for j := 1; j < method.Type.NumIn(); j++ {
					args = append(args, reflect.Zero(method.Type.In(j)))
				}
				opt, ok := method.Func.Call(args)[0].Interface().(backlog.RequestOption)
				require.True(t, ok)
				assert.Equal(t, method.Name, backlog.OptionName(opt))
			})
		}
	}
}

// findOptionServices walks the exported fields of the services reachable
// from v and returns each option service once.
func findOptionServices(v reflect.Value, seen map[reflect.Type]bool) []reflect.Value {
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct || seen[v.Type()] {
		return nil
	}
	seen[v.Type()] = true

	if strings.HasSuffix(v.Type().Elem().Name(), "OptionService") {
		return []reflect.Value{v}
	}

	var services []reflect.Value
	elem := v.Elem()
	for i := range elem.NumField() {
		if elem.Type().Field(i).IsExported() {
			services = append(services, findOptionServices(elem.Field(i), seen)...)
		}
	}
	return services
}

package backlog_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestSpaceService_Info(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc  func(t *testing.T, req *http.Request) (*http.Response, error)
		wantErr bool
	}{
		"success": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/space", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Space.SpaceJSON), nil
			},
		},
		"error": {
			doFunc:  mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(&mock.Doer{DoFunc: func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			}}))
			require.NoError(t, err)

			got, err := c.Space.Info(ctx)

			if tc.wantErr {
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
				return
			}

			require.NoError(t, err)
			assert.Equal(t, fixture.Space.Space, got)
		})
	}
}

func TestSpaceService_DiskUsage(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc  func(t *testing.T, req *http.Request) (*http.Response, error)
		wantErr bool
	}{
		"success": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/space/diskUsage", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Space.DiskUsageJSON), nil
			},
		},
		"error": {
			doFunc:  mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(&mock.Doer{DoFunc: func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			}}))
			require.NoError(t, err)

			got, err := c.Space.DiskUsage(ctx)

			if tc.wantErr {
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
				return
			}

			require.NoError(t, err)
			assert.Equal(t, fixture.Space.DiskUsage, got)
		})
	}
}

func TestSpaceService_Notification(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc  func(t *testing.T, req *http.Request) (*http.Response, error)
		wantErr bool
	}{
		"success": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/space/notification", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Space.NotificationJSON), nil
			},
		},
		"error": {
			doFunc:  mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(&mock.Doer{DoFunc: func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			}}))
			require.NoError(t, err)

			got, err := c.Space.Notification(ctx)

			if tc.wantErr {
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
				return
			}

			require.NoError(t, err)
			assert.Equal(t, fixture.Space.Notification, got)
		})
	}
}

func TestSpaceService_UpdateNotification(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		content string
		doFunc  func(t *testing.T, req *http.Request) (*http.Response, error)
		wantErr bool
	}{
		"success": {
			content: "Backlog is a project management tool.",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPut, req.Method)
				assert.Equal(t, "/api/v2/space/notification", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, "Backlog is a project management tool.", req.FormValue("content"))
				return mock.NewResponse(fixture.Space.NotificationJSON), nil
			},
		},
		"error-validation-empty-content": {
			content: "",
			wantErr: true,
		},
		"error-api": {
			content: "content",
			doFunc:  mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(&mock.Doer{DoFunc: func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			}}))
			require.NoError(t, err)

			got, err := c.Space.UpdateNotification(ctx, tc.content)

			if tc.wantErr {
				require.Error(t, err)
				var apiErr *backlog.APIResponseError
				if tc.doFunc != nil {
					assert.True(t, errors.As(err, &apiErr))
				}
				return
			}

			require.NoError(t, err)
			assert.Equal(t, fixture.Space.Notification, got)
		})
	}
}

func TestSpaceService_Icon(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc  func(t *testing.T, req *http.Request) (*http.Response, error)
		wantErr bool
	}{
		"success": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/space/image", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewBinaryResponse("space.png", "image/png", []byte("PNG")), nil
			},
		},
		"error": {
			doFunc:  mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(&mock.Doer{DoFunc: func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			}}))
			require.NoError(t, err)

			got, err := c.Space.Icon(ctx)

			if tc.wantErr {
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
				assert.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			defer got.Body.Close()
			assert.Equal(t, "space.png", got.Filename)
			assert.Equal(t, "image/png", got.ContentType)
		})
	}
}

func TestSpaceActivityService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/space/activities", req.URL.Path)
				assert.Equal(t, url.Values{
					"count": {"20"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Space.Activity.List(ctx, c.Space.Activity.Option.WithCount(20))
				require.NoError(t, err)
				assert.Equal(t, fixture.Activity.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Space.Activity.List(ctx)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"One": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/activities/3153", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Activity.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Space.Activity.One(ctx, 3153)
				require.NoError(t, err)
				assert.Equal(t, fixture.Activity.Single, got)
			},
		},
		"One/error-invalid-id": {
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Space.Activity.One(ctx, 0)
				require.Error(t, err)
			},
		},
		"One/error-api": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Space.Activity.One(ctx, 1)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					return tc.doFunc(t, req)
				}
			}

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(&mock.Doer{DoFunc: doFunc}))
			require.NoError(t, err)
			tc.call(t, c)
		})
	}
}

func TestSpaceAttachmentService(t *testing.T) {
	ctx := context.Background()

	t.Run("Upload", func(t *testing.T) {
		doFunc := func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/api/v2/space/attachment", req.URL.Path)
			require.NoError(t, req.ParseForm())
			assert.Empty(t, req.PostForm)
			assert.True(t, strings.HasPrefix(req.Header.Get("Content-Type"), "multipart/form-data"))
			return mock.NewResponse(fixture.Attachment.UploadJSON), nil
		}

		c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(&mock.Doer{DoFunc: doFunc}))
		require.NoError(t, err)

		f, err := os.Open("testdata/testfile")
		require.NoError(t, err)
		defer f.Close()

		got, err := c.Space.Attachment.Upload(ctx, "testfile", f)
		require.NoError(t, err)
		assert.Equal(t, fixture.Attachment.Upload, got)
	})

	t.Run("Upload/error", func(t *testing.T) {
		doFunc := mock.NewUnauthorizedDoFunc()

		c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(&mock.Doer{DoFunc: doFunc}))
		require.NoError(t, err)

		_, err = c.Space.Attachment.Upload(ctx, "testfile", strings.NewReader("data"))
		require.Error(t, err)
		var target *backlog.APIResponseError
		assert.True(t, errors.As(err, &target))
	})
}

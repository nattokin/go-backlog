package backlog_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestSpaceService_Info(t *testing.T) {
	t.Parallel()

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

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			})))
			require.NoError(t, err)

			got, err := c.Space.Info(ctx)

			if tc.wantErr {
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, fixture.Space.Space, got)
		})
	}
}

func TestSpaceService_DiskUsage(t *testing.T) {
	t.Parallel()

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

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			})))
			require.NoError(t, err)

			got, err := c.Space.DiskUsage(ctx)

			if tc.wantErr {
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, fixture.Space.DiskUsage, got)
		})
	}
}

func TestSpaceService_Notification(t *testing.T) {
	t.Parallel()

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

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			})))
			require.NoError(t, err)

			got, err := c.Space.Notification(ctx)

			if tc.wantErr {
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, fixture.Space.Notification, got)
		})
	}
}

func TestSpaceService_UpdateNotification(t *testing.T) {
	t.Parallel()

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

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			})))
			require.NoError(t, err)

			got, err := c.Space.UpdateNotification(ctx, tc.content)

			if tc.wantErr {
				require.Error(t, err)
				var apiErr *backlog.APIResponseError
				if tc.doFunc != nil {
					require.ErrorAs(t, err, &apiErr)
				}
				return
			}

			require.NoError(t, err)
			assert.Equal(t, fixture.Space.Notification, got)
		})
	}
}

func TestSpaceService_Icon(t *testing.T) {
	t.Parallel()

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

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			})))
			require.NoError(t, err)

			got, err := c.Space.Icon(ctx)

			if tc.wantErr {
				var target *backlog.APIResponseError
				require.ErrorAs(t, err, &target)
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

package recentlyviewed_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/recentlyviewed"
)

func Test_contextPropagation(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}
	sentinel := &struct{}{}
	ctx := context.WithValue(context.Background(), ctxKey{}, sentinel)

	makeMockFn := func(t *testing.T) func(context.Context, string, url.Values) (*http.Response, error) {
		called := false
		t.Cleanup(func() { assert.True(t, called, "mock was not called") })

		return func(got context.Context, _ string, _ url.Values) (*http.Response, error) {
			called = true
			assert.Same(t, sentinel, got.Value(ctxKey{}))
			return nil, errors.New("stop")
		}
	}

	cases := []struct {
		name string
		call func(t *testing.T, m *client.Method)
	}{
		{"Issues", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := recentlyviewed.NewService(m)
			s.Issues(ctx) //nolint:errcheck
		}},
		{"AddIssue", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := recentlyviewed.NewService(m)
			s.AddIssue(ctx, "1") //nolint:errcheck
		}},
		{"Projects", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := recentlyviewed.NewService(m)
			s.Projects(ctx) //nolint:errcheck
		}},
		{"Wikis", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := recentlyviewed.NewService(m)
			s.Wikis(ctx) //nolint:errcheck
		}},
		{"AddWiki", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := recentlyviewed.NewService(m)
			s.AddWiki(ctx, 1) //nolint:errcheck
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.call(t, &client.Method{})
		})
	}
}

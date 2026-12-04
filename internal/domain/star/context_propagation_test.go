package star_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/star"
	"github.com/nattokin/go-backlog/internal/option"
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
		{"Add", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			o := &option.OptionService{}
			s := star.NewService(m)
			s.Add(ctx, o.WithIssueID(1)) //nolint:errcheck
		}},
		{"Remove", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := star.NewService(m)
			s.Remove(ctx, 1) //nolint:errcheck
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.call(t, &client.Method{})
		})
	}
}

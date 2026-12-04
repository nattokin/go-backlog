package project_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/project"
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

	o := &option.OptionService{}

	cases := []struct {
		name string
		call func(t *testing.T, m *client.Method)
	}{
		{"Service.List", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewService(m)
			s.List(ctx) //nolint:errcheck
		}},
		{"Service.One", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewService(m)
			s.One(ctx, "TEST") //nolint:errcheck
		}},
		{"Service.Create", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := project.NewService(m)
			s.Create(ctx, "KEY", "name", o.WithChartEnabled(true)) //nolint:errcheck
		}},
		{"Service.Update", func(t *testing.T, m *client.Method) {
			m.Patch = makeMockFn(t)
			s := project.NewService(m)
			s.Update(ctx, "TEST", o.WithName("test")) //nolint:errcheck
		}},
		{"Service.Delete", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := project.NewService(m)
			s.Delete(ctx, "TEST") //nolint:errcheck
		}},
		{"Service.DiskUsage", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewService(m)
			s.DiskUsage(ctx, "TEST") //nolint:errcheck
		}},
		{"Service.Icon", func(t *testing.T, m *client.Method) {
			m.Download = makeMockFn(t)
			s := project.NewService(m)
			s.Icon(ctx, "TEST") //nolint:errcheck
		}},
		{"ActivityService.List", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewActivityService(m)
			s.List(ctx, "TEST") //nolint:errcheck
		}},
		{"CategoryService.List", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewCategoryService(m)
			s.List(ctx, "TEST") //nolint:errcheck
		}},
		{"CategoryService.Create", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := project.NewCategoryService(m)
			s.Create(ctx, "TEST", "Bug") //nolint:errcheck
		}},
		{"CategoryService.Update", func(t *testing.T, m *client.Method) {
			m.Patch = makeMockFn(t)
			s := project.NewCategoryService(m)
			s.Update(ctx, "TEST", 12, "Bug Fixed") //nolint:errcheck
		}},
		{"CategoryService.Delete", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := project.NewCategoryService(m)
			s.Delete(ctx, "TEST", 12) //nolint:errcheck
		}},
		{"CustomFieldService.List", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewCustomFieldService(m)
			s.List(ctx, "TEST") //nolint:errcheck
		}},
		{"CustomFieldService.Create", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := project.NewCustomFieldService(m)
			s.Create(ctx, "TEST", 1, "Sprint") //nolint:errcheck
		}},
		{"CustomFieldService.Update", func(t *testing.T, m *client.Method) {
			m.Patch = makeMockFn(t)
			s := project.NewCustomFieldService(m)
			s.Update(ctx, "TEST", 1, o.WithName("Sprint Updated")) //nolint:errcheck
		}},
		{"CustomFieldService.Delete", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := project.NewCustomFieldService(m)
			s.Delete(ctx, "TEST", 1) //nolint:errcheck
		}},
		{"CustomFieldService.AddListItem", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := project.NewCustomFieldService(m)
			s.AddListItem(ctx, "TEST", 1, "Item1") //nolint:errcheck
		}},
		{"CustomFieldService.UpdateListItem", func(t *testing.T, m *client.Method) {
			m.Patch = makeMockFn(t)
			s := project.NewCustomFieldService(m)
			s.UpdateListItem(ctx, "TEST", 1, 10, "Item1 Updated") //nolint:errcheck
		}},
		{"CustomFieldService.DeleteListItem", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := project.NewCustomFieldService(m)
			s.DeleteListItem(ctx, "TEST", 1, 10) //nolint:errcheck
		}},
		{"IssueTypeService.List", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewIssueTypeService(m)
			s.List(ctx, "TEST") //nolint:errcheck
		}},
		{"IssueTypeService.Create", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := project.NewIssueTypeService(m)
			s.Create(ctx, "TEST", "Bug", "#e30000") //nolint:errcheck
		}},
		{"IssueTypeService.Update", func(t *testing.T, m *client.Method) {
			m.Patch = makeMockFn(t)
			s := project.NewIssueTypeService(m)
			s.Update(ctx, "TEST", 1, o.WithName("Bug Updated")) //nolint:errcheck
		}},
		{"IssueTypeService.Delete", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := project.NewIssueTypeService(m)
			s.Delete(ctx, "TEST", 1, 2) //nolint:errcheck
		}},
		{"StatusService.List", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewStatusService(m)
			s.List(ctx, "TEST") //nolint:errcheck
		}},
		{"StatusService.Create", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := project.NewStatusService(m)
			s.Create(ctx, "TEST", "Open", "#ed8077") //nolint:errcheck
		}},
		{"StatusService.Update", func(t *testing.T, m *client.Method) {
			m.Patch = makeMockFn(t)
			s := project.NewStatusService(m)
			s.Update(ctx, "TEST", 1, o.WithName("Open")) //nolint:errcheck
		}},
		{"StatusService.Delete", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := project.NewStatusService(m)
			s.Delete(ctx, "TEST", 1, 2) //nolint:errcheck
		}},
		{"StatusService.UpdateOrder", func(t *testing.T, m *client.Method) {
			m.Patch = makeMockFn(t)
			s := project.NewStatusService(m)
			s.UpdateOrder(ctx, "TEST", []int{1, 2}) //nolint:errcheck
		}},
		{"SharedFileService.List", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewSharedFileService(m)
			s.List(ctx, "TEST", "/design/") //nolint:errcheck
		}},
		{"SharedFileService.Download", func(t *testing.T, m *client.Method) {
			m.Download = makeMockFn(t)
			s := project.NewSharedFileService(m)
			s.Download(ctx, "TEST", 1) //nolint:errcheck
		}},
		{"UserService.List", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewUserService(m)
			s.List(ctx, "TEST") //nolint:errcheck
		}},
		{"UserService.Add", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := project.NewUserService(m)
			s.Add(ctx, "TEST", 1) //nolint:errcheck
		}},
		{"UserService.Remove", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := project.NewUserService(m)
			s.Remove(ctx, "TEST", 1) //nolint:errcheck
		}},
		{"UserService.AddAdmin", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := project.NewUserService(m)
			s.AddAdmin(ctx, "TEST", 1) //nolint:errcheck
		}},
		{"UserService.Admins", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewUserService(m)
			s.Admins(ctx, "TEST") //nolint:errcheck
		}},
		{"UserService.RemoveAdmin", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := project.NewUserService(m)
			s.RemoveAdmin(ctx, "TEST", 1) //nolint:errcheck
		}},
		{"VersionService.List", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewVersionService(m)
			s.List(ctx, "TEST") //nolint:errcheck
		}},
		{"VersionService.Add", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := project.NewVersionService(m)
			s.Add(ctx, "TEST", "v1.0.0") //nolint:errcheck
		}},
		{"VersionService.Update", func(t *testing.T, m *client.Method) {
			m.Patch = makeMockFn(t)
			s := project.NewVersionService(m)
			s.Update(ctx, "TEST", 1, o.WithName("v1.0.1")) //nolint:errcheck
		}},
		{"VersionService.Delete", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := project.NewVersionService(m)
			s.Delete(ctx, "TEST", 1) //nolint:errcheck
		}},
		{"WebhookService.List", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewWebhookService(m)
			s.List(ctx, "TEST") //nolint:errcheck
		}},
		{"WebhookService.One", func(t *testing.T, m *client.Method) {
			m.Get = makeMockFn(t)
			s := project.NewWebhookService(m)
			s.One(ctx, "TEST", 1) //nolint:errcheck
		}},
		{"WebhookService.Add", func(t *testing.T, m *client.Method) {
			m.Post = makeMockFn(t)
			s := project.NewWebhookService(m)
			s.Add(ctx, "TEST", "webhook", "https://example.com/hook", o.WithAllEvent(true)) //nolint:errcheck
		}},
		{"WebhookService.Update", func(t *testing.T, m *client.Method) {
			m.Patch = makeMockFn(t)
			s := project.NewWebhookService(m)
			s.Update(ctx, "TEST", 1, o.WithName("webhook updated")) //nolint:errcheck
		}},
		{"WebhookService.Delete", func(t *testing.T, m *client.Method) {
			m.Delete = makeMockFn(t)
			s := project.NewWebhookService(m)
			s.Delete(ctx, "TEST", 1) //nolint:errcheck
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.call(t, &client.Method{})
		})
	}
}

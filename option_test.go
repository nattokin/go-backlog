package backlog_test

import (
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
				option:    o.WithMinID(5),
				key:       option.ParamMinID.Value(),
				wantValue: 5,
			},
			"with-query-max-id": {
				option:    o.WithMaxID(10),
				key:       option.ParamMaxID.Value(),
				wantValue: 10,
			},
			"with-query-min-id-real-activity-id": {
				option:    o.WithMinID(123456789),
				key:       option.ParamMinID.Value(),
				wantValue: 123456789,
			},
			"with-query-max-id-real-activity-id": {
				option:    o.WithMaxID(123456789),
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
		"RecentlyViewed.AddIssue": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.RecentlyViewed.AddIssue(t.Context(), "PRJ-1", opts...)
			return err
		},
		"RecentlyViewed.AddWiki": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.RecentlyViewed.AddWiki(t.Context(), 1, opts...)
			return err
		},
		"Repository.List": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Repository.List(t.Context(), "PRJ", opts...)
			return err
		},
		"Repository.One": func(c *backlog.Client, opts ...backlog.RequestOption) error {
			_, err := c.Repository.One(t.Context(), "PRJ", "repo", opts...)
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

package space_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/space"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestActivityService_List(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	type want struct {
		spath string
		query url.Values
	}

	cases := map[string]struct {
		opts      []*option.APIParamOption
		wantError bool
		want      want
	}{
		"success-no-option": {
			opts:      []*option.APIParamOption{},
			wantError: false,
			want: want{
				spath: "space/activities",
				query: url.Values{},
			},
		},
		"success-withActivityTypeIDs": {
			opts: []*option.APIParamOption{
				o.WithActivityTypeIDs([]int{1}),
			},
			wantError: false,
			want: want{
				spath: "space/activities",
				query: url.Values{
					"activityTypeId[]": {"1"},
				},
			},
		},
		"success-withMinID": {
			opts: []*option.APIParamOption{
				o.WithMinID(1),
			},
			wantError: false,
			want: want{
				spath: "space/activities",
				query: url.Values{
					"minId": {"1"},
				},
			},
		},
		"success-withMaxID": {
			opts: []*option.APIParamOption{
				o.WithMaxID(1),
			},
			wantError: false,
			want: want{
				spath: "space/activities",
				query: url.Values{
					"maxId": {"1"},
				},
			},
		},
		"success-withCount": {
			opts: []*option.APIParamOption{
				o.WithCount(1),
			},
			wantError: false,
			want: want{
				spath: "space/activities",
				query: url.Values{
					"count": {"1"},
				},
			},
		},
		"success-withOrder": {
			opts: []*option.APIParamOption{
				o.WithOrder("asc"),
			},
			wantError: false,
			want: want{
				spath: "space/activities",
				query: url.Values{
					"order": {"asc"},
				},
			},
		},
		"success-multiple-options": {
			opts: []*option.APIParamOption{
				o.WithActivityTypeIDs([]int{1, 2}),
				o.WithMinID(1),
				o.WithMaxID(26),
				o.WithCount(20),
				o.WithOrder("asc"),
			},
			wantError: false,
			want: want{
				spath: "space/activities",
				query: url.Values{
					"activityTypeId[]": {"1", "2"},
					"minId":            {"1"},
					"maxId":            {"26"},
					"count":            {"20"},
					"order":            {"asc"},
				},
			},
		},
		"error-request": {
			opts:      []*option.APIParamOption{},
			wantError: true,
			want: want{
				spath: "space/activities",
				query: url.Values{},
			},
		},
		"error-option-invalid-value": {
			opts: []*option.APIParamOption{
				o.WithCount(0),
			},
			wantError: true,
			want:      want{},
		},
		"error-option-invalid-type": {
			opts:      []*option.APIParamOption{mock.NewInvalidTypeOption()},
			wantError: true,
			want:      want{},
		},
		"error-option-set-failed": {
			opts: []*option.APIParamOption{
				mock.NewFailingSetOption(option.ParamCount),
			},
			wantError: true,
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, tc.want.spath, spath)
				assert.Equal(t, tc.want.query, query)

				if n == "error-request" {
					return nil, errors.New("error")
				}

				return mock.NewResponse(fixture.Activity.ListJSON), nil
			}
			s := space.NewActivityService(method)

			if resp, err := s.List(context.Background(), tc.opts...); tc.wantError {
				require.Error(t, err)
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
			}
		})
	}
}

func TestActivityService_One(t *testing.T) {
	t.Parallel()

	type want struct {
		spath string
	}

	cases := map[string]struct {
		activityID int
		wantError  bool
		want       want
	}{
		"success": {
			activityID: 3153,
			wantError:  false,
			want: want{
				spath: "activities/3153",
			},
		},
		"error-request": {
			activityID: 3153,
			wantError:  true,
			want: want{
				spath: "activities/3153",
			},
		},
		"error-invalid-id": {
			activityID: 0,
			wantError:  true,
			want:       want{},
		},
		"error-invalid-json": {
			activityID: 1,
			wantError:  true,
			want: want{
				spath: "activities/1",
			},
		},
	}

	for n, tc := range cases {
		t.Run(n, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, tc.want.spath, spath)
				assert.Nil(t, query)

				switch n {
				case "error-request":
					return nil, errors.New("error")
				case "error-invalid-json":
					return mock.NewResponse(fixture.InvalidJSON), nil
				default:
					return mock.NewResponse(fixture.Activity.SingleJSON), nil
				}
			}
			s := space.NewActivityService(method)

			if resp, err := s.One(context.Background(), tc.activityID); tc.wantError {
				require.Error(t, err)
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
			}
		})
	}
}

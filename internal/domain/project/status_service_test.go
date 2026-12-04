package project_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestStatusService_List(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		wantLen               int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/statuses", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Status.ListJSON), nil
			},
			wantLen: 2,
		},
		"success-id": {
			projectIDOrKey: "6",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/6/statuses", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Status.ListJSON), nil
			},
			wantLen: 2,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockGetFn != nil {
				method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := project.NewStatusService(method)
			statuses, err := s.List(context.Background(), tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, statuses)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, statuses)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, statuses)
			assert.Len(t, statuses, tc.wantLen)
		})
	}
}

func TestStatusService_Create(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string
		name           string
		color          string

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			name:           "Open",
			color:          "#ed8077",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/statuses", spath)
				assert.Equal(t, url.Values{
					"name":  {"Open"},
					"color": {"#ed8077"},
				}, form)
				return mock.NewResponse(fixture.Status.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			name:                  "Open",
			color:                 "#ed8077",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			name:                  "Open",
			color:                 "#ed8077",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-validation-name-empty": {
			projectIDOrKey:        "TEST",
			name:                  "",
			color:                 "#ed8077",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-color-empty": {
			projectIDOrKey:        "TEST",
			name:                  "Open",
			color:                 "",
			wantValidationTargets: []string{"color"},
		},
		"error-validation-name-and-color-empty": {
			projectIDOrKey:        "TEST",
			name:                  "",
			color:                 "",
			wantValidationTargets: []string{"name", "color"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			name:                  "",
			color:                 "",
			wantValidationTargets: []string{"name", "color", "projectIDOrKey"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			name:           "Open",
			color:          "#ed8077",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			name:           "Open",
			color:          "#ed8077",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPostFn != nil {
				method.Post = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPostFn(t, ctx, spath, form)
				}
			}
			s := project.NewStatusService(method)
			status, err := s.Create(context.Background(), tc.projectIDOrKey, tc.name, tc.color)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, status)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, status)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, status)
			assert.Equal(t, 1, status.ID)
			assert.Equal(t, "Open", status.Name)
			assert.Equal(t, "#ed8077", status.Color)
		})
	}
}

func TestStatusService_Update(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey string
		statusID       int
		option         *option.APIParamOption
		opts           []*option.APIParamOption

		mockPatchFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success": {
			projectIDOrKey: "TEST",
			statusID:       1,
			option:         o.WithName("Open Updated"),
			opts:           []*option.APIParamOption{o.WithColor("#f5ab35")},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/statuses/1", spath)
				assert.Equal(t, url.Values{
					"name":  {"Open Updated"},
					"color": {"#f5ab35"},
				}, form)
				return mock.NewResponse(fixture.Status.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			statusID:              1,
			option:                o.WithName("Open"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-statusID-zero": {
			projectIDOrKey:        "TEST",
			statusID:              0,
			option:                o.WithName("Open"),
			wantValidationTargets: []string{"statusId"},
		},

		"error-validation-fixed-option": {
			projectIDOrKey:        "TEST",
			statusID:              1,
			option:                o.WithName(""),
			wantValidationTargets: []string{"name"},
		},

		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			statusID:              1,
			option:                o.WithName("Open"),
			opts:                  []*option.APIParamOption{o.WithColor("")},
			wantValidationTargets: []string{"color"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			statusID:              0,
			option:                o.WithName(""),
			opts:                  []*option.APIParamOption{o.WithColor("")},
			wantValidationTargets: []string{"projectIDOrKey", "statusId", "name", "color"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "TEST",
			statusID:               1,
			option:                 o.WithName("Open"),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			statusID:               0,
			option:                 o.WithName(""),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectIDOrKey: "TEST",
			statusID:       1,
			option:         mock.NewInvalidTypeOption(),
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectIDOrKey: "",
			statusID:       0,
			option:         mock.NewInvalidTypeOption(),
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			statusID:       1,
			option:         o.WithName("Open"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			statusID:       1,
			option:         o.WithName("Open"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPatchFn != nil {
				method.Patch = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPatchFn(t, ctx, spath, form)
				}
			}
			s := project.NewStatusService(method)
			status, err := s.Update(context.Background(), tc.projectIDOrKey, tc.statusID, tc.option, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Nil(t, status)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, status)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, status)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, status)
			assert.Equal(t, 1, status.ID)
		})
	}
}

func TestStatusService_Delete(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey     string
		statusID           int
		substituteStatusID int

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey:     "TEST",
			statusID:           1,
			substituteStatusID: 2,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/statuses/1", spath)
				assert.Equal(t, url.Values{
					"substituteStatusId": {"2"},
				}, form)
				return mock.NewResponse(fixture.Status.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			statusID:              1,
			substituteStatusID:    2,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-statusID-zero": {
			projectIDOrKey:        "TEST",
			statusID:              0,
			substituteStatusID:    2,
			wantValidationTargets: []string{"statusId"},
		},
		"error-validation-substituteStatusID-zero": {
			projectIDOrKey:        "TEST",
			statusID:              1,
			substituteStatusID:    0,
			wantValidationTargets: []string{"substituteStatusId"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			statusID:              0,
			substituteStatusID:    0,
			wantValidationTargets: []string{"projectIDOrKey", "statusId", "substituteStatusId"},
		},

		"error-client-network": {
			projectIDOrKey:     "TEST",
			statusID:           1,
			substituteStatusID: 2,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "TEST",
			statusID:           1,
			substituteStatusID: 2,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockDeleteFn != nil {
				method.Delete = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockDeleteFn(t, ctx, spath, form)
				}
			}
			s := project.NewStatusService(method)
			status, err := s.Delete(context.Background(), tc.projectIDOrKey, tc.statusID, tc.substituteStatusID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, status)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, status)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, status)
			assert.Equal(t, 1, status.ID)
		})
	}
}

func TestStatusService_UpdateOrder(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string
		statusIDs      []int

		mockPatchFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		wantLen               int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			statusIDs:      []int{2, 1},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/statuses/updateDisplayOrder", spath)
				assert.Equal(t, url.Values{
					"statusId[]": {"2", "1"},
				}, form)
				return mock.NewResponse(fixture.Status.ListJSON), nil
			},
			wantLen: 2,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			statusIDs:             []int{1, 2},
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			statusIDs:             []int{1, 2},
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-statusIDs-empty": {
			projectIDOrKey:        "TEST",
			statusIDs:             []int{},
			wantValidationTargets: []string{"statusIDs"},
		},
		"error-validation-statusID-zero": {
			projectIDOrKey:        "TEST",
			statusIDs:             []int{1, 0},
			wantValidationTargets: []string{"statusId"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			statusIDs:             []int{0},
			wantValidationTargets: []string{"projectIDOrKey", "statusId"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			statusIDs:      []int{1, 2},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			statusIDs:      []int{1, 2},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPatchFn != nil {
				method.Patch = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPatchFn(t, ctx, spath, form)
				}
			}
			s := project.NewStatusService(method)
			statuses, err := s.UpdateOrder(context.Background(), tc.projectIDOrKey, tc.statusIDs)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, statuses)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				tc.assertError(t, err)
				assert.Nil(t, statuses)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, statuses)
			assert.Len(t, statuses, tc.wantLen)
		})
	}
}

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

func TestVersionService_List(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string

		mockGetFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantLen               int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			wantLen:        2,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/versions", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Version.ListJSON), nil
			},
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
			assertError:    mock.ErrorIs(mock.ErrNetwork),
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			assertError:    mock.ErrorAs[*json.SyntaxError](),
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := mock.NewMethod(t)
			if tc.mockGetFn != nil {
				m.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := project.NewVersionService(m)
			got, err := s.List(context.Background(), tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.Len(t, got, tc.wantLen)
		})
	}
}

func TestVersionService_Add(t *testing.T) {
	o := &option.OptionService{}
	date := "2025-01-01"

	cases := map[string]struct {
		projectIDOrKey string
		name           string
		opts           []*option.APIParamOption

		mockPostFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID                 int
		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success": {
			projectIDOrKey: "TEST",
			name:           "v1",
			opts:           []*option.APIParamOption{o.WithDescription("desc"), o.WithStartDate(date), o.WithReleaseDueDate(date)},
			wantID:         fixture.Version.Single.ID,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/versions", spath)
				assert.Equal(t, url.Values{
					"name":           {"v1"},
					"description":    {"desc"},
					"startDate":      {date},
					"releaseDueDate": {date},
				}, form)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			name:                  "v1",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-validation-name-empty": {
			projectIDOrKey:        "TEST",
			name:                  "",
			wantValidationTargets: []string{"name"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			name:                  "",
			wantValidationTargets: []string{"projectIDOrKey", "name"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "TEST",
			name:                   "v1",
			opts:                   []*option.APIParamOption{o.WithDescription("desc"), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			name:                   "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectIDOrKey: "TEST",
			name:           "v1",
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectIDOrKey: "",
			name:           "",
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			name:           "v1",
			opts:           []*option.APIParamOption{mock.NewFailingSetOption(option.ParamDescription)},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			projectIDOrKey: "TEST",
			name:           "v1",
			assertError:    mock.ErrorIs(mock.ErrNetwork),
			mockPostFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			name:           "v1",
			assertError:    mock.ErrorAs[*json.SyntaxError](),
			mockPostFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := mock.NewMethod(t)
			if tc.mockPostFn != nil {
				m.Post = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPostFn(t, ctx, spath, form)
				}
			}
			s := project.NewVersionService(m)
			got, err := s.Add(context.Background(), tc.projectIDOrKey, tc.name, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Nil(t, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestVersionService_Update(t *testing.T) {
	o := &option.OptionService{}
	date := "2025-01-01"

	cases := map[string]struct {
		projectIDOrKey string
		versionID      int
		option         *option.APIParamOption
		opts           []*option.APIParamOption

		mockPatchFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID                 int
		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success": {
			projectIDOrKey: "TEST",
			versionID:      1,
			option:         o.WithName("name"),
			opts:           []*option.APIParamOption{o.WithReleaseDueDate(date)},
			wantID:         fixture.Version.Single.ID,
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/versions/1", spath)
				assert.Equal(t, url.Values{
					"name":           {"name"},
					"releaseDueDate": {date},
				}, form)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			versionID:             1,
			option:                o.WithName("name"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-versionID-zero": {
			projectIDOrKey:        "TEST",
			versionID:             0,
			option:                o.WithName("name"),
			wantValidationTargets: []string{"versionID"},
		},
		"error-validation-versionID-negative": {
			projectIDOrKey:        "TEST",
			versionID:             -1,
			option:                o.WithName("name"),
			wantValidationTargets: []string{"versionID"},
		},

		"error-validation-fixed-option": {
			projectIDOrKey:        "TEST",
			versionID:             1,
			option:                o.WithName(""),
			wantValidationTargets: []string{"name"},
		},

		"error-validation-all": {
			projectIDOrKey:        "",
			versionID:             0,
			option:                o.WithName(""),
			wantValidationTargets: []string{"projectIDOrKey", "versionID", "name"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "TEST",
			versionID:              1,
			option:                 o.WithName("name"),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			versionID:              0,
			option:                 o.WithName(""),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectIDOrKey: "TEST",
			versionID:      1,
			option:         mock.NewInvalidTypeOption(),
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectIDOrKey: "",
			versionID:      0,
			option:         mock.NewInvalidTypeOption(),
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			versionID:      1,
			option:         mock.NewFailingSetOption(option.ParamArchived),
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			projectIDOrKey: "TEST",
			versionID:      1,
			option:         o.WithName("name"),
			assertError:    mock.ErrorIs(mock.ErrNetwork),
			mockPatchFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			versionID:      1,
			option:         o.WithName("name"),
			assertError:    mock.ErrorAs[*json.SyntaxError](),
			mockPatchFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := mock.NewMethod(t)
			if tc.mockPatchFn != nil {
				m.Patch = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPatchFn(t, ctx, spath, form)
				}
			}
			s := project.NewVersionService(m)
			got, err := s.Update(context.Background(), tc.projectIDOrKey, tc.versionID, tc.option, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Nil(t, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestVersionService_Delete(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey string
		versionID      int

		mockDeleteFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID                int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			versionID:      1,
			wantID:         fixture.Version.Single.ID,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, _ url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/versions/1", spath)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			versionID:             1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-versionID-zero": {
			projectIDOrKey:        "TEST",
			versionID:             0,
			wantValidationTargets: []string{"versionID"},
		},
		"error-validation-versionID-negative": {
			projectIDOrKey:        "TEST",
			versionID:             -1,
			wantValidationTargets: []string{"versionID"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			versionID:             0,
			wantValidationTargets: []string{"projectIDOrKey", "versionID"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			versionID:      1,
			assertError:    mock.ErrorIs(mock.ErrNetwork),
			mockDeleteFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			versionID:      1,
			assertError:    mock.ErrorAs[*json.SyntaxError](),
			mockDeleteFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := mock.NewMethod(t)
			if tc.mockDeleteFn != nil {
				m.Delete = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockDeleteFn(t, ctx, spath, form)
				}
			}
			s := project.NewVersionService(m)
			got, err := s.Delete(context.Background(), tc.projectIDOrKey, tc.versionID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

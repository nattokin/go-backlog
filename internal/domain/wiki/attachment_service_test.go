package wiki_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/wiki"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestWikiAttachmentService_Attach(t *testing.T) {
	cases := map[string]struct {
		wikiID        int
		attachmentIDs []int

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantIDs               []int
	}{
		"success-single": {
			wikiID:        1234,
			attachmentIDs: []int{2},
			wantIDs:       []int{2},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/1234/attachments", spath)
				assert.Equal(t, url.Values{
					"attachmentId[]": {"2"},
				}, form)
				return mock.NewResponse(fixture.Attachment.SingleListJSON), nil
			},
		},

		"success-multiple": {
			wikiID:        1,
			attachmentIDs: []int{2, 5},
			wantIDs:       []int{2, 5},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"attachmentId[]": {"2", "5"},
				}, form)
				return mock.NewResponse(fixture.Attachment.ListJSON), nil
			},
		},

		"error-validation-wikiID-invalid": {
			wikiID:                0,
			attachmentIDs:         []int{1, 2},
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-attachmentIDs-invalid": {
			wikiID:                1,
			attachmentIDs:         []int{0, 1, 2},
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-attachmentIDs-empty": {
			wikiID:                1,
			attachmentIDs:         []int{},
			wantValidationTargets: []string{"attachmentIDs"},
		},
		"error-validation-all": {
			wikiID:                0,
			attachmentIDs:         []int{},
			wantValidationTargets: []string{"wikiID", "attachmentIDs"},
		},

		"error-client-network": {
			wikiID:        1234,
			attachmentIDs: []int{2},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			wikiID:        1234,
			attachmentIDs: []int{2},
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
			s := wiki.NewAttachmentService(method)

			attachments, err := s.Attach(context.Background(), tc.wikiID, tc.attachmentIDs)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, attachments)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, attachments)
				tc.assertError(t, err)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, attachments)

			assert.Len(t, attachments, len(tc.wantIDs))

			for i, id := range tc.wantIDs {
				assert.Equal(t, id, attachments[i].ID)
			}
		})
	}
}

func TestWikiAttachmentService_List(t *testing.T) {
	cases := map[string]struct {
		wikiID int

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantIDs               []int
	}{
		"success": {
			wikiID:  1234,
			wantIDs: []int{2, 5},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/1234/attachments", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Attachment.ListJSON), nil
			},
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-wikiID-negative": {
			wikiID:                -1,
			wantValidationTargets: []string{"wikiID"},
		},

		"error-client-network": {
			wikiID: 1234,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			wikiID: 1234,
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
			s := wiki.NewAttachmentService(method)

			attachments, err := s.List(context.Background(), tc.wikiID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, attachments)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, attachments)
				tc.assertError(t, err)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, attachments)

			assert.Len(t, attachments, len(tc.wantIDs))

			for i, id := range tc.wantIDs {
				assert.Equal(t, id, attachments[i].ID)
			}
		})
	}
}

func TestWikiAttachmentService_Delete(t *testing.T) {
	cases := map[string]struct {
		wikiID       int
		attachmentID int

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantID                int
	}{
		"success": {
			wikiID:       1234,
			attachmentID: 8,
			wantID:       8,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/1234/attachments/8", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Attachment.SingleJSON), nil
			},
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			attachmentID:          8,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-wikiID-negative": {
			wikiID:                -1,
			attachmentID:          8,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-attachmentID-zero": {
			wikiID:                1,
			attachmentID:          0,
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-attachmentID-negative": {
			wikiID:                1,
			attachmentID:          -1,
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-all": {
			wikiID:                0,
			attachmentID:          0,
			wantValidationTargets: []string{"wikiID", "attachmentID"},
		},

		"error-client-network": {
			wikiID:       1234,
			attachmentID: 8,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			wikiID:       1234,
			attachmentID: 8,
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
			s := wiki.NewAttachmentService(method)

			attachment, err := s.Delete(context.Background(), tc.wikiID, tc.attachmentID)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, attachment)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Nil(t, attachment)
				tc.assertError(t, err)
				return
			}

			assert.NoError(t, err)
			require.NotNil(t, attachment)

			assert.Equal(t, tc.wantID, attachment.ID)
		})
	}
}

func TestWikiAttachmentService_Download(t *testing.T) {
	cases := map[string]struct {
		wikiID       int
		attachmentID int

		mockDownloadFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantFilename          string
		wantContentType       string
	}{
		"success": {
			wikiID:       34,
			attachmentID: 20,
			mockDownloadFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "wikis/34/attachments/20", spath)
				assert.Nil(t, query)
				return mock.NewBinaryResponse("doc.pdf", "application/pdf", []byte("PDF")), nil
			},
			wantFilename:    "doc.pdf",
			wantContentType: "application/pdf",
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			attachmentID:          20,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-attachmentID-zero": {
			wikiID:                34,
			attachmentID:          0,
			wantValidationTargets: []string{"attachmentID"},
		},
		"error-validation-all": {
			wikiID:                0,
			attachmentID:          0,
			wantValidationTargets: []string{"wikiID", "attachmentID"},
		},

		"error-client-network": {
			wikiID:       34,
			attachmentID: 20,
			mockDownloadFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockDownloadFn != nil {
				method.Download = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockDownloadFn(t, ctx, spath, query)
				}
			}
			s := wiki.NewAttachmentService(method)

			got, err := s.Download(context.Background(), tc.wikiID, tc.attachmentID)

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
			require.NotNil(t, got)
			assert.Equal(t, tc.wantFilename, got.Filename)
			assert.Equal(t, tc.wantContentType, got.ContentType)
			require.NotNil(t, got.Body)
			got.Body.Close()
		})
	}
}

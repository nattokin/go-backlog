package pagination_test

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/pagination"
)

func TestAll(t *testing.T) {
	t.Parallel()

	t.Run("single-short-page", func(t *testing.T) {
		t.Parallel()

		calls := 0
		fetch := func(ctx context.Context, offset int) ([]*int, error) {
			calls++
			assert.Equal(t, 0, offset)
			one, two := 1, 2
			return []*int{&one, &two}, nil
		}

		var got []int
		for v, err := range pagination.All(t.Context(), 10, fetch) {
			require.NoError(t, err)
			got = append(got, *v)
		}

		assert.Equal(t, []int{1, 2}, got)
		assert.Equal(t, 1, calls, "a page shorter than perPage must stop iteration after the first fetch")
	})

	t.Run("multiple-pages", func(t *testing.T) {
		t.Parallel()

		const perPage = 2
		pages := [][]int{{1, 2}, {3, 4}, {5}}
		var offsetsSeen []int

		fetch := func(ctx context.Context, offset int) ([]*int, error) {
			offsetsSeen = append(offsetsSeen, offset)
			page := pages[0]
			pages = pages[1:]
			out := make([]*int, len(page))
			for i, v := range page {
				out[i] = &v
			}
			return out, nil
		}

		var got []int
		for v, err := range pagination.All(t.Context(), perPage, fetch) {
			require.NoError(t, err)
			got = append(got, *v)
		}

		assert.Equal(t, []int{1, 2, 3, 4, 5}, got)
		assert.Equal(t, []int{0, 2, 4}, offsetsSeen, "offset must advance by the number of items returned on each page")
	})

	t.Run("exact-multiple-of-perPage", func(t *testing.T) {
		t.Parallel()

		const perPage = 2
		pages := [][]int{{1, 2}, {3, 4}, {}}
		var offsetsSeen []int

		fetch := func(ctx context.Context, offset int) ([]*int, error) {
			offsetsSeen = append(offsetsSeen, offset)
			page := pages[0]
			pages = pages[1:]
			out := make([]*int, len(page))
			for i, v := range page {
				out[i] = &v
			}
			return out, nil
		}

		var got []int
		for v, err := range pagination.All(t.Context(), perPage, fetch) {
			require.NoError(t, err)
			got = append(got, *v)
		}

		assert.Equal(t, []int{1, 2, 3, 4}, got)
		assert.Equal(t, []int{0, 2, 4}, offsetsSeen, "a full last page must be followed by one more fetch that returns an empty page")
	})

	t.Run("empty-first-page", func(t *testing.T) {
		t.Parallel()

		var offsetsSeen []int
		fetch := func(ctx context.Context, offset int) ([]*int, error) {
			offsetsSeen = append(offsetsSeen, offset)
			return []*int{}, nil
		}

		var got []int
		for v, err := range pagination.All(t.Context(), 10, fetch) {
			require.NoError(t, err)
			got = append(got, *v)
		}

		assert.Empty(t, got)
		assert.Equal(t, []int{0}, offsetsSeen, "an empty first page must stop iteration after the first fetch")
	})

	t.Run("fetch-error-after-items", func(t *testing.T) {
		t.Parallel()

		const perPage = 2
		wantErr := errors.New("fetch failed")
		var offsetsSeen []int

		fetch := func(ctx context.Context, offset int) ([]*int, error) {
			offsetsSeen = append(offsetsSeen, offset)
			if offset > 0 {
				return nil, wantErr
			}
			one, two := 1, 2
			return []*int{&one, &two}, nil
		}

		type event struct {
			value int
			err   error
		}
		var got []event
		for v, err := range pagination.All(t.Context(), perPage, fetch) {
			if err != nil {
				got = append(got, event{err: err})
				continue
			}
			got = append(got, event{value: *v})
		}

		assert.Equal(t, []event{{value: 1}, {value: 2}, {err: wantErr}}, got, "items from earlier pages must be yielded before the error")
		assert.Equal(t, []int{0, 2}, offsetsSeen, "iteration must stop after a fetch error")
	})

	t.Run("fetch-error", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("fetch failed")
		calls := 0
		fetch := func(ctx context.Context, offset int) ([]*int, error) {
			calls++
			return nil, wantErr
		}

		var gotErr error
		var got []int
		for v, err := range pagination.All(t.Context(), 10, fetch) {
			if err != nil {
				gotErr = err
				continue
			}
			got = append(got, *v)
		}

		assert.Equal(t, wantErr, gotErr)
		assert.Empty(t, got)
		assert.Equal(t, 1, calls, "iteration must stop after a fetch error")
	})

	t.Run("early-stop", func(t *testing.T) {
		t.Parallel()

		const perPage = 2
		pages := [][]int{{1, 2}, {3, 4}, {5}}
		calls := 0

		fetch := func(ctx context.Context, offset int) ([]*int, error) {
			calls++
			page := pages[0]
			pages = pages[1:]
			out := make([]*int, len(page))
			for i, v := range page {
				out[i] = &v
			}
			return out, nil
		}

		var got []int
		for v, err := range pagination.All(t.Context(), perPage, fetch) {
			require.NoError(t, err)
			got = append(got, *v)
			if len(got) == 1 {
				break
			}
		}

		assert.Equal(t, []int{1}, got)
		assert.Equal(t, 1, calls, "breaking out of the range loop must stop further fetches")
	})
}

func TestAllByID(t *testing.T) {
	t.Parallel()

	identity := func(v *int) int { return *v }

	cases := map[string]struct {
		query url.Values
		pages [][]int

		wantQueries []string
		want        []int
	}{
		"single-short-page": {
			query:       url.Values{},
			pages:       [][]int{{9}},
			wantQueries: []string{""},
			want:        []int{9},
		},
		"no-order": {
			query:       url.Values{},
			pages:       [][]int{{9, 7}, {4, 3}, {1}},
			wantQueries: []string{"", "maxId=7", "maxId=3"},
			want:        []int{9, 7, 4, 3, 1},
		},
		"asc": {
			query:       url.Values{"order": {"asc"}},
			pages:       [][]int{{1, 3}, {4, 7}, {}},
			wantQueries: []string{"order=asc", "minId=3&order=asc", "minId=7&order=asc"},
			want:        []int{1, 3, 4, 7},
		},
		"desc-with-range": {
			query:       url.Values{"order": {"desc"}, "minId": {"2"}, "maxId": {"8"}},
			pages:       [][]int{{7, 4}, {3}},
			wantQueries: []string{"maxId=8&minId=2&order=desc", "maxId=4&minId=2&order=desc"},
			want:        []int{7, 4, 3},
		},
		"asc-with-range": {
			query:       url.Values{"order": {"asc"}, "minId": {"2"}, "maxId": {"8"}},
			pages:       [][]int{{3, 4}, {7}},
			wantQueries: []string{"maxId=8&minId=2&order=asc", "maxId=8&minId=4&order=asc"},
			want:        []int{3, 4, 7},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			before := tc.query.Encode()
			var queries []string
			seq := pagination.AllByID(t.Context(), 2, tc.query, identity, func(_ context.Context, query url.Values) ([]*int, error) {
				page := tc.pages[len(queries)]
				queries = append(queries, query.Encode())
				out := make([]*int, len(page))
				for i, v := range page {
					out[i] = &v
				}
				return out, nil
			})

			// The second pass checks that an iterator starts over when it is
			// ranged over again.
			for range 2 {
				queries = nil
				var got []int
				for v, err := range seq {
					require.NoError(t, err)
					got = append(got, *v)
				}
				assert.Equal(t, tc.want, got)
				assert.Equal(t, tc.wantQueries, queries)
			}
			assert.Equal(t, before, tc.query.Encode(), "the base query must not be changed")
		})
	}

	t.Run("break-stops-fetching", func(t *testing.T) {
		t.Parallel()

		calls := 0
		for range pagination.AllByID(t.Context(), 1, url.Values{}, identity, func(context.Context, url.Values) ([]*int, error) {
			calls++
			return []*int{&calls}, nil
		}) {
			break
		}
		assert.Equal(t, 1, calls)
	})

	t.Run("error-on-second-page", func(t *testing.T) {
		t.Parallel()

		wantErr := errors.New("fetch failed")
		calls := 0
		var got []int
		var gotErr error
		for v, err := range pagination.AllByID(t.Context(), 1, url.Values{}, identity, func(context.Context, url.Values) ([]*int, error) {
			calls++
			if calls == 2 {
				return nil, wantErr
			}
			one := 1
			return []*int{&one}, nil
		}) {
			if err != nil {
				assert.Nil(t, v)
				gotErr = err
				continue
			}
			got = append(got, *v)
		}
		assert.Equal(t, []int{1}, got)
		require.ErrorIs(t, gotErr, wantErr)
		assert.Equal(t, 2, calls, "iteration must stop after an error")
	})
}

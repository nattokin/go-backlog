// Package pagination provides generic helpers for iterating over paginated
// Backlog API list endpoints.
package pagination

import (
	"context"
	"iter"
	"maps"
	"net/url"
	"strconv"

	"github.com/nattokin/go-backlog/internal/option"
)

// All returns an iter.Seq2 that drives offset-based pagination over any list endpoint.
// fetch must accept (ctx, offset) and return a page of results.
// Iteration stops when the returned page is shorter than perPage, signalling the last page.
func All[T any](
	ctx context.Context,
	perPage int,
	fetch func(ctx context.Context, offset int) ([]*T, error),
) iter.Seq2[*T, error] {
	return func(yield func(*T, error) bool) {
		offset := 0
		for {
			items, err := fetch(ctx, offset)
			if err != nil {
				yield(nil, err)
				return
			}
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}
			if len(items) < perPage {
				return
			}
			offset += len(items)
		}
	}
}

// AllByID returns an iter.Seq2 that drives ID-based pagination over any list endpoint
// that returns its items in the order of their IDs and accepts `minId` and `maxId`,
// neither of which includes the given ID. The ID can also be another number that the
// endpoint compares with `minId` and `maxId`, such as the version of a history entry.
// fetch must accept (ctx, query) and return a page of results. query is a copy of
// baseQuery that starts after the last item of the previous page: `minId` is set to its
// ID if `order` is "asc", and `maxId` otherwise. The first page is requested with
// baseQuery as is, so a range given in it is kept.
// Iteration stops when the returned page is shorter than perPage, signalling the last page.
func AllByID[T any](
	ctx context.Context,
	perPage int,
	baseQuery url.Values,
	id func(*T) int,
	fetch func(ctx context.Context, query url.Values) ([]*T, error),
) iter.Seq2[*T, error] {
	cursor := option.ParamMaxID.Value()
	if baseQuery.Get(option.ParamOrder.Value()) == "asc" {
		cursor = option.ParamMinID.Value()
	}

	return func(yield func(*T, error) bool) {
		query := maps.Clone(baseQuery)
		for {
			items, err := fetch(ctx, query)
			if err != nil {
				yield(nil, err)
				return
			}
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}
			if len(items) < perPage {
				return
			}
			query = maps.Clone(baseQuery)
			query.Set(cursor, strconv.Itoa(id(items[len(items)-1])))
		}
	}
}

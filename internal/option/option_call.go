package option

import (
	"net/http"
	"net/url"

	"github.com/nattokin/go-backlog/internal/validation"
)

// CaptureHeader returns an option that sets no request parameter and, when
// the call receives a response, passes a copy of its headers to store. It
// keeps any ResponseFunc already set in the CallConfig, so that several such
// options in one call all receive the headers.
//
// target names the argument in the validation error returned when store is
// nil.
func CaptureHeader(target string, store func(http.Header)) *Option {
	return &Option{
		CheckFunc: func() *validation.Error {
			if store == nil {
				return validation.Invalid(target, "must not be nil")
			}
			return nil
		},
		SetFunc: func(url.Values) error { return nil },
		ConfigFunc: func(c *CallConfig) {
			prev := c.ResponseFunc
			c.ResponseFunc = func(r *http.Response) {
				if prev != nil {
					prev(r)
				}
				store(r.Header.Clone())
			}
		},
	}
}

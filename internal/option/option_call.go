package option

import (
	"encoding/json"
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

// CaptureRawJSON returns an option that sets no request parameter and passes
// the JSON body of the response to store, as set out for
// CallConfig.JSONFunc. It keeps any JSONFunc already set in the CallConfig,
// so that several such options in one call all receive the body.
//
// target names the argument in the validation error returned when store is
// nil.
func CaptureRawJSON(target string, store func(json.RawMessage)) *Option {
	return &Option{
		CheckFunc: func() *validation.Error {
			if store == nil {
				return validation.Invalid(target, "must not be nil")
			}
			return nil
		},
		SetFunc: func(url.Values) error { return nil },
		ConfigFunc: func(c *CallConfig) {
			prev := c.JSONFunc
			c.JSONFunc = func(raw json.RawMessage) {
				if prev != nil {
					prev(raw)
				}
				store(raw)
			}
		},
	}
}

package backlog

import (
	"net/http"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
)

// ResponseHeader holds the headers of the response to a call, captured with
// [CaptureHeader]. It embeds [net/http.Header], so its methods, such as Get,
// can be called directly, and the Header field gives the standard type.
//
// The zero value holds no headers.
type ResponseHeader struct {
	http.Header
}

// RateLimitStatus returns the rate limit status reported in the
// X-RateLimit-* headers, or nil when the headers are missing or cannot be
// parsed.
func (h ResponseHeader) RateLimitStatus() *RateLimitStatus {
	return rateLimitStatusFromClient(client.ParseRateLimitStatus(h.Header))
}

// CaptureHeader returns an option that stores the headers of the response to
// the call in h, replacing what h held. Every method accepts it.
//
// The headers are stored for an error response too, so they can be read
// when the method returns an [*APIResponseError]. They are not stored when
// no response is received. With an iterator, such as the one returned by
// [IssueService.All], h holds the headers of the last page fetched.
//
// h must not be nil. Unlike the With options, which build the request,
// CaptureHeader does not change the request.
func CaptureHeader(h *ResponseHeader) RequestOption {
	var store func(http.Header)
	if h != nil {
		store = func(header http.Header) { h.Header = header }
	}
	return &requestOption{opt: option.CaptureHeader("h", store).SetName("CaptureHeader")}
}

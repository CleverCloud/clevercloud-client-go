package client

import "net/http"

// RequestOption changes one request before it is signed and sent. Unlike the
// options given to New, it applies to a single call, not to the client.
type RequestOption func(*http.Request)

// WithRequestHeader sets the header key to value on the request, replacing any
// value the client set itself.
func WithRequestHeader(key, value string) RequestOption {
	return func(req *http.Request) {
		req.Header.Set(key, value)
	}
}

func applyRequestOptions(req *http.Request, opts []RequestOption) {
	for _, opt := range opts {
		if opt != nil {
			opt(req)
		}
	}
}

package httpclient

import (
	"fmt"
	"net/http"
	"time"
)

type userAgentTransport struct {
	base      http.RoundTripper
	userAgent string
}

func (t *userAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-agent", t.userAgent)
	return t.base.RoundTrip(req)
}

func New(timeout time.Duration, userAgent string, maxRedirect int) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: &userAgentTransport{base: http.DefaultTransport, userAgent: userAgent},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirect {
				return fmt.Errorf("max %d redirect reached", maxRedirect)
			}
			return nil
		},
	}
}

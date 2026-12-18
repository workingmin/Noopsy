package aigateway

import (
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

func newChannelProxy(ch Channel, log *slog.Logger) http.Handler {
	target, _ := url.Parse(ch.BaseURL)
	timeout := time.Duration(ch.TimeoutSeconds) * time.Second

	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.URL.Path = joinPath(target.Path, req.URL.Path)
			req.Host = target.Host
			req.Header.Del("Cookie")
			req.Header.Del("Authorization")
			if ch.APIKey != "" {
				req.Header.Set("Authorization", "Bearer "+ch.APIKey)
			}
			req.Header.Set("X-Tap-Channel", ch.Name)
		},
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   20,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: timeout,
			ExpectContinueTimeout: time.Second,
		},
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			code, status := "AI_UPSTREAM_UNAVAILABLE", http.StatusServiceUnavailable
			var netErr net.Error
			if ok := asNetError(err, &netErr); ok && netErr.Timeout() {
				code, status = "AI_TIMEOUT", http.StatusGatewayTimeout
			}
			log.Warn("upstream_failed", "trace_id", r.Header.Get("X-Request-Id"), "channel", ch.Name, "error", err, "code", code)
			writeError(w, r, status, code, "模型线路不可用，请稍后重试或转人工")
		},
		ModifyResponse: func(resp *http.Response) error {
			resp.Header.Set("X-Tap-Channel", ch.Name)
			return nil
		},
	}
	return proxy
}

func joinPath(basePath, requestPath string) string {
	base := strings.TrimSuffix(basePath, "/")
	if base == "" {
		return requestPath
	}
	return base + "/" + strings.TrimPrefix(requestPath, "/")
}

func asNetError(err error, target *net.Error) bool {
	for err != nil {
		if ne, ok := err.(net.Error); ok {
			*target = ne
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

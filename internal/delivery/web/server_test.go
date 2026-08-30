package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProxyHeaders(t *testing.T) {
	tests := []struct {
		name       string
		trustProxy bool
		header     string
		expected   string
	}{
		{name: "trusted", trustProxy: true, header: "203.0.113.42", expected: "203.0.113.42"},
		{name: "ignored", trustProxy: false, header: "203.0.113.42", expected: "192.0.2.10"},
		{name: "invalid", trustProxy: true, header: "not-an-ip", expected: "192.0.2.10"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := &Server{config: ServerConfig{TrustProxy: test.trustProxy}}
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.RemoteAddr = "192.0.2.10:12345"
			request.Header.Set("X-Real-IP", test.header)

			var actual string
			handler := server.proxyHeaders(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				actual = clientIP(r)
			}))
			handler.ServeHTTP(httptest.NewRecorder(), request)

			if actual != test.expected {
				t.Fatalf("client IP = %q, want %q", actual, test.expected)
			}
		})
	}
}

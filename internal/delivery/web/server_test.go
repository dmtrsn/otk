package web

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestServeUploadStreamsTransparentPNGWithoutConversion(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "2026", "09")
	if err := os.MkdirAll(directory, 0750); err != nil {
		t.Fatal(err)
	}
	original := transparentPNGForTest(t)
	if err := os.WriteFile(filepath.Join(directory, "site-logo.png"), original, 0640); err != nil {
		t.Fatal(err)
	}

	server := &Server{config: ServerConfig{UploadDir: root}}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/uploads/2026/09/site-logo.png", nil)
	server.serveUpload(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "image/png" {
		t.Fatalf("Content-Type = %q, want image/png", contentType)
	}
	if !bytes.Equal(response.Body.Bytes(), original) {
		t.Fatal("served PNG differs from the stored source")
	}
}

func transparentPNGForTest(t *testing.T) []byte {
	t.Helper()
	image := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	image.SetNRGBA(0, 0, color.NRGBA{R: 12, G: 34, B: 56, A: 128})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStagedWebApplicationIsServedAtTheNativeRoot(t *testing.T) {
	response := httptest.NewRecorder()
	handler, err := desktopWebHandler()
	if err != nil {
		t.Fatal(err)
	}
	handler.ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
	expected, err := assets.ReadFile("assets/web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	nonce := response.Header().Get("Content-Security-Policy")
	marker := "'nonce-"
	_, suffix, found := strings.Cut(nonce, marker)
	value, _, ended := strings.Cut(suffix, "'")
	if !found || !ended || value == "" {
		t.Fatal("native response has no script nonce")
	}
	expected = []byte(strings.ReplaceAll(string(expected), "__FLAME_RESPONSE_NONCE__", value))
	if response.Code != http.StatusOK || response.Body.String() != string(expected) {
		t.Fatalf("native root does not serve the staged Web index: status=%d", response.Code)
	}
	for _, path := range []string{"/appearance.generated.js", "/fonts/jetbrains-mono.woff2"} {
		expected, err := assets.ReadFile("assets/web" + path)
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), expected) {
			t.Fatalf("native root does not serve the published asset %q: status=%d", path, response.Code)
		}
	}
}

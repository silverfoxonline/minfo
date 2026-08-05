package httpapi

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestStaticAssetsHandlerDisablesIndexCaching(t *testing.T) {
	assets := fstest.MapFS{
		"index.html": {Data: []byte("index")},
		"app.js":     {Data: []byte("app")},
	}
	handler := staticAssetsHandler(fs.FS(assets))

	for _, path := range []string{"/", "/index.html"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if got := response.Header().Get("Cache-Control"); got != "no-cache, no-store, must-revalidate" {
			t.Fatalf("Cache-Control for %s = %q", path, got)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/app.js", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if got := response.Header().Get("Cache-Control"); got != "" {
		t.Fatalf("Cache-Control for hashed asset = %q, want empty", got)
	}
}

package etag_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/KitsuneSemCalda/GoshUI/etag"
	"github.com/a-h/templ"
)

func ExampleRender() {
	handler := func(w http.ResponseWriter, r *http.Request) {
		page := templ.Raw("<h1>Products</h1>")
		if err := etag.Render(w, r, page); err != nil {
			http.Error(w, "render failed", http.StatusInternalServerError)
		}
	}

	first := httptest.NewRecorder()
	handler(first, httptest.NewRequest(http.MethodGet, "/", nil))

	again := httptest.NewRequest(http.MethodGet, "/", nil)
	again.Header.Set("If-None-Match", first.Header().Get("ETag"))
	second := httptest.NewRecorder()
	handler(second, again)

	fmt.Println(first.Code, second.Code)
	// Output: 200 304
}

package etag

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/KitsuneSemCalda/GoshUI/ui"
	"github.com/a-h/templ"
)

func serve(t *testing.T, method, ifNoneMatch string, component templ.Component) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, "/", nil)
	if ifNoneMatch != "" {
		r.Header.Set("If-None-Match", ifNoneMatch)
	}
	w := httptest.NewRecorder()
	if err := Render(w, r, component); err != nil {
		t.Fatal(err)
	}
	return w
}

func TestRender(t *testing.T) {
	page := templ.Raw("<p>hello</p>")
	first := serve(t, http.MethodGet, "", page)
	tag := first.Header().Get("ETag")

	if first.Code != http.StatusOK || first.Body.String() != "<p>hello</p>" || tag == "" {
		t.Fatalf("got %d %q, ETag %q", first.Code, first.Body, tag)
	}
	for name, want := range map[string]string{
		"Content-Type":   "text/html; charset=utf-8",
		"Content-Length": "12",
		"Cache-Control":  "private, no-cache",
		"Vary":           "HX-Request",
	} {
		if got := first.Header().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}

	if other := serve(t, http.MethodGet, tag, templ.Raw("<p>bye</p>")); other.Code != http.StatusOK {
		t.Errorf("changed content: status %d", other.Code)
	}
}

func TestRenderNotModified(t *testing.T) {
	page := templ.Raw("<p>hello</p>")
	tag := serve(t, http.MethodGet, "", page).Header().Get("ETag")

	for _, header := range []string{tag, "W/" + tag, `"old", ` + tag, "*"} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			w := serve(t, method, header, page)
			if w.Code != http.StatusNotModified || w.Body.Len() != 0 || w.Header().Get("ETag") != tag {
				t.Errorf("%s %q: status %d, body %q", method, header, w.Code, w.Body)
			}
		}
	}
}

func TestRenderHead(t *testing.T) {
	w := serve(t, http.MethodHead, "", templ.Raw("<p>hello</p>"))
	if w.Code != http.StatusOK || w.Body.Len() != 0 || w.Header().Get("Content-Length") != "12" {
		t.Errorf("status %d, body %q, headers %v", w.Code, w.Body, w.Header())
	}
}

func TestRenderPostIsNotConditional(t *testing.T) {
	w := serve(t, http.MethodPost, "*", templ.Raw("<p>hello</p>"))
	if w.Code != http.StatusOK || w.Body.Len() == 0 || w.Header().Get("ETag") != "" {
		t.Errorf("status %d, body %q, headers %v", w.Code, w.Body, w.Header())
	}
}

func TestRenderKeepsCallerHeaders(t *testing.T) {
	w := httptest.NewRecorder()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Cookie")
	if err := Render(w, httptest.NewRequest(http.MethodGet, "/", nil), templ.Raw("x")); err != nil {
		t.Fatal(err)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q", got)
	}
	if got := w.Header().Values("Vary"); len(got) != 2 {
		t.Errorf("Vary = %q", got)
	}
}

func TestRenderError(t *testing.T) {
	boom := errors.New("boom")
	failing := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		io.WriteString(w, "partial")
		return boom
	})
	w := httptest.NewRecorder()
	err := Render(w, httptest.NewRequest(http.MethodGet, "/", nil), failing)
	if !errors.Is(err, boom) || w.Body.Len() != 0 || len(w.Header()) != 0 {
		t.Errorf("error %v, body %q, headers %v", err, w.Body, w.Header())
	}
}

// Components must render identically each time, or their tags never match.
func TestComponentTagIsStable(t *testing.T) {
	render := func() string {
		component := ui.Button(ui.ButtonProps{
			Class: "px-8 rounded-full shadow-md",
			Attrs: templ.Attributes{"hx-get": "/a", "hx-target": "#b", "aria-label": "c", "x-data": "{}"},
		})
		return serve(t, http.MethodGet, "", component).Header().Get("ETag")
	}
	want := render()
	for range 50 {
		if got := render(); got != want {
			t.Fatalf("ETag changed from %s to %s", want, got)
		}
	}
}

// Package integration tests the presentation server over HTTP against the fake
// logic API, and the theme against the Tailwind CLI. No browser is involved.
package integration

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/KitsuneSemCalda/GoshUI/test/testapp"
)

func start(t *testing.T) (app, api *httptest.Server) {
	t.Helper()
	api = httptest.NewServer(testapp.LogicAPI())
	app = httptest.NewServer(testapp.New(api.URL, []byte("/* css */")))
	t.Cleanup(api.Close)
	t.Cleanup(app.Close)
	return app, api
}

func read(t *testing.T, response *http.Response, err error) (*http.Response, string) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response, string(body)
}

func TestPage(t *testing.T) {
	app, _ := start(t)
	response, err := http.Get(app.URL)
	response, body := read(t, response, err)

	if response.StatusCode != http.StatusOK || response.Header.Get("ETag") == "" {
		t.Fatalf("status %d, ETag %q", response.StatusCode, response.Header.Get("ETag"))
	}
	// Every HTMX target must exist in the page.
	for _, id := range []string{`id="output"`, `id="email-field"`} {
		if !strings.Contains(body, id) {
			t.Errorf("missing %s", id)
		}
	}
}

func TestRevalidation(t *testing.T) {
	app, _ := start(t)
	for _, path := range []string{"/", "/fragment"} {
		response, err := http.Get(app.URL + path)
		first, _ := read(t, response, err)

		request, err := http.NewRequest(http.MethodGet, app.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("If-None-Match", first.Header.Get("ETag"))
		response, err = http.DefaultClient.Do(request)
		second, body := read(t, response, err)

		if second.StatusCode != http.StatusNotModified || body != "" {
			t.Errorf("%s: status %d, body %q", path, second.StatusCode, body)
		}
	}
}

func TestEmailValidation(t *testing.T) {
	app, _ := start(t)
	for email, invalid := range map[string]bool{"ana@": true, "ana@example.com": false} {
		response, err := http.PostForm(app.URL+"/email", url.Values{"email": {email}})
		response, body := read(t, response, err)

		if response.StatusCode != http.StatusOK || !strings.HasPrefix(body, "<div") {
			t.Fatalf("status %d, body %q", response.StatusCode, body)
		}
		if got := strings.Contains(body, `aria-invalid="true"`); got != invalid {
			t.Errorf("%q: invalid = %v, want %v", email, got, invalid)
		}
		if !strings.Contains(body, `value="`+email+`"`) {
			t.Errorf("%q: value not kept in %s", email, body)
		}
	}
}

func TestLogicAPIDown(t *testing.T) {
	app, api := start(t)
	api.Close()
	response, err := http.PostForm(app.URL+"/email", url.Values{"email": {"a@b.co"}})
	response, _ = read(t, response, err)
	if response.StatusCode != http.StatusBadGateway {
		t.Errorf("status %d", response.StatusCode)
	}
}

func TestStylesheet(t *testing.T) {
	css, err := testapp.CompileCSS("")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		".gosh-button", ".gosh-input", ".gap-stack-md", ".bg-primary", ".md\\:flex-row",
		".gosh-dialog", ".gosh-switch", ".text-muted", ".border-warning", ".bg-danger", `data-theme="dark"`,
		"var(--gosh-color-primary)",
	} {
		if !strings.Contains(string(css), want) {
			t.Errorf("missing %s", want)
		}
	}
}

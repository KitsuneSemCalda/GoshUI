package secure

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHeaders(t *testing.T) {
	handler := Headers(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.WriteHeader(http.StatusTeapot)
	}))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	for name, want := range map[string]string{
		"Content-Security-Policy": ContentSecurityPolicy,
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "no-referrer",
	} {
		if got := w.Result().Header.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if strings.Contains(ContentSecurityPolicy, "unsafe") {
		t.Error("the policy allows unsafe code")
	}
}

func TestHandler(t *testing.T) {
	read := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
		}
	})
	trusting := http.NewCrossOriginProtection()
	if err := trusting.AddTrustedOrigin("https://partner.example"); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		options Options
		size    int
		origin  string
		want    int
	}{
		{"same site", Options{}, 10, "", http.StatusOK},
		{"other site", Options{}, 10, "https://partner.example", http.StatusForbidden},
		{"trusted site", Options{CrossOrigin: trusting}, 10, "https://partner.example", http.StatusOK},
		{"over the default", Options{}, DefaultMaxBody + 1, "", http.StatusRequestEntityTooLarge},
		{"raised limit", Options{MaxBody: 2 * DefaultMaxBody}, DefaultMaxBody + 1, "", http.StatusOK},
	}
	for _, tt := range tests {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Repeat("a", tt.size)))
		if tt.origin != "" {
			r.Header.Set("Origin", tt.origin)
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		}
		w := httptest.NewRecorder()
		Handler(read, tt.options).ServeHTTP(w, r)
		if w.Code != tt.want || w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: status %d, headers %v; want %d", tt.name, w.Code, w.Header(), tt.want)
		}
	}
}

func TestHandlerRejectsNegativeLimit(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	Handler(http.NotFoundHandler(), Options{MaxBody: -1})
}

func TestHTMXConfig(t *testing.T) {
	var config map[string]any
	if err := json.Unmarshal([]byte(HTMXConfig), &config); err != nil {
		t.Fatal(err)
	}
	if config["historyCacheSize"] != 0.0 || config["allowEval"] != false {
		t.Errorf("config = %v", config)
	}
}

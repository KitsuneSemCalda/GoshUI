// Package testapp is a small Gosh application used by the integration and
// end-to-end tests. It has the two servers of the architecture: a presentation
// server that renders GoshUI components and a fake logic API.
package testapp

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/KitsuneSemCalda/GoshUI/etag"
	"github.com/a-h/templ"
)

// htmx 2.0.11, from https://github.com/bigskysoftware/htmx (0BSD license).
//
//go:embed htmx.min.js
var htmx []byte

type validation struct {
	Error string `json:"error"`
}

// LogicAPI is the fake logic API. It owns the business rules.
func LogicAPI() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /emails/validate", func(w http.ResponseWriter, r *http.Request) {
		var result validation
		local, domain, found := strings.Cut(r.FormValue("email"), "@")
		if !found || local == "" || !strings.Contains(domain, ".") {
			result.Error = "Enter a valid e-mail."
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
	return mux
}

// New returns the presentation server, which calls the logic API at apiURL and
// serves css as its stylesheet.
func New(apiURL string, css []byte) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, page())
	})
	mux.HandleFunc("GET /fragment", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, fragment())
	})
	mux.HandleFunc("POST /email", func(w http.ResponseWriter, r *http.Request) {
		email := r.FormValue("email")
		result, err := validate(apiURL, email)
		if err != nil {
			http.Error(w, "logic API unavailable", http.StatusBadGateway)
			return
		}
		render(w, r, emailField(email, result.Error))
	})
	mux.HandleFunc("GET /app.css", asset("text/css; charset=utf-8", css))
	mux.HandleFunc("GET /htmx.min.js", asset("text/javascript; charset=utf-8", htmx))
	return mux
}

func validate(apiURL, email string) (validation, error) {
	var result validation
	response, err := http.PostForm(apiURL+"/emails/validate", url.Values{"email": {email}})
	if err != nil {
		return result, err
	}
	defer response.Body.Close()
	err = json.NewDecoder(response.Body).Decode(&result)
	return result, err
}

func render(w http.ResponseWriter, r *http.Request, component templ.Component) {
	if err := etag.Render(w, r, component); err != nil {
		http.Error(w, "render failed", http.StatusInternalServerError)
	}
}

func asset(contentType string, body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.Write(body)
	}
}

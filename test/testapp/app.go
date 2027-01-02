// Package testapp is a small Gosh application used by the integration and
// end-to-end tests. It has the two servers of the architecture: a presentation
// server that renders GoshUI components and a fake logic API.
package testapp

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/KitsuneSemCalda/GoshUI/etag"
	"github.com/KitsuneSemCalda/GoshUI/secure"
	"github.com/KitsuneSemCalda/GoshUI/theme"
	"github.com/KitsuneSemCalda/GoshUI/ui"
	"github.com/a-h/templ"
)

// htmx 2.0.11, from https://github.com/bigskysoftware/htmx (0BSD license).
//
//go:embed htmx.min.js
var htmx []byte

// The CSP build of Alpine.js 3.17.6, from https://github.com/alpinejs/alpine (MIT license).
//
//go:embed alpine.min.js
var alpine []byte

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
	// Every component has to work under the strict policy.
	mux.Handle("GET /components", secure.Headers(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("HX-Target") == "pages" {
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			render(w, r, pager(min(max(page, 1), 9)))
			return
		}
		render(w, r, components(r.URL.Query().Get("theme")))
	})))
	mux.HandleFunc("POST /validate", func(w http.ResponseWriter, r *http.Request) {
		value, message := r.FormValue("nick"), ""
		if len(value) < 3 {
			message = "Too short."
		}
		render(w, r, nickname(value, message))
	})
	mux.HandleFunc("POST /meeting", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, meeting(ui.FieldProps{ID: "meeting", Name: "meeting", Label: "Meeting time", Error: "Too early.", ValidateURL: "/meeting"}))
	})
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(700 * time.Millisecond)
		render(w, r, fragment())
	})
	mux.HandleFunc("GET /job", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, job())
	})
	mux.HandleFunc("POST /brief", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, brief())
	})
	mux.HandleFunc("POST /tags", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		render(w, r, sent(strings.Join(r.PostForm["skill"], "+")))
	})
	mux.HandleFunc("GET /activity", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, activity())
	})
	mux.HandleFunc("GET /places", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		// Choices that no longer follow from those above are dropped.
		render(w, r, destination(ui.CascadePath(places(), r.Form["destination"])))
	})
	mux.HandleFunc("GET /cities", func(w http.ResponseWriter, r *http.Request) {
		var found []ui.Option
		query := strings.ToLower(r.FormValue("city-query"))
		for _, name := range []string{"Recife", "Rio de Janeiro", "Salvador"} {
			if query != "" && strings.HasPrefix(strings.ToLower(name), query) {
				found = append(found, ui.Option{Value: strings.ToLower(name), Label: name})
			}
		}
		render(w, r, ui.ComboboxOptions("city", found))
	})
	mux.HandleFunc("POST /toast", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, saved())
	})
	// An empty answer removes the tag.
	mux.HandleFunc("DELETE /tag", func(http.ResponseWriter, *http.Request) {})
	month := func(r *http.Request) time.Time {
		m, _ := time.Parse("2006-01", r.URL.Query().Get("month"))
		return m
	}
	mux.HandleFunc("GET /due", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, dueCalendar(month(r), r.URL.Query().Get("due")))
	})
	mux.HandleFunc("GET /birth", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, birthCalendar(month(r)))
	})
	mux.HandleFunc("GET /due-sent", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		render(w, r, sent(r.Form.Get("due")+"|"+r.Form.Get("birth")+"|"+strings.Join(r.Form["squad"], ",")))
	})
	mux.HandleFunc("GET /tree", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, ui.TreeNodes([]ui.TreeNode{{Label: "remote file"}}))
	})
	mux.HandleFunc("GET /log", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, moreLog())
	})
	mux.HandleFunc("POST /width", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("GET /picks", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		picks := strings.Join(r.Form["day"], ",") + "|" + strings.Join(r.Form["addon"], ",") + "|" + r.Form.Get("plan")
		render(w, r, sent(picks))
	})
	mux.HandleFunc("POST /genres", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		values, message := r.PostForm["genre"], ""
		if len(values) < 2 {
			message = "Choose both."
		}
		render(w, r, genres(values, message))
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, ui.StatusDot(ui.StatusDotProps{Label: "Online", Status: ui.StatusSuccess}))
	})
	mux.HandleFunc("GET /sync", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, ui.ProgressCircle(ui.ProgressCircleProps{Label: "Sync", Value: 100, ShowValue: true}))
	})
	mux.HandleFunc("GET /choices", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, sent(r.FormValue("view")+"+"+r.FormValue("score")))
	})
	mux.HandleFunc("GET /members", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, sortable(r.URL.Query().Get("sort")))
	})
	mux.HandleFunc("GET /visits", func(w http.ResponseWriter, r *http.Request) {
		var found []ui.Option
		if r.FormValue("visit-query") != "" {
			found = []ui.Option{{Value: "porto", Label: "Visit porto"}}
		}
		render(w, r, ui.ComboboxOptions("visit", found))
	})
	mux.HandleFunc("POST /visits/validate", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		render(w, r, ui.MultiCombobox(visits(r.PostForm["visit"])))
	})
	mux.HandleFunc("GET /load", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, ui.Heatmap(loadProps(true)))
	})
	mux.HandleFunc("GET /traffic", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, traffic(true))
	})
	mux.HandleFunc("GET /report", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("report"))
	})
	mux.HandleFunc("GET /new-sent", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		typed := r.Form.Get("sign-typed")
		if typed != "" {
			typed = "|" + typed
		}
		render(w, r, sent(strings.Join([]string{r.Form.Get("price"), r.Form.Get("bold"), strings.Join(r.Form["mark"], ","), r.Form.Get("brand"), strconv.FormatBool(r.Form.Get("sign") != "" && ui.ValidateSignature(r.Form.Get("sign")) == nil)}, "|")+typed))
	})
	mux.HandleFunc("POST /pin", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, sent(r.PostFormValue("otp")))
	})
	// The application keeps no state: a cancel answers with the first value.
	mux.HandleFunc("GET /town", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, town("Recife"))
	})
	mux.HandleFunc("GET /town/edit", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, townForm("Recife", ""))
	})
	mux.HandleFunc("POST /town", func(w http.ResponseWriter, r *http.Request) {
		if value := r.PostFormValue("town"); len(value) >= 3 {
			render(w, r, town(value))
		} else {
			render(w, r, townForm(value, "Too short."))
		}
	})
	mux.HandleFunc("GET /wide.svg", asset("image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="400" height="100"><rect width="400" height="100" fill="gray"/></svg>`)))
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
	mux.HandleFunc("GET /goshui.js", asset("text/javascript; charset=utf-8", theme.Script))
	mux.HandleFunc("GET /alpine.min.js", asset("text/javascript; charset=utf-8", alpine))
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

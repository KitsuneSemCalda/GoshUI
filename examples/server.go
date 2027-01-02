package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/KitsuneSemCalda/GoshUI/etag"
	"github.com/KitsuneSemCalda/GoshUI/secure"
	"github.com/KitsuneSemCalda/GoshUI/theme"
	"github.com/KitsuneSemCalda/GoshUI/ui"
	"github.com/KitsuneSemCalda/GoshUI/upload"
	"github.com/a-h/templ"
)

//go:embed static
var static embed.FS

const pageSize = 5

// maxPhoto is the size limit of the profile photo, in the browser and here.
const maxPhoto = 1 << 20

// maxBody is above every form of the application, the upload included.
const maxBody = 2 << 20

// newServer returns the presentation server. It renders GoshUI components and
// asks the logic API for everything else.
func newServer(api client) http.Handler {
	mux := http.NewServeMux()

	files, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(files)))
	mux.HandleFunc("GET /static/goshui.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(theme.Script)
	})

	// list builds one page of the users table.
	list := func(query string, page int) (userList, error) {
		users, err := api.users(query)
		if err != nil {
			return userList{}, err
		}
		pages := max(1, (len(users)+pageSize-1)/pageSize)
		page = min(max(page, 1), pages)
		start := (page - 1) * pageSize
		return userList{
			Users: users[start:min(start+pageSize, len(users))],
			Query: query, Page: page, Pages: pages,
		}, nil
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.FormValue("page"))
		data, err := list(r.FormValue("q"), page)
		if err != nil {
			fail(w, err)
			return
		}
		// Search and pagination ask only for the table.
		if r.Header.Get("HX-Target") == "users" {
			render(w, r, userTable(data))
			return
		}
		render(w, r, usersPage(themeOf(r), data))
	})

	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		form := userForm{Name: r.FormValue("name"), Email: r.FormValue("email"), Role: r.FormValue("role")}
		// Only the options of the select may be echoed back into it.
		if !slices.ContainsFunc(roles, hasValue(form.Role)) {
			form.Role = ""
		}
		errs, err := api.create(url.Values{"name": {form.Name}, "email": {form.Email}, "role": {form.Role}})
		if err != nil {
			fail(w, err)
			return
		}
		if len(errs) > 0 {
			form.Errors = errs
			render(w, r, userFields(form))
			return
		}
		data, err := list("", 1)
		if err != nil {
			fail(w, err)
			return
		}
		// The form targets its fields. On success, change the targets instead.
		w.Header().Set("HX-Retarget", "#users")
		w.Header().Set("HX-Reswap", "outerHTML")
		render(w, r, userCreated(data))
	})

	mux.HandleFunc("DELETE /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if err := api.delete(id); err != nil {
			fail(w, err)
			return
		}
		data, err := list("", 1)
		if err != nil {
			fail(w, err)
			return
		}
		render(w, r, userDeleted(data))
	})

	mux.HandleFunc("GET /signin", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, signinPage(themeOf(r)))
	})
	mux.HandleFunc("POST /signin", func(w http.ResponseWriter, r *http.Request) {
		form := signin{Email: r.PostFormValue("email")}
		found, err := api.signIn(form.Email, r.PostFormValue("password"))
		if err != nil {
			fail(w, err)
			return
		}
		form.Name = found.Name
		// One message for both, so as not to say which e-mails exist.
		form.Failed = found.Name == ""
		render(w, r, signinForm(form))
	})

	mux.HandleFunc("GET /signup", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, signupPage(themeOf(r)))
	})
	mux.HandleFunc("POST /signup/name", func(w http.ResponseWriter, r *http.Request) {
		name := r.FormValue("name")
		render(w, r, signupName(name, checkName(name)))
	})
	mux.HandleFunc("POST /signup", func(w http.ResponseWriter, r *http.Request) {
		form := signup{
			Name: r.FormValue("name"), Plan: r.FormValue("plan"),
			// A browser sends each line break as two characters, and maxlength
			// counts it as one.
			About: strings.ReplaceAll(r.FormValue("about"), "\r\n", "\n"),
			Terms: r.FormValue("terms") != "",
		}
		if !slices.ContainsFunc(plans, hasValue(form.Plan)) {
			form.Plan = ""
		}
		form.Errors = Errors{}
		if message := checkName(form.Name); message != "" {
			form.Errors["name"] = message
		}
		if len(r.FormValue("password")) < 8 {
			form.Errors["password"] = "Use at least 8 characters."
		}
		// The maxlength of the textarea is only a hint to the browser.
		if utf8.RuneCountInString(form.About) > 200 {
			form.Errors["about"] = "Use up to 200 characters."
		}
		// Where the user lives is optional, but not by halves.
		if sent := r.PostForm["place"]; len(sent) > 1 || (len(sent) == 1 && sent[0] != "") {
			form.Place = ui.CascadePath(places, sent)
			if err := ui.ValidateCascade(places, sent); err != nil {
				form.Errors["place"] = "Choose down to the city, or leave the country empty."
			}
		}
		if !form.Terms {
			form.Errors["terms"] = "Accept the terms to continue."
		}
		// A real application sends these rules to the logic API.
		form.Done = len(form.Errors) == 0
		render(w, r, signupForm(form))
	})

	mux.HandleFunc("GET /dashboard", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, dashboardPage(themeOf(r)))
	})
	mux.HandleFunc("GET /settings", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, settingsPage(themeOf(r)))
	})
	mux.HandleFunc("POST /settings/theme", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name: "theme", Value: r.FormValue("theme"), Path: "/",
			MaxAge: 365 * 24 * 3600, HttpOnly: true, SameSite: http.SameSiteLaxMode,
			Secure: r.TLS != nil,
		})
		w.Header().Set("HX-Refresh", "true")
	})
	mux.HandleFunc("POST /settings/alerts", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, alertsSaved(r.FormValue("alerts") != ""))
	})

	mux.HandleFunc("GET /settings/activity", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, activity([]string{"Signed in", "Changed the theme", "Saved the profile"}))
	})
	mux.HandleFunc("GET /cities", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, ui.ComboboxOptions("city", searchCities(r.FormValue("city-query"))))
	})
	mux.HandleFunc("POST /settings/profile", func(w http.ResponseWriter, r *http.Request) {
		if _, err := upload.Files(w, r, "photo", upload.Limits{MaxSize: maxPhoto}); err != nil {
			log.Print(err)
			render(w, r, profileSaved(ui.StatusDanger, "Send one photo of up to 1 MB."))
			return
		}
		render(w, r, profileSaved(ui.StatusSuccess, "Profile saved."))
	})

	// Sets the security headers, refuses state-changing requests from other
	// sites and bounds every request body.
	return secure.Handler(mux, secure.Options{MaxBody: maxBody})
}

// themeOf returns the chosen theme, following the system by default.
func themeOf(r *http.Request) string {
	if cookie, err := r.Cookie("theme"); err == nil && slices.ContainsFunc(themes, hasValue(cookie.Value)) {
		return cookie.Value
	}
	return "system"
}

func render(w http.ResponseWriter, r *http.Request, component templ.Component) {
	if err := etag.Render(w, r, component); err != nil {
		log.Print(err)
		http.Error(w, "render failed", http.StatusInternalServerError)
	}
}

func fail(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "logic API unavailable", http.StatusBadGateway)
}

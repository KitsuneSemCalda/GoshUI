package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// User is what the logic API returns.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// demoPassword is that of every user of this example.
const demoPassword = "example-password"

// session is who signed in. The Name is empty when the credentials are wrong.
type session struct {
	Name string `json:"name"`
}

// Errors maps a form field to what is wrong with it.
type Errors map[string]string

// logicAPI stands for the second server of a Gosh application. It owns the data
// and the business rules, and speaks JSON. In a real project it is another
// program, written in Go, Rails or anything else.
func logicAPI() http.Handler {
	var (
		mu    sync.Mutex
		next  = 1
		users []User
	)
	add := func(user User) {
		user.ID, next = next, next+1
		users = append(users, user)
	}
	for _, name := range []string{"Ana Souza", "Bruno Lima", "Carla Dias", "Davi Rocha", "Elisa Nunes", "Fabio Melo", "Gabi Reis"} {
		email := strings.ToLower(strings.Fields(name)[0]) + "@example.com"
		add(User{Name: name, Email: email, Role: "reader"})
	}

	reply := func(w http.ResponseWriter, value any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(value)
	}

	mux := http.NewServeMux()
	// The credentials are checked here, never in the presentation server. A
	// real logic API stores password hashes, limits the attempts and answers
	// with a session.
	mux.HandleFunc("POST /sessions", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		var found session
		email := strings.TrimSpace(r.PostFormValue("email"))
		i := slices.IndexFunc(users, func(u User) bool { return strings.EqualFold(u.Email, email) })
		if i >= 0 && r.PostFormValue("password") == demoPassword {
			found.Name = users[i].Name
		}
		reply(w, found)
	})
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		query := strings.ToLower(r.FormValue("q"))
		found := []User{}
		for _, user := range users {
			if strings.Contains(strings.ToLower(user.Name+" "+user.Email), query) {
				found = append(found, user)
			}
		}
		reply(w, found)
	})
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		user := User{
			Name:  strings.TrimSpace(r.FormValue("name")),
			Email: strings.TrimSpace(r.FormValue("email")),
			Role:  r.FormValue("role"),
		}
		errs := Errors{}
		if user.Name == "" {
			errs["name"] = "Enter a name."
		}
		local, domain, found := strings.Cut(user.Email, "@")
		switch {
		case !found || local == "" || !strings.Contains(domain, "."):
			errs["email"] = "Enter a valid e-mail."
		case slices.ContainsFunc(users, func(u User) bool { return strings.EqualFold(u.Email, user.Email) }):
			errs["email"] = "This e-mail is already registered."
		}
		if user.Role != "admin" && user.Role != "reader" {
			errs["role"] = "Choose a role."
		}
		if len(errs) == 0 {
			add(user)
		}
		reply(w, errs)
	})
	mux.HandleFunc("DELETE /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		users = slices.DeleteFunc(users, func(u User) bool { return u.ID == id })
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

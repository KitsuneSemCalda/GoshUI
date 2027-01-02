package main

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func start(t *testing.T) string {
	t.Helper()
	api := httptest.NewServer(logicAPI())
	t.Cleanup(api.Close)
	app := httptest.NewServer(newServer(newClient(api.URL)))
	t.Cleanup(app.Close)
	return app.URL
}

// send does a request and fails unless it answers 200 with all the wanted text.
func send(t *testing.T, method, address string, form url.Values, header http.Header, wants ...string) (*http.Response, string) {
	t.Helper()
	request, err := http.NewRequest(method, address, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	if header != nil {
		request.Header = header
	}
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("%s %s: status %d: %s", method, address, response.StatusCode, body)
	}
	for _, want := range wants {
		if !strings.Contains(string(body), want) {
			t.Errorf("%s %s: missing %q in %s", method, address, want, body)
		}
	}
	return response, string(body)
}

func TestSignin(t *testing.T) {
	app := start(t)
	send(t, "GET", app+"/signin", nil, nil, `id="signin"`, demoPassword)

	// A wrong password and an unknown e-mail get the same answer.
	for _, form := range []url.Values{
		{"email": {"ana@example.com"}, "password": {"wrong-secret"}},
		{"email": {"nobody@example.com"}, "password": {demoPassword}},
	} {
		_, body := send(t, "POST", app+"/signin", form, nil, "E-mail or password is wrong.")
		if strings.Contains(body, form.Get("password")) && form.Get("password") != demoPassword {
			t.Errorf("the password was sent back: %s", body)
		}
	}
	form := url.Values{"email": {"Ana@example.com"}, "password": {demoPassword}}
	send(t, "POST", app+"/signin", form, nil, "Signed in as Ana Souza.")
}

func TestSignupPlace(t *testing.T) {
	app := start(t)
	base := url.Values{"name": {"Hugo"}, "password": {"long-enough"}, "plan": {"free"}, "terms": {"on"}}
	for name, test := range map[string]struct {
		place []string
		want  string
	}{
		"none":     {[]string{""}, "Your account is ready."},
		"complete": {[]string{"br", "pe", "recife"}, "Your account is ready."},
		"partial":  {[]string{"br", ""}, "Choose down to the city"},
		"forged":   {[]string{"br", "lisboa", "sintra"}, "Choose down to the city"},
	} {
		t.Run(name, func(t *testing.T) {
			form := url.Values{"place": test.place}
			for key, value := range base {
				form[key] = value
			}
			send(t, "POST", app+"/signup", form, nil, test.want)
		})
	}
}

// Without HTMX, a form with no method would put what was typed, passwords
// included, in the address.
func TestFormsPost(t *testing.T) {
	app := start(t)
	for _, path := range []string{"/", "/signin", "/signup", "/settings"} {
		_, body := send(t, "GET", app+path, nil, nil)
		if n, posts := strings.Count(body, "<form"), strings.Count(body, `<form method="post"`)+strings.Count(body, `<form method="dialog"`); n != posts {
			t.Errorf("%s: %d forms, %d with a method: %s", path, n, posts, body)
		}
	}
}

func TestPages(t *testing.T) {
	app := start(t)
	send(t, "GET", app, nil, nil, "Ana Souza", `id="new-user"`, `id="toasts"`)
	send(t, "GET", app+"/signup", nil, nil, `id="signup"`)
	send(t, "GET", app+"/settings", nil, nil, `id="theme"`)
	send(t, "GET", app+"/dashboard", nil, nil, `id="labels-field"`)
	send(t, "GET", app+"/static/goshui.js", nil, nil, "showModal")
	send(t, "GET", app+"/static/htmx.min.js", nil, nil, "htmx")
	send(t, "GET", app+"/static/alpine.min.js", nil, nil, "alpine:init")
	send(t, "GET", app+"/settings/activity", nil, nil, "Signed in")
}

func TestUsers(t *testing.T) {
	app := start(t)

	_, table := send(t, "GET", app+"/?q=bruno", nil, http.Header{"Hx-Target": {"users"}}, "Bruno Lima")
	if strings.Contains(table, "<html") || strings.Contains(table, "Ana Souza") {
		t.Errorf("search = %s", table)
	}
	send(t, "GET", app+"/?page=2", nil, nil, "Gabi Reis")
	send(t, "GET", app+"/?q=nobody", nil, nil, "No users match")

	invalid := url.Values{"name": {"Hugo"}, "email": {"ana@example.com"}, "role": {"root"}}
	send(t, "POST", app+"/users", invalid, nil, "already registered", "Choose a role", `value="Hugo"`)

	valid := url.Values{"name": {"Hugo Alves"}, "email": {"hugo@example.com"}, "role": {"admin"}}
	response, _ := send(t, "POST", app+"/users", valid, nil, "User created", `hx-swap-oob="true"`)
	if response.Header.Get("HX-Retarget") != "#users" {
		t.Error("missing HX-Retarget")
	}

	_, after := send(t, "DELETE", app+"/users/1", nil, nil, "User deleted")
	if strings.Contains(after, "Ana Souza") {
		t.Error("the user was not deleted")
	}
}

func TestSignup(t *testing.T) {
	app := start(t)
	_, body := send(t, "POST", app+"/signup", url.Values{"password": {"short7!"}}, nil,
		"Enter your name", "at least 8", "Accept the terms")
	if strings.Contains(body, "short7!") {
		t.Error("the password was written back into the page")
	}
	send(t, "POST", app+"/signup/name", url.Values{"name": {" "}}, nil, `id="name-field"`, "Enter your name")
	send(t, "POST", app+"/signup",
		url.Values{"name": {"Ana"}, "password": {"long enough"}, "terms": {"on"}}, nil, "Welcome, Ana")
	// 160 characters for maxlength, 240 bytes as the browser sends them.
	send(t, "POST", app+"/signup",
		url.Values{"name": {"Bia"}, "password": {"long enough"}, "terms": {"on"}, "about": {strings.Repeat("a\r\n", 80)}},
		nil, "Welcome, Bia")
	// A text that is too long is not lost.
	long := strings.Repeat("a", 201)
	send(t, "POST", app+"/signup", url.Values{"about": {long}}, nil, long, "up to 200")
}

func TestSettings(t *testing.T) {
	app := start(t)
	response, _ := send(t, "POST", app+"/settings/theme", url.Values{"theme": {"dark"}}, nil)
	if response.Header.Get("HX-Refresh") != "true" || len(response.Cookies()) != 1 {
		t.Errorf("headers = %v", response.Header)
	}
	send(t, "GET", app+"/settings", nil, http.Header{"Cookie": {"theme=dark"}}, `data-theme="dark"`)
	send(t, "GET", app+"/settings", nil, http.Header{"Cookie": {"theme=x"}}, `data-theme="system"`)
	send(t, "POST", app+"/settings/alerts", url.Values{"alerts": {"on"}}, nil, "turned on")
}

func TestProfile(t *testing.T) {
	app := start(t)
	send(t, "GET", app+"/cities?city-query=rec", nil, nil, `data-value="Recife"`)

	for size, want := range map[int]string{10: "Profile saved", 2 << 20: "up to 1 MB"} {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		file, err := form.CreateFormFile("photo", "me.png")
		if err != nil {
			t.Fatal(err)
		}
		file.Write(make([]byte, size))
		form.Close()

		response, err := http.Post(app+"/settings/profile", form.FormDataContentType(), &body)
		if err != nil {
			t.Fatal(err)
		}
		answer, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || !strings.Contains(string(answer), want) {
			t.Errorf("%d bytes: %s, %v", size, answer, err)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	app := start(t)
	response, _ := send(t, "GET", app, nil, nil, "historyCacheSize")
	for _, name := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy"} {
		if response.Header.Get(name) == "" {
			t.Errorf("missing %s", name)
		}
	}
}

func TestCrossOriginRefused(t *testing.T) {
	request, err := http.NewRequest("DELETE", start(t)+"/users/1", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Sec-Fetch-Site", "cross-site")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusForbidden {
		t.Errorf("status %d", response.StatusCode)
	}
}

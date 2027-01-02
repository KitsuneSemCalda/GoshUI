package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// client is how the presentation server calls the logic API.
type client struct {
	base string
	http *http.Client
}

func newClient(base string) client {
	return client{base: base, http: &http.Client{Timeout: 5 * time.Second}}
}

func (c client) do(method, path string, form url.Values, into any) error {
	request, err := http.NewRequest(method, c.base+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return fmt.Errorf("logic API: %s %s: %s", method, path, response.Status)
	}
	if into == nil {
		return nil
	}
	// A faulty API cannot make this server read without end.
	return json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(into)
}

func (c client) users(query string) (users []User, err error) {
	err = c.do(http.MethodGet, "/users?"+url.Values{"q": {query}}.Encode(), nil, &users)
	return users, err
}

func (c client) create(form url.Values) (errs Errors, err error) {
	err = c.do(http.MethodPost, "/users", form, &errs)
	return errs, err
}

func (c client) delete(id int) error {
	return c.do(http.MethodDelete, "/users/"+strconv.Itoa(id), nil, nil)
}

func (c client) signIn(email, password string) (found session, err error) {
	err = c.do(http.MethodPost, "/sessions", url.Values{"email": {email}, "password": {password}}, &found)
	return found, err
}

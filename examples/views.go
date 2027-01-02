package main

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/KitsuneSemCalda/GoshUI/ui"
)

var (
	roles  = []ui.Option{{Value: "reader", Label: "Reader"}, {Value: "admin", Label: "Administrator"}}
	plans  = []ui.Option{{Value: "free", Label: "Free"}, {Value: "team", Label: "Team"}}
	themes = []ui.Option{{Value: "system", Label: "System"}, {Value: "light", Label: "Light"}, {Value: "dark", Label: "Dark"}}
)

func hasValue(value string) func(ui.Option) bool {
	return func(o ui.Option) bool { return o.Value == value }
}

// searchCities stands for a search that only the server can do.
func searchCities(query string) []ui.Option {
	var found []ui.Option
	query = strings.ToLower(strings.TrimSpace(query))
	for _, city := range []string{"Belém", "Belo Horizonte", "Curitiba", "Fortaleza", "Manaus", "Porto Alegre", "Recife", "Rio de Janeiro", "Salvador", "São Paulo"} {
		if query != "" && strings.Contains(strings.ToLower(city), query) {
			found = append(found, ui.Option{Value: city, Label: city})
		}
	}
	return found
}

// places is small enough to be sent whole with the page.
var places = []ui.CascadeOption{
	{Value: "br", Label: "Brazil", Children: []ui.CascadeOption{
		{Value: "pe", Label: "Pernambuco", Children: []ui.CascadeOption{{Value: "recife", Label: "Recife"}}},
		{Value: "sp", Label: "São Paulo", Children: []ui.CascadeOption{{Value: "campinas", Label: "Campinas"}}},
	}},
	{Value: "pt", Label: "Portugal", Children: []ui.CascadeOption{
		{Value: "lisboa", Label: "Lisboa", Children: []ui.CascadeOption{{Value: "sintra", Label: "Sintra"}}},
	}},
}

func checkName(name string) string {
	if strings.TrimSpace(name) == "" {
		return "Enter your name."
	}
	return ""
}

type userList struct {
	Users       []User
	Query       string
	Page, Pages int
}

func (l userList) url(page int) string {
	return "/?" + url.Values{"q": {l.Query}, "page": {strconv.Itoa(page)}}.Encode()
}

type userForm struct {
	Name, Email, Role string
	Errors            Errors
}

type signup struct {
	Name, About, Plan string
	Terms, Done       bool
	Place             []string
	Errors            Errors
}

type signin struct {
	Email, Name string
	Failed      bool
}

// nav marks the current section.
func nav(current string) []ui.NavItem {
	items := []ui.NavItem{
		{Label: "Users", Href: "/"},
		{Label: "Sign in", Href: "/signin"},
		{Label: "Sign up", Href: "/signup"},
		{Label: "Dashboard", Href: "/dashboard"},
		{Label: "Settings", Href: "/settings"},
	}
	for i := range items {
		items[i].Current = items[i].Href == current
	}
	return items
}

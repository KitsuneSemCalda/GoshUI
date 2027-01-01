package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
)

func assertRejected(t *testing.T, c templ.Component) {
	t.Helper()
	var out strings.Builder
	if err := c.Render(context.Background(), &out); err == nil || out.Len() != 0 {
		t.Errorf("rendered %q", out.String())
	}
}

func TestAvatarAttributesAreNotDuplicated(t *testing.T) {
	got := render(t, Avatar(AvatarProps{Name: "Ana", Src: "/a.png", Attrs: templ.Attributes{"id": "me", "hx-get": "/me"}}))
	for _, attribute := range []string{`id="me"`, `hx-get="/me"`} {
		if strings.Count(got, attribute) != 1 {
			t.Errorf("want %s once in %s", attribute, got)
		}
	}
	assertRejected(t, Avatar(AvatarProps{Name: "Ana", Src: "/a.png", Attrs: templ.Attributes{"x-data": "own"}}))
}

func TestRadioGroupDoesNotDropInclude(t *testing.T) {
	assertRejected(t, RadioGroup(RadioGroupProps{
		ID: "r", Name: "r", Label: "R", Options: []Option{{Value: "a", Label: "A"}},
		ValidateURL: "/v", Attrs: templ.Attributes{"hx-include": "#other"},
	}))
}

func TestToastRejectsDurationThatNeverEnds(t *testing.T) {
	for _, duration := range []time.Duration{-time.Second, time.Microsecond} {
		assertRejected(t, Toast(ToastProps{Region: "toasts", Duration: duration}))
	}
}

func TestPaginationLinksKeepTheFocus(t *testing.T) {
	props := PaginationProps{Page: 2, Pages: 3, URL: pageURL}
	if got := render(t, Pagination(props)); strings.Contains(got, ` id="`) {
		t.Errorf("ids without Target: %s", got)
	}
	props.Target = "list"
	assertContains(t, Pagination(props), `id="list-prev"`, `id="list-page-1"`, `id="list-page-3"`, `id="list-next"`)
}

func TestOnlyDangerToastInterrupts(t *testing.T) {
	assertContains(t, Toast(ToastProps{Region: "t", Status: StatusDanger}), `role="alert"`)
	if got := render(t, Toast(ToastProps{Region: "t"})); strings.Contains(got, `role="alert"`) {
		t.Errorf("unexpected alert: %s", got)
	}
}

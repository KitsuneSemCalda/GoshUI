//go:build e2e

// Package e2e drives the test application in a real browser with Playwright.
// GOSHUI_BROWSER selects chromium (default), firefox or webkit.
package e2e

import (
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/KitsuneSemCalda/GoshUI/test/testapp"
	"github.com/mxschmitt/playwright-go"
)

var (
	browser playwright.Browser
	css     []byte
	expect  = playwright.NewPlaywrightAssertions()
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	var err error
	if css, err = testapp.CompileCSS(""); err != nil {
		log.Print(err)
		return 1
	}
	pw, err := playwright.Run()
	if err != nil {
		log.Printf("start Playwright (run \"mise run e2e:install\" first): %v", err)
		return 1
	}
	defer pw.Stop()
	engines := map[string]playwright.BrowserType{
		"": pw.Chromium, "chromium": pw.Chromium, "firefox": pw.Firefox, "webkit": pw.WebKit,
	}
	engine, ok := engines[os.Getenv("GOSHUI_BROWSER")]
	if !ok {
		log.Printf("unknown GOSHUI_BROWSER %q", os.Getenv("GOSHUI_BROWSER"))
		return 1
	}
	if browser, err = engine.Launch(); err != nil {
		log.Print(err)
		return 1
	}
	defer browser.Close()
	return m.Run()
}

// recorder keeps the status the server sent for each path. The browser hides a
// 304 from the page, so it has to be observed on the server.
type recorder struct {
	mu       sync.Mutex
	statuses map[string][]int
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (r *recorder) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		writer := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(writer, request)
		r.mu.Lock()
		defer r.mu.Unlock()
		r.statuses[request.URL.Path] = append(r.statuses[request.URL.Path], writer.status)
	})
}

func (r *recorder) of(path string) []int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.statuses[path])
}

// open loads the application in a new browser context and fails the test on any
// JavaScript or console error.
func open(t *testing.T) (playwright.Page, *recorder) {
	t.Helper()
	api := httptest.NewServer(testapp.LogicAPI())
	t.Cleanup(api.Close)
	seen := &recorder{statuses: map[string][]int{}}
	app := httptest.NewServer(seen.wrap(testapp.New(api.URL, css)))
	t.Cleanup(app.Close)

	context, err := browser.NewContext()
	check(t, err)
	t.Cleanup(func() { context.Close() })
	page, err := context.NewPage()
	check(t, err)
	page.SetDefaultTimeout(5000)

	page.OnPageError(func(err error) { t.Errorf("page error: %v", err) })
	page.OnConsole(func(message playwright.ConsoleMessage) {
		// One test asks for a picture that does not exist.
		if message.Type() == "error" && !(t.Name() == "TestStrictPolicy" && strings.Contains(message.Text(), "script-src")) && !strings.HasSuffix(message.Location().URL, "/missing.png") &&
			// These tests make requests fail on purpose.
			!strings.HasPrefix(t.Name(), "TestLazyFailure") {
			t.Errorf("console error: %s", message.Text())
		}
	})
	// HTMX binds the listeners of swapped elements only when it settles them.
	check(t, page.AddInitScript(playwright.Script{Content: playwright.String(
		"document.addEventListener('securitypolicyviolation', e => console.error('CSP ' + e.violatedDirective + ' ' + e.blockedURI));" +
			"window.settles = 0; document.addEventListener('htmx:afterSettle', () => window.settles++)")}))
	_, err = page.Goto(app.URL)
	check(t, err)
	return page, seen
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// settled waits until HTMX has finished the given number of swaps.
func settled(t *testing.T, page playwright.Page, swaps int) {
	t.Helper()
	_, err := page.WaitForFunction("swaps => window.settles >= swaps", swaps)
	check(t, err)
}

func button(page playwright.Page, name string) playwright.Locator {
	return page.GetByRole("button", playwright.PageGetByRoleOptions{Name: name})
}

func style(t *testing.T, locator playwright.Locator, property string) string {
	t.Helper()
	value, err := locator.Evaluate("(element, property) => getComputedStyle(element)[property]", property)
	check(t, err)
	text, ok := value.(string)
	if !ok {
		t.Fatalf("%s is %T", property, value)
	}
	return text
}

func TestFragmentSwapAndRevalidation(t *testing.T) {
	page, seen := open(t)
	load := button(page, "Load fragment")
	output := page.Locator("#output")

	check(t, load.Click())
	check(t, expect.Locator(output).ToHaveText("Fragment loaded."))

	_, err := output.Evaluate("element => element.textContent = ''", nil)
	check(t, err)
	check(t, load.Click())
	check(t, expect.Locator(output).ToHaveText("Fragment loaded."))

	want := []int{http.StatusOK, http.StatusNotModified}
	if got := seen.of("/fragment"); !slices.Equal(got, want) {
		t.Errorf("statuses = %v, want %v", got, want)
	}
}

func TestFieldSwapKeepsFocusAndStyle(t *testing.T) {
	page, _ := open(t)
	input := page.GetByLabel("E-mail")

	check(t, input.Fill("ana@"))
	check(t, input.Press("Enter"))
	check(t, expect.Locator(page.GetByRole("alert")).ToHaveText("Enter a valid e-mail."))
	check(t, expect.Locator(input).ToHaveAttribute("aria-invalid", "true"))
	check(t, expect.Locator(input).ToBeFocused())
	check(t, expect.Locator(input).ToHaveCSS("border-top-color", "rgb(185, 28, 28)"))
	settled(t, page, 1)

	check(t, input.Fill("ana@example.com"))
	check(t, input.Press("Enter"))
	check(t, expect.Locator(page.GetByRole("alert")).ToHaveCount(0))
	check(t, expect.Locator(input).ToHaveValue("ana@example.com"))
	check(t, expect.Locator(input).ToBeFocused())
}

func TestKeyboard(t *testing.T) {
	page, _ := open(t)
	press := func(key string) {
		t.Helper()
		check(t, page.Keyboard().Press(key))
	}
	focused := func(locator playwright.Locator) {
		t.Helper()
		check(t, expect.Locator(locator).ToBeFocused())
		if got := style(t, locator, "outlineStyle") + " " + style(t, locator, "outlineColor"); got != "solid rgb(0, 95, 204)" {
			t.Errorf("focus outline = %q", got)
		}
	}

	press("Tab")
	focused(button(page, "Load fragment"))
	press("Space")
	check(t, expect.Locator(page.Locator("#output")).ToHaveText("Fragment loaded."))

	press("Tab")
	focused(page.GetByLabel("E-mail"))

	press("Tab")
	summary := page.Locator("summary")
	focused(summary)
	content := page.GetByText("Two business days.")
	check(t, expect.Locator(content).ToBeHidden())
	press("Enter")
	check(t, expect.Locator(content).ToBeVisible())

	press("Tab")
	focused(button(page, "A rather long label"))

	// The disabled button is skipped.
	press("Tab")
	check(t, expect.Locator(button(page, "Disabled")).Not().ToBeFocused())
}

func TestNarrowScreen(t *testing.T) {
	page, _ := open(t)
	check(t, page.SetViewportSize(320, 640))
	overflows, err := page.Evaluate("document.documentElement.scrollWidth > 320")
	check(t, err)
	if overflows != false {
		t.Error("the page scrolls horizontally at 320px")
	}
}

func TestRetheme(t *testing.T) {
	page, _ := open(t)
	load := button(page, "Load fragment")
	check(t, expect.Locator(load).ToHaveCSS("background-color", "rgb(23, 23, 23)"))

	_, err := page.AddStyleTag(playwright.PageAddStyleTagOptions{
		Content: playwright.String(":root { --gosh-color-primary: #f59e0b; }"),
	})
	check(t, err)
	check(t, expect.Locator(load).ToHaveCSS("background-color", "rgb(245, 158, 11)"))
}

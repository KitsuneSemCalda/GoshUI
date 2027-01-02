// Command screenshots writes the pictures of the components shown in docs/. It
// needs tailwindcss on PATH and the Chromium of the end-to-end tests.
//
//	make docs-screenshots
package main

import (
	"cmp"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"

	"github.com/KitsuneSemCalda/GoshUI/test/testapp"
	"github.com/a-h/templ"
	"github.com/mxschmitt/playwright-go"
)

// picture is the landscape shown by the Image and AspectRatio pictures.
const picture = `<svg xmlns="http://www.w3.org/2000/svg" width="640" height="360">` +
	`<rect width="640" height="360" fill="#dbeafe"/><circle cx="500" cy="90" r="45" fill="#facc15"/>` +
	`<path d="M0 360 220 130 360 280 450 200 640 360Z" fill="#166534"/></svg>`

// shot is one picture.
type shot struct {
	Name string
	Body templ.Component
	// Width and Height size the window. Height only matters with Full.
	Width, Height int
	// Full takes the whole window, for what is drawn over the page. Otherwise
	// the picture is cut to the component.
	Full bool
	// Click and Focus are selectors acted on before the picture, and Wait one
	// that has to show up after that.
	Click, Focus, Wait string
	// Type is typed into the first input before the picture.
	Type string
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Dir(file)
	out := filepath.Join(dir, "..", "..", "docs", "images")
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	css, err := testapp.CompileCSS("@source \"" + filepath.Join(dir, "*.templ") + "\";")
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	// The scripts, the stylesheet and POST /toast come from the test application.
	mux.Handle("/", testapp.New("", css))
	mux.HandleFunc("GET /picture.svg", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write([]byte(picture))
	})
	for _, s := range shots {
		mux.Handle("GET /shot/"+s.Name, templ.Handler(page(s.Body)))
	}
	server := httptest.NewServer(mux)
	defer server.Close()

	pw, err := playwright.Run()
	if err != nil {
		return err
	}
	defer pw.Stop()
	browser, err := pw.Chromium.Launch()
	if err != nil {
		return err
	}
	defer browser.Close()

	for _, s := range shots {
		if err := take(browser, server.URL, out, s); err != nil {
			return err
		}
	}
	log.Printf("%d pictures in %s", len(shots), out)
	return nil
}

func take(browser playwright.Browser, url, out string, s shot) error {
	window, err := browser.NewPage(playwright.BrowserNewPageOptions{
		Viewport:          &playwright.Size{Width: cmp.Or(s.Width, 480), Height: cmp.Or(s.Height, 600)},
		DeviceScaleFactor: playwright.Float(2),
		ReducedMotion:     playwright.ReducedMotionReduce,
	})
	if err != nil {
		return err
	}
	defer window.Close()
	if _, err := window.Goto(url+"/shot/"+s.Name, playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateNetworkidle}); err != nil {
		return err
	}
	if s.Click != "" {
		if err := window.Locator(s.Click).First().Click(); err != nil {
			return err
		}
	}
	if s.Type != "" {
		if err := window.Locator("input").First().Fill(s.Type); err != nil {
			return err
		}
	}
	if s.Focus != "" {
		if err := window.Locator(s.Focus).First().Focus(); err != nil {
			return err
		}
	}
	if s.Wait != "" {
		if err := window.Locator(s.Wait).WaitFor(); err != nil {
			return err
		}
	}
	path := filepath.Join(out, s.Name+".png")
	if s.Full {
		_, err = window.Screenshot(playwright.PageScreenshotOptions{Path: &path})
	} else {
		_, err = window.Locator("#shot").Screenshot(playwright.LocatorScreenshotOptions{Path: &path})
	}
	return err
}

// Package secure sets the browser protections of a presentation server.
//
// Wrap the server with Handler, and put HTMXConfig in every page. It does not
// authenticate or authorize anyone.
package secure

import (
	"fmt"
	"net/http"
)

// DefaultMaxBody is the largest request body Handler accepts unless told
// otherwise.
const DefaultMaxBody = 1 << 20

// Options adjusts Handler. The zero value is safe.
type Options struct {
	// MaxBody is the largest request body, in bytes. Raise it above the size of
	// the largest upload. Zero means DefaultMaxBody.
	MaxBody int64
	// CrossOrigin allows trusted origins or paths, such as webhooks. Nil refuses
	// every state-changing request from another site.
	CrossOrigin *http.CrossOriginProtection
}

// Handler protects next: it adds the headers of Headers, refuses state-changing
// requests from other sites and bounds request bodies. It panics if MaxBody is
// negative, since that is a mistake in the program.
func Handler(next http.Handler, options Options) http.Handler {
	if options.MaxBody < 0 {
		panic(fmt.Sprintf("secure: negative MaxBody %d", options.MaxBody))
	}
	if options.MaxBody == 0 {
		options.MaxBody = DefaultMaxBody
	}
	if options.CrossOrigin == nil {
		options.CrossOrigin = http.NewCrossOriginProtection()
	}
	// Headers go outside, so that refusals carry them too.
	return Headers(options.CrossOrigin.Handler(http.MaxBytesHandler(next, options.MaxBody)))
}

// HTMXConfig belongs in the htmx-config meta tag of every page:
//
//	<meta name="htmx-config" content={ secure.HTMXConfig }/>
//
// It keeps HTMX from saving copies of pages in localStorage, from evaluating
// code or running scripts that arrive in responses, from calling other origins
// and from injecting a style element, which ContentSecurityPolicy forbids.
const HTMXConfig = `{"historyCacheSize":0,"allowEval":false,"allowScriptTags":false,"selfRequestsOnly":true,"includeIndicatorStyles":false}`

// ContentSecurityPolicy only allows what the application serves itself, without
// inline scripts, inline styles or eval. It needs the CSP build of Alpine.js.
const ContentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; " +
	"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

var headers = map[string]string{
	"Content-Security-Policy":    ContentSecurityPolicy,
	"X-Content-Type-Options":     "nosniff",
	"Referrer-Policy":            "same-origin",
	"Cross-Origin-Opener-Policy": "same-origin",
}

// Headers adds the security headers to every response of next. A handler can
// replace one with Header().Set, for example to allow pictures from another
// host.
//
// It does not set Strict-Transport-Security, which belongs to whatever
// terminates TLS.
func Headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for name, value := range headers {
			w.Header().Set(name, value)
		}
		next.ServeHTTP(w, r)
	})
}

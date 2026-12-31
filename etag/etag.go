// Package etag serves templ components with ETag revalidation.
//
// The tag is a hash of the rendered HTML, so the component is still rendered on
// every request. What a match saves is sending and parsing the body.
package etag

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// Render writes component as an HTML response with status 200. For GET and HEAD
// requests it sets an ETag and answers 304 Not Modified, with no body, when
// If-None-Match already names it.
//
// Unless the caller has set them, it sends Content-Type as HTML and, on GET and
// HEAD, "Cache-Control: private, no-cache", so browsers always revalidate and
// shared caches do not store the page. It adds "Vary: HX-Request", because one
// URL may serve both a full page and an HTMX fragment.
//
// If rendering fails, nothing is written and the error is returned, leaving the
// response to the caller.
func Render(w http.ResponseWriter, r *http.Request, component templ.Component) error {
	var body bytes.Buffer
	if err := component.Render(r.Context(), &body); err != nil {
		return err
	}

	header := w.Header()
	if header.Get("Content-Type") == "" {
		header.Set("Content-Type", "text/html; charset=utf-8")
	}
	header.Add("Vary", "HX-Request")

	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		sum := sha256.Sum256(body.Bytes())
		tag := `"` + hex.EncodeToString(sum[:16]) + `"`
		header.Set("ETag", tag)
		if header.Get("Cache-Control") == "" {
			header.Set("Cache-Control", "private, no-cache")
		}
		if matches(r.Header.Values("If-None-Match"), tag) {
			w.WriteHeader(http.StatusNotModified)
			return nil
		}
	}

	header.Set("Content-Length", strconv.Itoa(body.Len()))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return nil
	}
	_, err := w.Write(body.Bytes())
	return err
}

// matches reports whether If-None-Match names tag. It uses the weak comparison
// that RFC 9110 requires, so a tag weakened by a compressing proxy still matches.
func matches(values []string, tag string) bool {
	for _, value := range values {
		for candidate := range strings.SplitSeq(value, ",") {
			candidate = strings.TrimSpace(candidate)
			if candidate == "*" || strings.TrimPrefix(candidate, "W/") == tag {
				return true
			}
		}
	}
	return false
}

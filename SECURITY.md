# Security

GoshUI runs on the presentation server of a Gosh application, between the browser and the logic API. This page says what the library does and what stays with the application.

## What GoshUI does

- Escapes all text given to its components. `href` and `src` props go through `templ.URL`, which blocks `javascript:` and other unsafe schemes.
- Rejects `Attrs` that would replace what a component sets, whatever their case.
- Accepts only IDs that cannot change a CSS selector.
- Never writes a password back into the page.
- Refuses links to other sites unless `External` is set, and adds `rel="noopener noreferrer"` to them. `Pagination`, `SortHeader` and `DownloadButton` only link to this site.
- Reads the `gosh-theme` cookie against a fixed list, in `ColorModeFrom`.
- Keeps user values out of its error messages.
- Works under a strict Content Security Policy (`secure.ContentSecurityPolicy`) with the CSP build of Alpine.js.
- Limits uploads with `upload.Files`, which refuses to run if the form was already read.

## What the application must do

| Topic | What to do |
| --- | --- |
| Authentication and authorization | Check every request in the logic API. Hiding a button protects nothing, and `ConfirmDialog` only asks the user |
| Server protections | Wrap the server with `secure.Handler`, which sets the headers, refuses cross-site requests and bounds bodies. Set HSTS where TLS ends |
| HTMX | Put `secure.HTMXConfig` in the `htmx-config` meta tag. By default HTMX keeps copies of pages in `localStorage` |
| Alpine.js | Serve the [CSP build](https://alpinejs.dev/advanced/csp), and write your own components with `Alpine.data` |
| Sessions | Use `HttpOnly`, `Secure` and `SameSite` cookies |
| Private pages | Set `Cache-Control: no-store` before `etag.Render`, which otherwise sends `private, no-cache` |
| Server timeouts | Set them on `http.Server` |
| Validation | Repeat on the server every limit of a field: `Required`, `MaxLength`, `MaxSize`, `Min`, `Max` and the list of options |
| One-time codes | `PinInput` only shapes the input. Check the code on the server, expire it and limit the attempts |
| Signatures | Check what a `SignaturePad` sends with `ui.ValidateSignature`. Limit the length of a typed name |
| Bulk actions | The values of `SelectCell` come from the browser. Check that the user may act on each one |
| Downloads | `DownloadButton` only links. Check that the user may have the file |
| Cascading choices | Check what a `CascadeSelect` sends with `ui.ValidateCascade` |
| Timers | A `Timer` only displays. Enforce deadlines on the server |
| Uploads | `upload.Files` checks size and number. The logic API checks the content and chooses the file name |

## Rules for application code

- `Attrs` are trusted. Never build an attribute name, or the value of an `x-*`, `hx-*`, `on*`, `href`, `action` or `style` attribute, from user data.
- Give your own `<form>` elements `method="post"`, even with `hx-post`: if HTMX does not load, a form with no method puts its values, passwords included, in the address.
- HTMX posts the whole form around a field with `ValidateURL`, passwords included. Do not log the body there, or narrow what is sent with `hx-params` in `Attrs`.
- `Source`, `ValidateURL`, `Action`, `Remove`, `EditURL`, `SaveURL` and `CancelURL` are addresses your code writes. Escape user data placed in them with `url.PathEscape` or `url.Values`.
- Set `External` only for addresses your code chose. Do not derive it from the address of a user. Check a redirect address yourself.
- `Src` of an `Avatar` or `Image`, and its `Fallback`, may point anywhere; the default policy only loads pictures of this site.
- `Text` of a `CopyButton` or `CodeBlock` and `Value` of any field are visible in the page source. A `QRCode` can be read by anyone who sees it.
- `Prose` does not sanitize its content.
- HTML from users, rendered with `templ.Raw`, must be sanitized first. Wrap it in an element with `hx-disable` and `x-ignore`.
- Props that reject bad values, such as an unknown `Value` of a `SelectField`, fail the render. Check what a request sends before echoing it.

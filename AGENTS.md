# AGENTS.md

Guidance for coding agents working on GoshUI. See `README.md` for the project vision.

## Project

GoshUI is a UI component library and design system foundation for the Gosh architecture: Go, Templ, HTMX, Alpine.js and Tailwind CSS. It is inspired by Chakra UI's architectural principles, but it is not a port of it.

## Stack

Each technology has one well-defined responsibility:

| Technology | Responsibility |
| --- | --- |
| Go | Types, contracts, validation and configuration |
| Templ | Composing and rendering components |
| HTML5 | Semantic structure and native behavior |
| HTMX | Server communication and partial DOM updates |
| Tailwind CSS | Utility styling and responsiveness |
| CSS3 | Design tokens, themes, animations and structural styles |
| JavaScript (ES6+) | Specific behavior and DOM integration |
| Alpine.js | Local reactive state and interactions |

Go validation here covers component contracts and configuration. Business validation belongs to the logic API.

This stack is enough for now. Do not add other languages, frameworks or libraries without asking first.

## Choosing a solution

**Use the least complex technology that solves the problem correctly.** Go down this list and stop at the first that does:

1. **HTML5:** native elements and behavior.
2. **CSS or Tailwind:** anything that is only presentation.
3. **Alpine.js:** local state.
4. **HTMX and Go:** communication with the server.
5. **JavaScript (ES6+):** what none of the above covers.

For example, a simple disclosure uses `details` and `summary`. It needs no state machine, JavaScript controller or configuration files to hide a paragraph.

## Architecture

Gosh applications run presentation and logic on separate servers:

```
browser  <->  presentation (Go + Templ)  <->  logic API (Go, Rails or other)  <->  database
```

- The presentation server is a backend-for-frontend: it calls the logic API and returns HTML pages and fragments.
- Business rules, authorization, validation and data access belong to the logic API.
- GoshUI belongs only to the presentation side. Components receive values and render HTML; they never call the API or import application code.

## Current state

Early stage. The module is `github.com/KitsuneSemCalda/GoshUI`, and the components are listed in `README.md`.

| Path | Content |
| --- | --- |
| `ui/` | Components |
| `internal/class/` | Tailwind class merging |
| `internal/qr/` | QR code encoder of `QRCode` |
| `examples/` | Example application, a separate Go module |
| `docs/` | A page per group of components, with screenshots |
| `test/` | Integration and end-to-end tests, with their test application |
| `test/screenshots/` | Takes the pictures of `docs/` (`make docs-screenshots`) |
| `etag/` | Serves components with ETag revalidation (`etag.Render`) |
| `upload/` | Enforces size limits on uploaded files (`upload.Files`) |
| `secure/` | Protections of the server (`secure.Handler`) and HTMX configuration |
| `theme/` | Design tokens and structural styles (`goshui.css`) and component behavior (`goshui.js`) |

Tools are managed with mise (`mise.toml`); run `mise install` to set them up. Tasks are in the `Makefile`; `make` lists them.

```sh
mise exec -- templ generate      # after editing a .templ file
mise exec -- go test -race ./...
mise exec -- go vet ./...
mise exec -- gofmt -l .          # must print nothing
```

Commit the generated `*_templ.go` files: applications that import the module need them.

Tailwind runs through the standalone CLI, without Node. Applications run `go mod vendor` and import `vendor/github.com/KitsuneSemCalda/GoshUI/theme/goshui.css` after `tailwindcss`.

## Foundation

`theme/goshui.css` defines the visual vocabulary: colors, spacing, typography, radius, elevation, motion, breakpoints, focus and layers.

- Tokens are `--gosh-*` properties, mapped to Tailwind utilities with `@theme inline`. Breakpoints are the exception, declared in `@theme`.
- Components use semantic color tokens (`bg-primary`, `text-on-primary`, `border-border`), never palette colors such as `bg-blue-700`.
- Brand palettes belong to the consuming application, which overrides the `--gosh-color-*` properties.
- A brand overrides `primary` together with `on-primary`. Text on the page background uses `foreground`, not `primary`, which may be too light to read there.
- The default theme is light; the dark one is opt-in with `data-theme` on `<html>`. A new color goes in both dark blocks, and every new color pair in `theme/contrast_test.go`.

## Class merging

`internal/class` is our own merger. It only resolves conflicts between the utilities that components set, and keeps any class it does not recognize. When a component sets a new kind of utility, add its group to `internal/class/groups.go` with a test that a caller can override it.

## Principles

- No React, virtual DOM or client-side hydration.
- Compose small components instead of building large configurable ones.
- Add an abstraction only when a real application requirement calls for it.
- Avoid new dependencies unless they are clearly justified.

## Components

- Give each component a typed Go API. Prefer named types and constants over free-form strings for variants and sizes.
- Make zero values produce a sensible default.
- Reject invalid props: the exported constructor validates and returns a component whose render fails. Never fall back silently.
- Put structural styles (layout of the control, focus, disabled) in `theme/goshui.css` under `@layer components` with a `gosh-` class. Keep variants and sizes as utilities in Go.
- Let callers pass extra classes and HTML attributes, including `hx-*`, `x-*` and `aria-*`.
- Style through design tokens and semantic tokens, not hardcoded colors or spacing.
- Write Tailwind class names in full. Classes assembled from string fragments are not detected by Tailwind.

Forms with HTMX: the server answers with the whole `InputField`, swapped with `hx-target="#<id>-field"` and `hx-swap="outerHTML"`. HTMX does not swap 4xx responses by default, so return validation errors with status 200 or configure HTMX to swap them.

## Building a component

Build every component with the whole stack, each part doing its job. Ask of each new one:

1. **Templ and HTML5:** what is the native element? Render the complete initial state on the server.
2. **Tailwind and CSS3:** variants as utilities in Go, structure and tokens in `theme/goshui.css`.
3. **HTMX:** what could come from the server? Offer it as an option, such as `ValidateURL`, `Source` or `Target`. Lazy content uses `lazyAttributes`.
4. **Alpine.js:** what state or interaction stays in the browser? Write an `Alpine.data` named `gosh...` in `theme/goshui.js`. Templates only reference it with `x-data`, `x-bind` and `x-ref`.
5. **JavaScript:** only what Alpine does not cover, such as a browser fallback.

Options are off by default. A control that only works with Alpine is rendered `hidden` and shown by it. A component with nothing for HTMX or Alpine to do, such as a heading, stays plain HTML.

Test each option in the browser, both on the loaded page and after an HTMX swap (`swapped` in `test/e2e`).

## Security

GoshUI runs on the presentation server, so security is a requirement for a component to be complete. See `SECURITY.md`.

- Render user text through Templ, never `templ.Raw`. URL props go through `templ.URL`.
- Reserve with `checkReserved` every attribute the component sets, and validate ids with `checkID`.
- Work under `secure.ContentSecurityPolicy`: no inline script or style, no eval, no `hx-on`. Alpine expressions are only names of properties.
- Limits checked in the browser are repeated on the server.
- A link to another site needs an `External` field and gets `rel="noopener noreferrer"` (`checkExternal`).
- Keep secrets and user values out of error messages.
- Add the new component to `TestUserTextIsEscaped` in `ui/security_test.go`.

## Accessibility

Accessibility is a requirement for a component to be complete:

- Use the correct semantic element before adding ARIA.
- Support keyboard operation and keep focus visible.
- Give controls an accessible name.
- Meet WCAG 2.1 AA contrast.

## Testing

| Level | Command | Covers |
| --- | --- | --- |
| Unit | `make test` | Rendered HTML, class merging, contrast, ETag |
| Integration | `make test-integration` | Presentation server and fake logic API over HTTP; CSS build |
| End-to-end | `make test-e2e` | Chromium with HTMX: swaps, keyboard, focus, 320px, retheming |

`make test-all` runs the three and the tests of `examples/`. `GOSHUI_BROWSER` runs the end-to-end tests in `firefox` or `webkit`. Run `make e2e-install` once before the end-to-end tests.

- Test the rendered HTML of each component, including variants and accessibility attributes.
- Add each new component to `test/testapp/components.templ` and cover its behavior in `test/e2e`.
- `test/` is a separate Go module, so Playwright stays out of the library's `go.mod`. It uses `mxschmitt/playwright-go`, without a Node project.
- After an HTMX swap, an end-to-end test waits for `htmx:afterSettle` before interacting with the new element.
- Run the tests before reporting a change as done.

## Definition of Done

A component is done only when it meets all of these:

| Criterion | How to check |
| --- | --- |
| Renders correctly on the server | HTML tests |
| Semantically valid HTML | Review of the rendered output |
| Documented Go API | Doc comments on every exported name |
| Works with theming | Only semantic tokens; no palette colors |
| Keyboard navigation, when applicable | Native elements; check focus in a browser |
| Responsive behavior | Check at 320px wide |
| Survives HTMX DOM replacement | No client-side setup; stable ids; state comes from props |
| Usage example | `Example` function with `Output` in `ui/*example_test.go` |
| Documented in `docs/` | Section with an example; picture added in `test/screenshots` |
| Automated tests | `make test-all` |
| No unnecessary dependencies | Review of `go.mod` |

Report any criterion that was not checked.

## Git

- The working branch is `dev`; pull requests target `master`.
- Commit or push only when asked.
- Write commit messages as Conventional Commits, such as `feat(ui): add Button component`.

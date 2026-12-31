// Integration and end-to-end tests. A separate module, so their dependencies
// stay out of the library.
module github.com/KitsuneSemCalda/GoshUI/test

go 1.27.5

require (
	github.com/KitsuneSemCalda/GoshUI v0.0.0
	github.com/a-h/templ v0.3.1118
	github.com/mxschmitt/playwright-go v0.6401.0
)

require (
	github.com/deckarep/golang-set/v2 v2.8.0 // indirect
	github.com/go-stack/stack v1.8.1 // indirect
)

replace github.com/KitsuneSemCalda/GoshUI => ../

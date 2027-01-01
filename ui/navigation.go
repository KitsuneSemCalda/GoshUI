package ui

import (
	"errors"
	"fmt"

	"github.com/a-h/templ"
)

// NavItem is a destination of a Breadcrumb or TabNav.
type NavItem struct {
	Label, Href string
	// Current marks the page being shown.
	Current bool
	// External allows an address on another site.
	External bool
}

// NavProps configures a Breadcrumb or TabNav. Items is required.
type NavProps struct {
	// Label names the navigation landmark.
	Label string
	Items []NavItem
	// Class adds classes to the nav element.
	Class string
	// Attrs adds attributes to the nav element, such as hx-boost.
	Attrs templ.Attributes
}

func (p NavProps) validate() error {
	errs := []error{checkClass(p.Attrs), checkReserved(p.Attrs, "aria-label")}
	if len(p.Items) == 0 {
		errs = append(errs, errors.New("Items is required"))
	}
	for i, item := range p.Items {
		if item.Label == "" || item.Href == "" {
			errs = append(errs, fmt.Errorf("item %d needs Label and Href", i))
		}
		if err := checkExternal(item.Href, item.External); err != nil {
			errs = append(errs, fmt.Errorf("item %d: %w", i, err))
		}
	}
	return errors.Join(errs...)
}

func (p NavProps) attributes(label string) templ.Attributes {
	attrs := styled(p.Attrs, p.Class)
	if p.Label != "" {
		label = p.Label
	}
	attrs["aria-label"] = label
	return attrs
}

func (i NavItem) attributes(base string) templ.Attributes {
	return LinkProps{Current: i.Current, External: i.External}.attributes(base)
}

// Breadcrumb renders the path to the current page. Label defaults to
// "Breadcrumb".
func Breadcrumb(props NavProps) templ.Component {
	return validated("Breadcrumb", props.validate(), breadcrumb(props))
}

// TabNav renders links styled as tabs, one page or HTMX request per tab. Label
// defaults to "Sections".
func TabNav(props NavProps) templ.Component {
	return validated("TabNav", props.validate(), tabNav(props))
}

// PaginationProps configures a Pagination. Page, Pages and URL are required.
type PaginationProps struct {
	// Page is the current page, starting at 1.
	Page, Pages int
	// URL returns the address of a page.
	URL func(page int) string
	// Label names the navigation landmark. It defaults to "Pagination".
	Label string
	// Previous and Next name the arrows. They default to the English words.
	Previous, Next string
	// Target is the id of the element that HTMX replaces with the answer of a
	// page link, instead of loading a new page.
	Target string
	// Class adds classes to the nav element.
	Class string
	// Attrs adds attributes to the nav element, such as hx-boost.
	Attrs templ.Attributes
}

// pageNumbers returns the first, last and neighboring pages, with 0 for each
// gap between them.
func pageNumbers(page, pages int) []int {
	var numbers []int
	previous := 0
	for _, n := range []int{1, page - 1, page, page + 1, pages} {
		if n <= previous || n > pages {
			continue
		}
		if n == previous+2 {
			numbers = append(numbers, previous+1)
		} else if n > previous+2 {
			numbers = append(numbers, 0)
		}
		numbers = append(numbers, n)
		previous = n
	}
	return numbers
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// linkAttributes gives a page link a stable id when it swaps Target, so that
// HTMX puts the focus back on it.
func (p PaginationProps) linkAttributes(name string, current bool) templ.Attributes {
	attrs := LinkProps{Current: current}.attributes("gosh-page")
	if p.Target != "" {
		attrs["id"] = p.Target + "-" + name
	}
	return attrs
}

// Pagination renders links between the pages of a list.
func Pagination(props PaginationProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkReserved(props.Attrs, "aria-label")}
	if props.Pages < 1 || props.Page < 1 || props.Page > props.Pages {
		errs = append(errs, fmt.Errorf("Page must be between 1 and Pages, got %d of %d", props.Page, props.Pages))
	}
	if props.URL == nil {
		errs = append(errs, errors.New("URL is required"))
	}
	// Pages of a list are always on this site.
	if props.URL != nil {
		for _, page := range append(pageNumbers(props.Page, props.Pages), props.Page-1, props.Page+1) {
			if page >= 1 && page <= props.Pages && isExternal(props.URL(page)) {
				errs = append(errs, errors.New("URL must return addresses on this site"))
				break
			}
		}
	}
	attrs := styled(props.Attrs, props.Class)
	attrs["aria-label"] = orDefault(props.Label, "Pagination")
	if props.Target != "" {
		errs = append(errs, checkID(props.Target), checkReserved(props.Attrs, "hx-boost", "hx-target", "hx-swap"))
		attrs["hx-boost"] = "true"
		attrs["hx-target"] = "#" + props.Target
		attrs["hx-swap"] = "outerHTML"
	}
	return validated("Pagination", errors.Join(errs...), pagination(props, attrs))
}

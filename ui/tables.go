package ui

import (
	"errors"
	"strings"

	"github.com/a-h/templ"
)

// SortDirection is how a column is sorted. The zero value is SortNone.
type SortDirection int

// Sort directions.
const (
	SortNone SortDirection = iota
	SortAscending
	SortDescending
)

var sortNames = map[SortDirection]string{SortNone: "none", SortAscending: "ascending", SortDescending: "descending"}

var sortGlyphs = map[SortDirection]string{SortNone: "↕", SortAscending: "↑", SortDescending: "↓"}

// SortHeaderProps configures a SortHeader. ID, Label and URL are required.
type SortHeaderProps struct {
	// ID identifies the link, so that HTMX gives it the focus back.
	ID, Label string
	// Sort is how this column is sorted now.
	Sort SortDirection
	// URL answers with the table sorted by this column, the other way round if
	// it already is. It is on this site.
	URL string
	// Target is the id of the element that HTMX replaces with the answer,
	// instead of loading a new page.
	Target string
	// Class adds classes to the header cell.
	Class string
	Attrs templ.Attributes
}

// SortHeader is a column header that sorts a Table. The server does the
// sorting.
func SortHeader(props SortHeaderProps) templ.Component {
	errs := []error{
		checkID(props.ID),
		checkKnown("direction", props.Sort, sortNames),
		checkClass(props.Attrs),
		checkReserved(props.Attrs, "aria-sort", "scope"),
	}
	if strings.TrimSpace(props.Label) == "" || props.URL == "" {
		errs = append(errs, errors.New("Label and URL are required"))
	}
	if isExternal(props.URL) {
		errs = append(errs, errors.New("URL must be on this site"))
	}
	link := templ.Attributes{"id": props.ID, "class": "gosh-sort gosh-link"}
	if props.Target != "" {
		errs = append(errs, checkID(props.Target))
		link["hx-boost"] = "true"
		link["hx-target"] = "#" + props.Target
		link["hx-swap"] = "outerHTML"
	}
	attrs := styled(props.Attrs, props.Class)
	attrs["aria-sort"] = sortNames[props.Sort]
	return validated("SortHeader", errors.Join(errs...), sortHeader(props, attrs, link, sortGlyphs[props.Sort]))
}

// SelectCellProps configures a SelectCell. Name, Value and Label are required.
type SelectCellProps struct {
	// Name is shared by the boxes of the table. An ActionBar with it counts
	// them.
	Name, Value string
	// Label names the box, such as "Select Ana".
	Label   string
	Checked bool
}

// SelectCell is a cell with the box that selects its row. Put the table in a
// form, or include the boxes with hx-include, to send the chosen values. The
// server checks that the user may act on each of them.
func SelectCell(props SelectCellProps) templ.Component {
	var err error
	if props.Name == "" || props.Value == "" || strings.TrimSpace(props.Label) == "" {
		err = errors.New("Name, Value and Label are required")
	}
	return validated("SelectCell", err, selectCell(props))
}

// SelectAllHeader is the header of the column of SelectCell, with a box that
// checks them all. It needs a Table with Selectable, and Alpine. Label names
// the box, such as "Select all".
func SelectAllHeader(label string) templ.Component {
	var err error
	if strings.TrimSpace(label) == "" {
		err = errors.New("label is required to name the box")
	}
	return validated("SelectAllHeader", err, selectAllHeader(label))
}

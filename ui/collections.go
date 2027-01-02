package ui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// ListboxProps configures a Listbox. ID, Name, Label and Options are required.
type ListboxProps struct {
	ID, Name, Label string
	Options         []Option
	// Values selects options. Without Multiple there is at most one.
	Values   []string
	Multiple bool
	// Size is the number of options in view, at least 2. It defaults to 5.
	Size int
	// CountLabel counts the chosen options of a Multiple listbox, as in
	// "2 selected". Empty means no count.
	CountLabel         string
	Help, Error        string
	Required, Disabled bool
	// ValidateURL is posted by HTMX when the choice changes. It answers with
	// the whole field.
	ValidateURL string
	// Class adds classes to the wrapper.
	Class string
	// Attrs adds attributes to the select.
	Attrs templ.Attributes
	// ControlSize is the size of the text and of each option; Size counts them.
	ControlSize Size
}

func (p ListboxProps) field() formField { return formField{p.ID, p.Name, p.Label, p.Help, p.Error} }

func (p ListboxProps) selected(value string) bool { return slices.Contains(p.Values, value) }

func (p ListboxProps) selectAttributes() templ.Attributes {
	attrs := p.field().control("gosh-input gosh-list-select "+controlSizes[p.ControlSize], p.Attrs, p.Required, p.Disabled)
	size := p.Size
	if size == 0 {
		size = 5
	}
	attrs["size"] = strconv.Itoa(size)
	if p.Multiple {
		attrs["multiple"] = true
	}
	if p.CountLabel != "" {
		attrs["x-bind"] = "input"
	}
	addValidation(attrs, p.ValidateURL, p.ID)
	return attrs
}

// Listbox renders a native select that shows several options at once. To choose
// one from a closed list use SelectField.
func Listbox(props ListboxProps) templ.Component {
	if err := checkKnown("size", props.ControlSize, controlSizes); err != nil {
		return validated("Listbox", err, nil)
	}
	errs := []error{
		props.field().validate(props.Attrs, "id", "name", "size", "multiple", "required", "disabled", "aria-invalid", "aria-describedby", "x-bind"),
		checkOptions(props.Options, ""),
		checkPlain(props.Options),
		checkValidation(props.ValidateURL, props.Attrs),
	}
	for _, value := range props.Values {
		if !slices.ContainsFunc(props.Options, func(o Option) bool { return o.Value == value }) {
			errs = append(errs, errors.New("Values has one that is not among the Options"))
		}
	}
	if !props.Multiple && len(props.Values) > 1 {
		errs = append(errs, errors.New("Values has more than one without Multiple"))
	}
	if props.Size != 0 && props.Size < 2 {
		errs = append(errs, fmt.Errorf("Size must be zero or at least 2, got %d", props.Size))
	}
	if props.CountLabel != "" && !props.Multiple {
		errs = append(errs, errors.New("CountLabel needs Multiple"))
	}
	return validated("Listbox", errors.Join(errs...), listbox(props))
}

// TreeNode is an item of a TreeView: a branch when it has Children or Source, a
// link when it has Href, and plain text otherwise.
type TreeNode struct {
	Label, Href string
	// External allows an address on another site.
	External bool
	// Current marks the link to the page being shown.
	Current  bool
	Children []TreeNode
	// Source answers with the TreeNodes below this one, loaded by HTMX when the
	// branch is first opened.
	Source string
	// Open shows the children when the page is rendered.
	Open bool
}

func (n TreeNode) branch() bool { return len(n.Children) > 0 || n.Source != "" }

func checkNodes(nodes []TreeNode) error {
	var errs []error
	for _, node := range nodes {
		if strings.TrimSpace(node.Label) == "" {
			errs = append(errs, errors.New("every node needs a Label"))
		}
		if node.branch() && node.Href != "" {
			errs = append(errs, errors.New("a node cannot be both a branch and a link"))
		}
		if node.Source != "" && len(node.Children) > 0 {
			errs = append(errs, errors.New("a node cannot have both Children and Source"))
		}
		errs = append(errs, checkExternal(node.Href, node.External), checkNodes(node.Children))
	}
	return errors.Join(errs...)
}

// TreeViewProps configures a TreeView. Label and Nodes are required.
type TreeViewProps struct {
	// Label names the tree.
	Label string
	Nodes []TreeNode
	// LoadError is shown when the Source of a node fails.
	LoadError string
	// Class adds classes.
	Class string
	Attrs templ.Attributes
}

// TreeView renders nested lists whose branches are native details elements.
// Alpine.js adds the arrow keys: up and down move, right opens and left closes.
func TreeView(props TreeViewProps) templ.Component {
	errs := []error{checkClass(props.Attrs), checkReserved(props.Attrs, "aria-label", "x-data", "x-bind"), checkNodes(props.Nodes)}
	if strings.TrimSpace(props.Label) == "" {
		errs = append(errs, errors.New("Label is required to name the tree"))
	}
	if len(props.Nodes) == 0 {
		errs = append(errs, errors.New("Nodes is required"))
	}
	attrs := styled(props.Attrs, props.Class, "gosh-tree")
	attrs["aria-label"] = props.Label
	attrs["x-data"] = "goshTree"
	attrs["x-bind"] = "tree"
	return validated("TreeView", errors.Join(errs...), treeView(props, attrs))
}

// TreeNodes renders the nodes that answer the Source of a TreeNode.
func TreeNodes(nodes []TreeNode) templ.Component {
	return validated("TreeNodes", checkNodes(nodes), treeList(nodes, ""))
}

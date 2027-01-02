package testapp

import "github.com/KitsuneSemCalda/GoshUI/ui"

// places is the tree of the cascading selects.
func places() []ui.CascadeOption {
	city := func(value, label string) ui.CascadeOption { return ui.CascadeOption{Value: value, Label: label} }
	return []ui.CascadeOption{
		{Value: "br", Label: "Brazil", Children: []ui.CascadeOption{
			{Value: "pe", Label: "Pernambuco", Children: []ui.CascadeOption{city("recife", "Recife")}},
			{Value: "ba", Label: "Bahia", Children: []ui.CascadeOption{city("salvador", "Salvador")}},
		}},
		{Value: "pt", Label: "Portugal", Children: []ui.CascadeOption{
			{Value: "lx", Label: "Lisboa", Children: []ui.CascadeOption{city("sintra", "Sintra")}},
		}},
	}
}

func originProps() ui.CascadeSelectProps {
	return ui.CascadeSelectProps{
		ID: "origin", Name: "origin", Label: "Origin",
		Levels: []string{"Origin country", "Origin state", "Origin city"}, Options: places(),
	}
}

// destinationProps sends only the children of the chosen path, as a server
// with a large tree would.
func destinationProps(values []string) ui.CascadeSelectProps {
	var prune func(options []ui.CascadeOption, depth int) []ui.CascadeOption
	prune = func(options []ui.CascadeOption, depth int) []ui.CascadeOption {
		for i, option := range options {
			options[i].Branch = len(option.Children) > 0
			if depth < len(values) && values[depth] == option.Value {
				options[i].Children = prune(option.Children, depth+1)
			} else {
				options[i].Children = nil
			}
		}
		return options
	}
	return ui.CascadeSelectProps{
		ID: "destination", Name: "destination", Label: "Destination", Source: "/places", Values: values,
		Levels: []string{"Destination country", "Destination state", "Destination city"}, Options: prune(places(), 0),
	}
}

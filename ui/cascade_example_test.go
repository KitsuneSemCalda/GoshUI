package ui_test

import (
	"fmt"

	"github.com/KitsuneSemCalda/GoshUI/ui"
)

func ExampleValidateCascade() {
	places := []ui.CascadeOption{
		{Value: "br", Label: "Brazil", Children: []ui.CascadeOption{{Value: "sp", Label: "São Paulo"}}},
	}
	fmt.Println(ui.ValidateCascade(places, []string{"br", "sp"}))
	fmt.Println(ui.CascadePath(places, []string{"br", "rj"}))
	// Output:
	// <nil>
	// [br]
}

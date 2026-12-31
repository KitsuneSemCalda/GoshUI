package class

import (
	"sync"
	"testing"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name  string
		lists []string
		want  string
	}{
		{"empty", []string{"", "  "}, ""},
		{"keeps order", []string{"flex flex-col", "items-center p-4"}, "flex flex-col items-center p-4"},
		{"later wins", []string{"flex flex-col", "flex-row"}, "flex flex-row"},
		{"duplicates", []string{"p-4 flex", "p-4"}, "flex p-4"},
		{"scale replaces token", []string{"gap-stack-md", "gap-2"}, "gap-2"},
		{"token replaces token", []string{"gap-stack-md", "gap-stack-xl"}, "gap-stack-xl"},
		{"token replaces scale", []string{"gap-2", "gap-stack-xs"}, "gap-stack-xs"},
		{"gap replaces axis token", []string{"gap-x-stack-sm", "gap-4"}, "gap-4"},
		{"axis keeps gap", []string{"gap-stack-md", "gap-x-stack-lg"}, "gap-stack-md gap-x-stack-lg"},
		{"modifiers are separate", []string{"gap-stack-md", "md:gap-stack-lg"}, "gap-stack-md md:gap-stack-lg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Merge(tt.lists...); got != tt.want {
				t.Errorf("Merge(%q) = %q, want %q", tt.lists, got, tt.want)
			}
		})
	}
}

func TestMergeConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if got := Merge("flex p-4", "p-2"); got != "flex p-2" {
				t.Errorf("Merge = %q", got)
			}
		})
	}
	wg.Wait()
}

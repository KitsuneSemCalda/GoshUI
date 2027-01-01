package class

import "testing"

func TestMerge(t *testing.T) {
	tests := []struct{ input, want string }{
		{"", ""},
		{"flex flex-wrap flex-nowrap", "flex flex-nowrap"},
		{"aspect-video aspect-square", "aspect-square"},
		{"aspect-4/3 aspect-[3/2]", "aspect-[3/2]"},
		{"object-cover object-center object-contain", "object-center object-contain"},
		{"flex flex-col items-center p-4", "flex flex-col items-center p-4"},
		{"flex flex-col flex-row", "flex flex-row"},
		{"p-4 flex p-4", "flex p-4"},
		{"card card", "card"},
		{"inline-flex hidden", "hidden"},
		{"gap-stack-md gap-2", "gap-2"},
		{"gap-2 gap-stack-xs", "gap-stack-xs"},
		{"gap-x-stack-sm gap-4", "gap-4"},
		{"gap-4 gap-x-2", "gap-4 gap-x-2"},
		{"gap-2 gap-(--x)", "gap-(--x)"},
		{"px-4 py-2 p-1", "p-1"},
		{"p-1 px-4", "p-1 px-4"},
		{"w-4 h-4 size-8", "size-8"},
		{"-mt-2 mt-4", "mt-4"},
		{"z-10 z-20", "z-10 z-20"}, // Components do not set z-index.
		{"gap-2 md:gap-4", "gap-2 md:gap-4"},
		{"hover:bg-primary hover:bg-red-500", "hover:bg-red-500"},
		{"p-4! p-2", "p-4! p-2"},
		{"!p-4 p-2!", "p-2!"},
		{"[&:hover]:p-2 [&:hover]:p-4", "[&:hover]:p-4"},
		{"bg-primary bg-red-500/50", "bg-red-500/50"},
		{"bg-linear-to-r bg-red-500", "bg-linear-to-r bg-red-500"},
		{"bg-primary bg-cover bg-center", "bg-primary bg-cover bg-center"},
		{"text-sm text-primary text-center", "text-sm text-primary text-center"},
		{"text-primary-fg text-white", "text-white"},
		{"leading-6 text-lg", "text-lg"},
		{"text-sm text-[2rem]", "text-[2rem]"},
		{"text-primary text-[#fff]", "text-[#fff]"},
		{"font-medium font-bold font-mono", "font-bold font-mono"},
		{"rounded-t-lg rounded-md", "rounded-md"},
		{"border border-2 border-primary border-dashed", "border-2 border-primary border-dashed"},
		{"border-t-2 border-primary border-0", "border-primary border-0"},
		{"outline-none outline-hidden", "outline-hidden"},
		{"outline-2 outline-primary outline-offset-2 outline-4", "outline-primary outline-offset-2 outline-4"},
		{"bg-(--x) bg-primary", "bg-(--x) bg-primary"},
	}
	for _, tt := range tests {
		if got := Merge(tt.input); got != tt.want {
			t.Errorf("Merge(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestMergeLists(t *testing.T) {
	if got := Merge("flex p-4", "", "p-2"); got != "flex p-2" {
		t.Errorf("Merge = %q", got)
	}
}

func TestMergeMarginGridAndDecoration(t *testing.T) {
	for _, tt := range [][2]string{
		{Merge("mx-auto", "mx-0"), "mx-0"},
		{Merge("mx-auto", "m-2"), "m-2"},
		{Merge("grid-cols-1", "grid-cols-5"), "grid-cols-5"},
		{Merge("underline", "no-underline"), "no-underline"},
	} {
		if tt[0] != tt[1] {
			t.Errorf("got %q, want %q", tt[0], tt[1])
		}
	}
}

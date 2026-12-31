package testapp

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// CompileCSS builds the application stylesheet with the Tailwind CLI, which
// must be on PATH. extra is appended to the input file.
func CompileCSS(extra string) ([]byte, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("cannot locate the test application")
	}
	dir := filepath.Dir(file)
	theme := filepath.Join(dir, "..", "..", "theme", "goshui.css")

	temp, err := os.MkdirTemp("", "goshui-css-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)

	input := filepath.Join(temp, "input.css")
	output := filepath.Join(temp, "output.css")
	source := fmt.Sprintf("@import \"tailwindcss\" source(none);\n@import %q;\n@source %q;\n%s\n",
		theme, filepath.Join(dir, "page.templ"), extra)
	if err := os.WriteFile(input, []byte(source), 0o600); err != nil {
		return nil, err
	}
	if log, err := exec.Command("tailwindcss", "-i", input, "-o", output).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("tailwindcss: %w: %s", err, log)
	}
	return os.ReadFile(output)
}

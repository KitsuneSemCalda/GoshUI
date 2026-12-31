package upload_test

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/KitsuneSemCalda/GoshUI/upload"
)

// The limit matches the MaxSize of the FileField of the form.
func ExampleFiles() {
	http.HandleFunc("POST /profile", func(w http.ResponseWriter, r *http.Request) {
		files, err := upload.Files(w, r, "photo", upload.Limits{MaxSize: 1 << 20})
		switch {
		case errors.Is(err, upload.ErrTooLarge):
			fmt.Fprint(w, "Send a photo of up to 1 MB.")
		case err != nil:
			http.Error(w, "invalid upload", http.StatusBadRequest)
		default:
			fmt.Fprintf(w, "Received %d file(s).", len(files))
		}
	})
}

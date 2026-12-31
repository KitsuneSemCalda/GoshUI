// Package upload checks uploaded files on the presentation server.
//
// The MaxSize of a FileField is a convenience that a client can skip. This
// package enforces the limit where it counts. It checks sizes and the number of
// files, not what they contain: that belongs to the logic API.
package upload

import (
	"errors"
	"fmt"
	"math"
	"mime/multipart"
	"net/http"
)

// Errors that Files reports for a request over its limits.
var (
	ErrTooLarge = errors.New("upload: file too large")
	ErrTooMany  = errors.New("upload: too many files")
	// ErrAlreadyRead means something read the form first, so the limit on the
	// body could not be applied.
	ErrAlreadyRead = errors.New("upload: the form was read before Files")
)

const (
	// formRoom is the room left in the body for the other fields and the
	// multipart framing.
	formRoom = 64 << 10
	// memory is how much of a form is kept in memory; the rest goes to
	// temporary files, which the server removes after the request.
	memory = 1 << 20
)

// Limits bounds the files of one field.
type Limits struct {
	// MaxSize is the largest size of each file, in bytes.
	MaxSize int64
	// MaxFiles is the largest number of files. It defaults to 1.
	MaxFiles int
}

// Files reads a multipart request and returns the files sent in field, which is
// empty when none was chosen. The other fields are then available through
// r.FormValue.
//
// It bounds the whole body, leaving 64 KiB for the other fields. Call it before
// anything else reads the form, including middleware that looks for a token in
// it; otherwise it returns ErrAlreadyRead. It returns an error that matches
// ErrTooLarge or ErrTooMany when a limit is exceeded.
func Files(w http.ResponseWriter, r *http.Request, field string, limits Limits) ([]*multipart.FileHeader, error) {
	count := max(limits.MaxFiles, 1)
	if limits.MaxSize <= 0 || limits.MaxFiles < 0 || limits.MaxSize > (math.MaxInt64-formRoom)/int64(count) {
		return nil, fmt.Errorf("upload: invalid limits %+v", limits)
	}

	if r.MultipartForm != nil {
		return nil, ErrAlreadyRead
	}
	r.Body = http.MaxBytesReader(w, r.Body, limits.MaxSize*int64(count)+formRoom)
	if err := r.ParseMultipartForm(memory); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, fmt.Errorf("%w: %w", ErrTooLarge, err)
		}
		return nil, fmt.Errorf("upload: %w", err)
	}

	files := r.MultipartForm.File[field]
	if len(files) > count {
		return nil, fmt.Errorf("%w: %d, at most %d", ErrTooMany, len(files), count)
	}
	for _, file := range files {
		if file.Size > limits.MaxSize {
			return nil, fmt.Errorf("%w: %d bytes, at most %d", ErrTooLarge, file.Size, limits.MaxSize)
		}
	}
	return files, nil
}

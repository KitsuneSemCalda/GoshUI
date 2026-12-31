package upload

import (
	"bytes"
	"errors"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// request builds a form with a text field and one file of each size.
func request(t *testing.T, sizes ...int) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("title", "Photos"); err != nil {
		t.Fatal(err)
	}
	for _, size := range sizes {
		file, err := form.CreateFormFile("photo", "a.png")
		if err != nil {
			t.Fatal(err)
		}
		file.Write(make([]byte, size))
	}
	form.Close()

	r := httptest.NewRequest(http.MethodPost, "/", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	return r
}

func TestFiles(t *testing.T) {
	tests := []struct {
		name   string
		sizes  []int
		limits Limits
		want   error
		files  int
	}{
		{"none", nil, Limits{MaxSize: 10}, nil, 0},
		{"at the limit", []int{10}, Limits{MaxSize: 10}, nil, 1},
		{"one byte over", []int{11}, Limits{MaxSize: 10}, ErrTooLarge, 0},
		{"body over", []int{1 << 20}, Limits{MaxSize: 10}, ErrTooLarge, 0},
		{"two of one", []int{1, 1}, Limits{MaxSize: 10}, ErrTooMany, 0},
		{"two of two", []int{10, 10}, Limits{MaxSize: 10, MaxFiles: 2}, nil, 2},
		{"spilled to disk", []int{2 << 20}, Limits{MaxSize: 3 << 20}, nil, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := request(t, tt.sizes...)
			files, err := Files(httptest.NewRecorder(), r, "photo", tt.limits)
			if !errors.Is(err, tt.want) || len(files) != tt.files {
				t.Fatalf("files = %d, error = %v; want %d, %v", len(files), err, tt.files, tt.want)
			}
			if err == nil && r.FormValue("title") != "Photos" {
				t.Errorf("title = %q", r.FormValue("title"))
			}
			if r.MultipartForm != nil {
				r.MultipartForm.RemoveAll()
			}
		})
	}
}

func TestFilesErrors(t *testing.T) {
	for _, limits := range []Limits{{}, {MaxSize: -1}, {MaxSize: 1, MaxFiles: -1}, {MaxSize: math.MaxInt64}} {
		_, err := Files(httptest.NewRecorder(), request(t), "photo", limits)
		if err == nil || !strings.Contains(err.Error(), "invalid limits") {
			t.Errorf("%+v: error = %v", limits, err)
		}
	}

	read := request(t, 1)
	read.FormValue("title")
	if _, err := Files(httptest.NewRecorder(), read, "photo", Limits{MaxSize: 10}); !errors.Is(err, ErrAlreadyRead) {
		t.Errorf("error = %v", err)
	}

	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("a=1"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	_, err := Files(httptest.NewRecorder(), r, "photo", Limits{MaxSize: 10})
	if !errors.Is(err, http.ErrNotMultipart) {
		t.Errorf("error = %v", err)
	}
}

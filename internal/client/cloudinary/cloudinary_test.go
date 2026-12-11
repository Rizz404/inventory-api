package cloudinary

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fileHeaders(t *testing.T, names ...string) []*multipart.FileHeader {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, n := range names {
		fw, err := w.CreateFormFile("f", n)
		if err != nil {
			t.Fatal(err)
		}
		fw.Write([]byte("img"))
	}
	w.Close()
	form, err := multipart.NewReader(&buf, w.Boundary()).ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	return form.File["f"]
}

func TestUploadMultipleFilesKeepsSourceIndex(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"public_id":"p%d","secure_url":"https://x/p%d"}`, calls, calls)
	}))
	defer srv.Close()

	c, err := NewClient("demo", "key", "secret")
	if err != nil {
		t.Fatal(err)
	}
	c.cld.Upload.Config.API.UploadPrefix = srv.URL

	// * file 1 fails local validation (bad extension), so results skip it
	files := fileHeaders(t, "a.png", "b.exe", "c.png")
	res, err := c.UploadMultipleFiles(context.Background(), files, GetAssetImageUploadConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Results) != 2 || res.Results[0].Index != 0 || res.Results[1].Index != 2 {
		t.Fatalf("unexpected results: %+v", res.Results)
	}
	if len(res.Failed) != 1 || res.Failed[0].Index != 1 {
		t.Fatalf("unexpected failures: %+v", res.Failed)
	}
}

func TestUploadSingleFileReportsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"message":"Invalid image file"}}`))
	}))
	defer srv.Close()

	c, err := NewClient("demo", "key", "secret")
	if err != nil {
		t.Fatal(err)
	}
	c.cld.Upload.Config.API.UploadPrefix = srv.URL

	_, err = c.UploadSingleFile(context.Background(), fileHeaders(t, "a.png")[0], GetAssetImageUploadConfig())
	if err == nil || !strings.Contains(err.Error(), "Invalid image file") {
		t.Fatalf("want API error surfaced, got %v", err)
	}
}

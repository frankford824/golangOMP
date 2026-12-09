package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestUploadSharedObjectStreamsUnderNASScope(t *testing.T) {
	input := "design proof"
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("X-Internal-Token") != "test-token" {
			t.Errorf("request did not carry NAS authentication")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/upload/sessions":
			fmt.Fprintf(w, `{"upload_id":"fixture","method":"POST","upload_url":%q}`, server.URL+"/upload/files")
		case "/upload/files":
			if r.FormValue("upload_id") != "fixture" || r.FormValue("task_ref") != "OA-IM-43" {
				t.Errorf("incorrect NAS upload scope")
			}
			f, _, err := r.FormFile("file")
			if err != nil {
				t.Errorf("file part missing: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			defer f.Close()
			got, err := io.ReadAll(f)
			if err != nil || string(got) != input {
				t.Errorf("uploaded bytes = %q, %v", got, err)
			}
			fmt.Fprintf(w, `{"file_id":"fixture","storage_key":"OA-IM-43/proof.txt","file_size":%d}`, len(input))
		default:
			t.Errorf("unexpected NAS route: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	meta, err := UploadSharedObject(context.Background(), UploadServiceClientConfig{
		Enabled: true, BaseURL: server.URL, InternalToken: "test-token", Timeout: time.Second,
	}, "OA-IM-43", "test-upload", "proof.txt", "text/plain", 8, int64(len(input)), strings.NewReader(input))
	if err != nil || meta.StorageKey != "OA-IM-43/proof.txt" {
		t.Fatalf("NAS result = %+v, %v", meta, err)
	}
}
